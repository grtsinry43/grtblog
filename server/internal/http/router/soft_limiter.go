package router

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"github.com/grtsinry43/grtblog-v2/server/internal/http/response"
	"github.com/grtsinry43/grtblog-v2/server/internal/security/turnstile"
)

const (
	headerVisitorID      = "X-Visitor-Id"
	headerTurnstileToken = "X-Turnstile-Token"
	localsTurnstileOK    = "turnstile_verified"
	maxVisitorIDLen      = 255
)

type softLimiterConfig struct {
	Scope          string
	Max            int
	Expiration     time.Duration
	ExtraKeys      func(c *fiber.Ctx) []string
	OnLimitReached func(c *fiber.Ctx)
}

type turnstileChallengePayload struct {
	TurnstileRequired bool   `json:"turnstileRequired"`
	SiteKey           string `json:"siteKey"`
	Scope             string `json:"scope"`
}

type rateCounterStore interface {
	Get(ctx context.Context, key string) (int64, error)
	Increment(ctx context.Context, key string, exp time.Duration) (int64, error)
	Delete(ctx context.Context, keys ...string) error
}

type redisRateCounterStore struct {
	client *redis.Client
	prefix string
}

func (s *redisRateCounterStore) fullKey(key string) string {
	return s.prefix + "soft_rl:" + key
}

func (s *redisRateCounterStore) Get(ctx context.Context, key string) (int64, error) {
	val, err := s.client.Get(ctx, s.fullKey(key)).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return val, nil
}

func (s *redisRateCounterStore) Increment(ctx context.Context, key string, exp time.Duration) (int64, error) {
	full := s.fullKey(key)
	val, err := s.client.Incr(ctx, full).Result()
	if err != nil {
		return 0, err
	}
	if val == 1 && exp > 0 {
		_ = s.client.Expire(ctx, full, exp).Err()
	}
	return val, nil
}

func (s *redisRateCounterStore) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	fullKeys := make([]string, 0, len(keys))
	for _, k := range keys {
		fullKeys = append(fullKeys, s.fullKey(k))
	}
	return s.client.Del(ctx, fullKeys...).Err()
}

type memoryCounterEntry struct {
	count     int64
	expiresAt time.Time
}

type memoryRateCounterStore struct {
	mu      sync.Mutex
	entries map[string]memoryCounterEntry
}

func newMemoryRateCounterStore() *memoryRateCounterStore {
	return &memoryRateCounterStore{
		entries: make(map[string]memoryCounterEntry),
	}
}

func (s *memoryRateCounterStore) Get(_ context.Context, key string) (int64, error) {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.entries[key]
	if !ok || (!entry.expiresAt.IsZero() && now.After(entry.expiresAt)) {
		return 0, nil
	}
	return entry.count, nil
}

func (s *memoryRateCounterStore) Increment(_ context.Context, key string, exp time.Duration) (int64, error) {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.entries[key]
	if !ok || (!entry.expiresAt.IsZero() && now.After(entry.expiresAt)) {
		entry = memoryCounterEntry{
			count:     1,
			expiresAt: now.Add(exp),
		}
		s.entries[key] = entry
		return 1, nil
	}
	entry.count++
	s.entries[key] = entry
	return entry.count, nil
}

func (s *memoryRateCounterStore) Delete(_ context.Context, keys ...string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, k := range keys {
		delete(s.entries, k)
	}
	return nil
}

func newRateCounterStore(deps Dependencies) rateCounterStore {
	if deps.Redis != nil {
		return &redisRateCounterStore{
			client: deps.Redis,
			prefix: deps.Config.Redis.Prefix,
		}
	}
	return newMemoryRateCounterStore()
}

func extractVisitorIDHeader(c *fiber.Ctx) string {
	raw := strings.TrimSpace(c.Get(headerVisitorID))
	if raw == "" {
		return ""
	}
	if len(raw) > maxVisitorIDLen {
		raw = raw[:maxVisitorIDLen]
	}
	return raw
}

func resolveTurnstileChallengeSettings(ctx context.Context, deps Dependencies) (turnstile.Settings, bool) {
	if deps.Turnstile == nil || deps.SysConfig == nil {
		return turnstile.Settings{}, false
	}
	settings, err := deps.SysConfig.Turnstile(ctx)
	if err != nil {
		return turnstile.Settings{}, false
	}
	if !settings.Enabled || strings.TrimSpace(settings.Secret) == "" || strings.TrimSpace(settings.SiteKey) == "" {
		return settings, false
	}
	return settings, true
}

func collectSoftLimiterKeys(c *fiber.Ctx, cfg softLimiterConfig) []string {
	keys := make([]string, 0, 3)
	seen := make(map[string]struct{}, 3)
	add := func(dim, val string) {
		val = strings.TrimSpace(val)
		if val == "" {
			return
		}
		k := cfg.Scope + ":" + dim + ":" + val
		if _, ok := seen[k]; ok {
			return
		}
		seen[k] = struct{}{}
		keys = append(keys, k)
	}

	add("ip", c.IP())
	if visitorID := extractVisitorIDHeader(c); visitorID != "" {
		add("vid", visitorID)
	}
	if cfg.ExtraKeys != nil {
		for _, extra := range cfg.ExtraKeys(c) {
			add("extra", extra)
		}
	}
	return keys
}

func newSoftRateLimiter(deps Dependencies, cfg softLimiterConfig) fiber.Handler {
	store := newRateCounterStore(deps)
	maxHits := int64(cfg.Max)
	if maxHits <= 0 {
		maxHits = 1
	}
	window := cfg.Expiration
	if window <= 0 {
		window = time.Minute
	}

	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		keys := collectSoftLimiterKeys(c, cfg)

		// If the client retried with a Turnstile token, verify and reset all limiter keys for this scope.
		if token := strings.TrimSpace(c.Get(headerTurnstileToken)); token != "" {
			settings, enabled := resolveTurnstileChallengeSettings(ctx, deps)
			if enabled {
				if err := deps.Turnstile.Verify(ctx, token, c.IP(), settings); err != nil {
					return response.ErrorWithData(c, response.TurnstileRequired, "验证未通过，请重新完成人机验证", turnstileChallengePayload{
						TurnstileRequired: true,
						SiteKey:           strings.TrimSpace(settings.SiteKey),
						Scope:             cfg.Scope,
					})
				}
				_ = store.Delete(ctx, keys...)
				c.Locals(localsTurnstileOK, true)
			}
		}

		exceeded := false
		for _, key := range keys {
			count, err := store.Increment(ctx, key, window)
			if err != nil {
				// Fail open on transient store errors to avoid blocking normal traffic.
				continue
			}
			if count > maxHits {
				exceeded = true
			}
		}

		if !exceeded {
			return c.Next()
		}

		if cfg.OnLimitReached != nil {
			cfg.OnLimitReached(c)
		}

		if settings, enabled := resolveTurnstileChallengeSettings(ctx, deps); enabled {
			return response.ErrorWithData(c, response.TurnstileRequired, response.TurnstileRequired.Msg, turnstileChallengePayload{
				TurnstileRequired: true,
				SiteKey:           strings.TrimSpace(settings.SiteKey),
				Scope:             cfg.Scope,
			})
		}

		return response.NewBizErrorWithMsg(response.TooManyRequests, "")
	}
}

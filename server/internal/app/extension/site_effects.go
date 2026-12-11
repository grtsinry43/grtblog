package extension

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	domainconfig "github.com/grtsinry43/grtblog-v2/server/internal/domain/config"
	domainext "github.com/grtsinry43/grtblog-v2/server/internal/domain/extension"
)

const (
	configKeySiteEffects = "extension.site_effects"
	MaxSiteEffectRules   = 10
	MaxSiteEffectRoutes  = 20
)

var (
	dateMMDDRe     = regexp.MustCompile(`^(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$`)
	dateYYYYMMDDRe = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$`)
)

type SiteEffectSchedule struct {
	Type  string `json:"type"`
	Start string `json:"start,omitempty"`
	End   string `json:"end,omitempty"`
}

type SiteEffectRule struct {
	Use      string              `json:"use"`
	Enabled  bool                `json:"enabled"`
	Params   map[string]string   `json:"params,omitempty"`
	Schedule *SiteEffectSchedule `json:"schedule,omitempty"`
	Routes   []string            `json:"routes,omitempty"`
}

type SiteEffectsConfig struct {
	Enabled bool             `json:"enabled"`
	Rules   []SiteEffectRule `json:"rules"`
}

type PublicSiteEffects struct {
	Enabled    bool                   `json:"enabled"`
	Rules      []SiteEffectRule       `json:"rules"`
	Extensions []ResolvedExtensionRef `json:"extensions"`
}

func defaultSiteEffectsConfig() SiteEffectsConfig {
	return SiteEffectsConfig{
		Enabled: false,
		Rules:   []SiteEffectRule{},
	}
}

func isValidScheduleDate(raw string) bool {
	return dateMMDDRe.MatchString(raw) || dateYYYYMMDDRe.MatchString(raw)
}

func NormalizeAndValidateSiteEffects(cfg SiteEffectsConfig) (SiteEffectsConfig, error) {
	if len(cfg.Rules) > MaxSiteEffectRules {
		return SiteEffectsConfig{}, fmt.Errorf("%w: at most %d site effect rules are allowed", domainext.ErrInvalidManifest, MaxSiteEffectRules)
	}

	out := SiteEffectsConfig{
		Enabled: cfg.Enabled,
		Rules:   make([]SiteEffectRule, 0, len(cfg.Rules)),
	}

	for i, rule := range cfg.Rules {
		use := strings.TrimSpace(rule.Use)
		if !ExtensionIDRegex.MatchString(use) {
			return SiteEffectsConfig{}, fmt.Errorf("%w: rules[%d].use %q is not a valid extension id", domainext.ErrInvalidManifest, i, rule.Use)
		}

		if len(rule.Params) > MaxEffectParamCount {
			return SiteEffectsConfig{}, fmt.Errorf("%w: rules[%d].params exceeds max %d keys", domainext.ErrInvalidManifest, i, MaxEffectParamCount)
		}
		var cleanParams map[string]string
		if len(rule.Params) > 0 {
			cleanParams = make(map[string]string, len(rule.Params))
			for k, v := range rule.Params {
				key := strings.TrimSpace(k)
				if key == "" || len(key) > MaxEffectParamKeyLen {
					return SiteEffectsConfig{}, fmt.Errorf("%w: rules[%d].params has invalid key %q", domainext.ErrInvalidManifest, i, k)
				}
				if len(v) > MaxEffectParamValLen {
					return SiteEffectsConfig{}, fmt.Errorf("%w: rules[%d].params.%s exceeds %d bytes", domainext.ErrInvalidManifest, i, key, MaxEffectParamValLen)
				}
				cleanParams[key] = v
			}
		}

		schedule := &SiteEffectSchedule{Type: "always"}
		if rule.Schedule != nil {
			sType := strings.TrimSpace(strings.ToLower(rule.Schedule.Type))
			if sType == "" || sType == "always" {
				schedule = &SiteEffectSchedule{Type: "always"}
			} else if sType == "range" {
				start := strings.TrimSpace(rule.Schedule.Start)
				end := strings.TrimSpace(rule.Schedule.End)
				if start == "" || end == "" || !isValidScheduleDate(start) || !isValidScheduleDate(end) {
					return SiteEffectsConfig{}, fmt.Errorf("%w: rules[%d].schedule range requires valid MM-DD or YYYY-MM-DD start and end", domainext.ErrInvalidManifest, i)
				}
				schedule = &SiteEffectSchedule{Type: "range", Start: start, End: end}
			} else {
				return SiteEffectsConfig{}, fmt.Errorf("%w: rules[%d].schedule.type %q must be always or range", domainext.ErrInvalidManifest, i, rule.Schedule.Type)
			}
		}

		if len(rule.Routes) > MaxSiteEffectRoutes {
			return SiteEffectsConfig{}, fmt.Errorf("%w: rules[%d].routes exceeds max %d entries", domainext.ErrInvalidManifest, i, MaxSiteEffectRoutes)
		}
		cleanRoutes := make([]string, 0, len(rule.Routes))
		seenRoutes := make(map[string]struct{}, len(rule.Routes))
		for _, r := range rule.Routes {
			trimmed := strings.TrimSpace(r)
			if trimmed == "" {
				continue
			}
			if trimmed != "*" && !strings.HasPrefix(trimmed, "/") {
				trimmed = "/" + trimmed
			}
			if _, ok := seenRoutes[trimmed]; !ok {
				seenRoutes[trimmed] = struct{}{}
				cleanRoutes = append(cleanRoutes, trimmed)
			}
		}
		if len(cleanRoutes) == 0 {
			cleanRoutes = []string{"*"}
		}

		out.Rules = append(out.Rules, SiteEffectRule{
			Use:      use,
			Enabled:  rule.Enabled,
			Params:   cleanParams,
			Schedule: schedule,
			Routes:   cleanRoutes,
		})
	}

	return out, nil
}

func (s *Service) GetSiteEffects(ctx context.Context) (SiteEffectsConfig, error) {
	if s.cfgRepo == nil {
		return defaultSiteEffectsConfig(), nil
	}
	items, err := s.cfgRepo.List(ctx, []string{configKeySiteEffects})
	if err != nil {
		return SiteEffectsConfig{}, err
	}
	if len(items) == 0 || strings.TrimSpace(items[0].Value) == "" {
		return defaultSiteEffectsConfig(), nil
	}
	var cfg SiteEffectsConfig
	if err := json.Unmarshal([]byte(items[0].Value), &cfg); err != nil {
		return defaultSiteEffectsConfig(), nil
	}
	if cfg.Rules == nil {
		cfg.Rules = []SiteEffectRule{}
	}
	return cfg, nil
}

func (s *Service) UpdateSiteEffects(ctx context.Context, cfg SiteEffectsConfig) (SiteEffectsConfig, error) {
	normalized, err := NormalizeAndValidateSiteEffects(cfg)
	if err != nil {
		return SiteEffectsConfig{}, err
	}
	encoded, err := json.Marshal(normalized)
	if err != nil {
		return SiteEffectsConfig{}, err
	}
	if s.cfgRepo != nil {
		if err := s.cfgRepo.Upsert(ctx, []domainconfig.SysConfig{
			{
				Key:         configKeySiteEffects,
				Value:       string(encoded),
				GroupPath:   "extension/internal",
				Label:       "全站效果规则",
				Description: "全站效果扩展的启用开关、参数、时间与路由规则（JSON）",
				ValueType:   "string",
				EnumOptions: json.RawMessage("[]"),
				VisibleWhen: json.RawMessage("[]"),
				Sort:        3,
				Meta:        json.RawMessage("{}"),
			},
		}); err != nil {
			return SiteEffectsConfig{}, err
		}
	}
	return normalized, nil
}

// GetPublicSiteEffects returns only enabled rules paired with resolved enabled `site-effect` extensions.
func (s *Service) GetPublicSiteEffects(ctx context.Context) (PublicSiteEffects, error) {
	cfg, err := s.GetSiteEffects(ctx)
	if err != nil {
		return PublicSiteEffects{}, err
	}
	empty := PublicSiteEffects{
		Enabled:    false,
		Rules:      []SiteEffectRule{},
		Extensions: []ResolvedExtensionRef{},
	}
	if !cfg.Enabled || len(cfg.Rules) == 0 {
		return empty, nil
	}

	activeRules := make([]SiteEffectRule, 0, len(cfg.Rules))
	ids := make([]string, 0, len(cfg.Rules))
	seen := make(map[string]struct{}, len(cfg.Rules))
	for _, r := range cfg.Rules {
		if !r.Enabled {
			continue
		}
		activeRules = append(activeRules, r)
		if _, ok := seen[r.Use]; !ok {
			seen[r.Use] = struct{}{}
			ids = append(ids, r.Use)
		}
	}
	if len(activeRules) == 0 {
		return empty, nil
	}

	resolved, err := s.ResolveEnabledByIDs(ctx, ids)
	if err != nil {
		return PublicSiteEffects{}, err
	}
	validExts := make([]ResolvedExtensionRef, 0, len(resolved))
	validIDs := make(map[string]struct{}, len(resolved))
	for _, ref := range resolved {
		if ref.Kind != "site-effect" {
			continue
		}
		validExts = append(validExts, ref)
		validIDs[ref.ID] = struct{}{}
	}
	if len(validExts) == 0 {
		return empty, nil
	}

	filteredRules := make([]SiteEffectRule, 0, len(activeRules))
	for _, r := range activeRules {
		if _, ok := validIDs[r.Use]; ok {
			filteredRules = append(filteredRules, r)
		}
	}
	return PublicSiteEffects{
		Enabled:    true,
		Rules:      filteredRules,
		Extensions: validExts,
	}, nil
}

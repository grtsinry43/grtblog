package router

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/grtsinry43/grtblog-v2/server/internal/app/sysconfig"
	appconfig "github.com/grtsinry43/grtblog-v2/server/internal/config"
	domainconfig "github.com/grtsinry43/grtblog-v2/server/internal/domain/config"
	"github.com/grtsinry43/grtblog-v2/server/internal/security/turnstile"
)

type stubSysConfigRepo struct {
	items map[string]domainconfig.SysConfig
}

func (r *stubSysConfigRepo) GetByKey(_ context.Context, key string) (*domainconfig.SysConfig, error) {
	item, ok := r.items[key]
	if !ok {
		return nil, domainconfig.ErrSysConfigNotFound
	}
	copyItem := item
	return &copyItem, nil
}

func (r *stubSysConfigRepo) List(_ context.Context, _ []string) ([]domainconfig.SysConfig, error) {
	res := make([]domainconfig.SysConfig, 0, len(r.items))
	for _, item := range r.items {
		res = append(res, item)
	}
	return res, nil
}

func (r *stubSysConfigRepo) Upsert(_ context.Context, configs []domainconfig.SysConfig) error {
	for _, cfg := range configs {
		r.items[cfg.Key] = cfg
	}
	return nil
}

func newUploadGuardTestApp(t *testing.T, cfgMap map[string]string, verifyURL string) (*fiber.App, *uploadRateLimitGuard) {
	t.Helper()

	dir := t.TempDir()
	mustWrite := func(rel string, body []byte) {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(full, body, 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	mustWrite("2025/05/photo.webp", []byte("RIFFxxxxWEBP"))
	mustWrite("2025/05/second.webp", []byte("RIFFxxxxWEBP2"))
	mustWrite("thumbnails/2025/05/photo.webp", []byte("RIFFthumb"))
	mustWrite("2025/05/readme.pdf", []byte("%PDF-1.7"))

	repo := &stubSysConfigRepo{items: make(map[string]domainconfig.SysConfig)}
	for k, v := range cfgMap {
		repo.items[k] = domainconfig.SysConfig{Key: k, Value: v}
	}

	turnstileCfg := appconfig.TurnstileConfig{
		Enabled:   false,
		VerifyURL: verifyURL,
		Timeout:   3 * time.Second,
	}
	sysCfgSvc := sysconfig.NewService(repo, turnstileCfg, nil)
	deps := Dependencies{
		SysConfig: sysCfgSvc,
		Turnstile: turnstile.NewClient(turnstileCfg),
	}

	guard := newUploadRateLimitGuard(deps)
	app := fiber.New()
	app.Use("/uploads", guard.Middleware())
	app.Static("/uploads", dir)
	app.Post("/api/v2/uploads/challenge/verify", guard.VerifyHandler)
	return app, guard
}

func TestUploadRateLimitGuard_DisabledPassesAll(t *testing.T) {
	app, _ := newUploadGuardTestApp(t, map[string]string{
		"upload.rateLimit.enabled":            "false",
		"upload.rateLimit.maxPerImagePerIP":   "1",
		"upload.rateLimit.maxPerImagePerIPUA": "1",
	}, "")

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/uploads/2025/05/photo.webp", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request %d failed: %v", i, err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 when disabled, got %d", resp.StatusCode)
		}
	}
}

func TestUploadRateLimitGuard_ThumbnailsAndNonImagesExempt(t *testing.T) {
	app, _ := newUploadGuardTestApp(t, map[string]string{
		"upload.rateLimit.enabled":            "true",
		"upload.rateLimit.maxPerImagePerIP":   "1",
		"upload.rateLimit.maxPerImagePerIPUA": "1",
		"upload.rateLimit.excludeThumbnails":  "true",
	}, "")

	for i := 0; i < 4; i++ {
		reqThumb := httptest.NewRequest(http.MethodGet, "/uploads/thumbnails/2025/05/photo.webp", nil)
		resp, err := app.Test(reqThumb)
		if err != nil {
			t.Fatalf("thumb request %d: %v", i, err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected thumbnail 200 when exempt, got %d", resp.StatusCode)
		}

		reqPDF := httptest.NewRequest(http.MethodGet, "/uploads/2025/05/readme.pdf", nil)
		respPDF, err := app.Test(reqPDF)
		if err != nil {
			t.Fatalf("pdf request %d: %v", i, err)
		}
		if respPDF.StatusCode != http.StatusOK {
			t.Fatalf("expected non-image 200, got %d", respPDF.StatusCode)
		}
	}
}

func TestUploadRateLimitGuard_TurnstileChallengeHeadProbeAndVerifyReset(t *testing.T) {
	mockTurnstile := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		tok := r.FormValue("response")
		w.Header().Set("Content-Type", "application/json")
		if tok == "valid-token" {
			_, _ = w.Write([]byte(`{"success":true}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":false,"error-codes":["invalid-input-response"]}`))
	}))
	defer mockTurnstile.Close()

	app, _ := newUploadGuardTestApp(t, map[string]string{
		"upload.rateLimit.enabled":            "true",
		"upload.rateLimit.windowSeconds":      "60",
		"upload.rateLimit.maxPerImagePerIP":   "3",
		"upload.rateLimit.maxPerImagePerIPUA": "2",
		"upload.rateLimit.maxTotalPerIP":      "10",
		"upload.rateLimit.excludeThumbnails":  "true",
		"turnstile.enabled":                   "true",
		"turnstile.secret":                    "test-secret",
		"turnstile.siteKey":                   "test-site-key",
		"turnstile.verifyURL":                 mockTurnstile.URL,
	}, mockTurnstile.URL)

	// First 2 GETs pass (within maxPerImagePerIPUA = 2)
	for i := 1; i <= 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/uploads/2025/05/photo.webp", nil)
		req.Header.Set("User-Agent", "TestBrowser/1.0")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("get %d: %v", i, err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("get %d: expected 200, got %d", i, resp.StatusCode)
		}
	}

	// HEAD probe before exceeding must NOT increment counter and must still return 200
	headBefore := httptest.NewRequest(http.MethodHead, "/uploads/2025/05/photo.webp", nil)
	headBefore.Header.Set("User-Agent", "TestBrowser/1.0")
	respHeadBefore, err := app.Test(headBefore)
	if err != nil {
		t.Fatalf("head before: %v", err)
	}
	if respHeadBefore.StatusCode != http.StatusOK {
		t.Fatalf("expected HEAD probe before limit to return 200, got %d", respHeadBefore.StatusCode)
	}

	// 3rd GET exceeds maxPerImagePerIPUA -> 429 HTML with CF Turnstile + no-store
	req3 := httptest.NewRequest(http.MethodGet, "/uploads/2025/05/photo.webp", nil)
	req3.Header.Set("User-Agent", "TestBrowser/1.0")
	resp3, err := app.Test(req3)
	if err != nil {
		t.Fatalf("get 3: %v", err)
	}
	if resp3.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on 3rd hit, got %d", resp3.StatusCode)
	}
	if ct := resp3.Header.Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("expected text/html challenge response, got %q", ct)
	}
	if cc := resp3.Header.Get("Cache-Control"); !strings.Contains(cc, "no-store") {
		t.Fatalf("expected Cache-Control no-store, got %q", cc)
	}
	if resp3.Header.Get(headerUploadChallenge) != "turnstile" || resp3.Header.Get(headerTurnstileSiteKey) != "test-site-key" {
		t.Fatalf("missing expected challenge headers: challenge=%q siteKey=%q",
			resp3.Header.Get(headerUploadChallenge), resp3.Header.Get(headerTurnstileSiteKey))
	}
	bodyBytes, _ := io.ReadAll(resp3.Body)
	bodyText := string(bodyBytes)
	if !strings.Contains(bodyText, "challenges.cloudflare.com/turnstile/v0/api.js") || !strings.Contains(bodyText, "test-site-key") {
		t.Fatalf("expected Turnstile script and site key in challenge HTML")
	}

	// HEAD probe AFTER exceeding returns 429 with challenge headers and empty body
	headAfter := httptest.NewRequest(http.MethodHead, "/uploads/2025/05/photo.webp", nil)
	headAfter.Header.Set("User-Agent", "TestBrowser/1.0")
	respHeadAfter, err := app.Test(headAfter)
	if err != nil {
		t.Fatalf("head after: %v", err)
	}
	if respHeadAfter.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on HEAD probe after limit, got %d", respHeadAfter.StatusCode)
	}
	if respHeadAfter.Header.Get(headerTurnstileSiteKey) != "test-site-key" {
		t.Fatalf("expected siteKey header on HEAD probe")
	}

	// Switching UA on the same IP still cannot bypass maxPerImagePerIP (count already 3 -> 4th exceeds 3)
	reqRotatedUA := httptest.NewRequest(http.MethodGet, "/uploads/2025/05/photo.webp", nil)
	reqRotatedUA.Header.Set("User-Agent", "OtherBot/9.9")
	respRotated, err := app.Test(reqRotatedUA)
	if err != nil {
		t.Fatalf("rotated UA: %v", err)
	}
	if respRotated.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected rotated UA to be blocked by per-image IP cap, got %d", respRotated.StatusCode)
	}

	// Verify Turnstile token resets ONLY the targeted image's counters (no bypass cookie issued)
	payload, _ := json.Marshal(uploadChallengeVerifyReq{
		Token: "valid-token",
		Paths: []string{"/uploads/2025/05/photo.webp?_uc=1"},
	})
	verifyReq := httptest.NewRequest(http.MethodPost, "/api/v2/uploads/challenge/verify", bytes.NewReader(payload))
	verifyReq.Header.Set("Content-Type", "application/json")
	verifyReq.Header.Set("User-Agent", "TestBrowser/1.0")
	verifyResp, err := app.Test(verifyReq)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if verifyResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 from verify, got %d", verifyResp.StatusCode)
	}
	if len(verifyResp.Cookies()) != 0 {
		t.Fatalf("expected no bypass cookie to be set, got %d cookies", len(verifyResp.Cookies()))
	}

	// Immediately after verify, photo.webp serves 200 again for 2 hits, then 3rd hit blocks again
	for i := 1; i <= 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/uploads/2025/05/photo.webp", nil)
		req.Header.Set("User-Agent", "TestBrowser/1.0")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("post-verify get %d: %v", i, err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("post-verify get %d: expected 200, got %d", i, resp.StatusCode)
		}
	}
	reqReBlock := httptest.NewRequest(http.MethodGet, "/uploads/2025/05/photo.webp", nil)
	reqReBlock.Header.Set("User-Agent", "TestBrowser/1.0")
	respReBlock, _ := app.Test(reqReBlock)
	if respReBlock.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected counter to resume and re-block on 3rd post-verify hit, got %d", respReBlock.StatusCode)
	}
}

func TestUploadRateLimitGuard_TotalIPCapAndTurnstileDisabledFallback(t *testing.T) {
	app, _ := newUploadGuardTestApp(t, map[string]string{
		"upload.rateLimit.enabled":            "true",
		"upload.rateLimit.maxPerImagePerIP":   "10",
		"upload.rateLimit.maxPerImagePerIPUA": "10",
		"upload.rateLimit.maxTotalPerIP":      "2",
		"turnstile.enabled":                   "false",
	}, "")

	paths := []string{"/uploads/2025/05/photo.webp", "/uploads/2025/05/second.webp"}
	for i, p := range paths {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, p, nil))
		if err != nil {
			t.Fatalf("hit %d: %v", i, err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("hit %d: expected 200, got %d", i, resp.StatusCode)
		}
	}

	// 3rd request across images trips maxTotalPerIP = 2 and degrades cleanly without Turnstile
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/uploads/2025/05/photo.webp", nil))
	if err != nil {
		t.Fatalf("hit 3: %v", err)
	}
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on total IP cap, got %d", resp.StatusCode)
	}
	if resp.Header.Get(headerUploadChallenge) != "rate_limit" {
		t.Fatalf("expected rate_limit fallback header, got %q", resp.Header.Get(headerUploadChallenge))
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	if strings.Contains(string(bodyBytes), "challenges.cloudflare.com") {
		t.Fatalf("must not embed Turnstile script when Turnstile is disabled")
	}
}

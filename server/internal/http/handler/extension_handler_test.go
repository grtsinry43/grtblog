package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	appext "github.com/grtsinry43/grtblog-v2/server/internal/app/extension"
	domainext "github.com/grtsinry43/grtblog-v2/server/internal/domain/extension"
	infraext "github.com/grtsinry43/grtblog-v2/server/internal/infra/extension"
)

func TestServeExtensionAssetSecurityAndHeaders(t *testing.T) {
	store := infraext.NewAssetStore(t.TempDir())
	digest := strings.Repeat("a", 64)
	if err := store.WriteDist("grtblog-demo", "svelte-counter", digest, map[string][]byte{
		"dist/entry.js":  []byte("export default 1;"),
		"dist/style.css": []byte("body{color:teal}"),
	}); err != nil {
		t.Fatalf("WriteDist failed: %v", err)
	}

	app := fiber.New()
	h := NewExtensionHandler(nil, store)
	app.Get("/ext/:namespace/:nameAndDigest/*", h.ServeAsset)

	// 1. Valid JS bundle
	req := httptest.NewRequest(http.MethodGet, "/ext/grtblog-demo/svelte-counter@"+digest+"/entry.js", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", resp.StatusCode, string(body))
	}
	if string(body) != "export default 1;" {
		t.Fatalf("unexpected body: %q", string(body))
	}
	if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := resp.Header.Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if got := resp.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/javascript") {
		t.Fatalf("Content-Type = %q, want text/javascript", got)
	}

	// 2. Valid CSS bundle
	cssReq := httptest.NewRequest(http.MethodGet, "/ext/grtblog-demo/svelte-counter@"+digest+"/style.css", nil)
	cssResp, _ := app.Test(cssReq)
	_ = cssResp.Body.Close()
	if cssResp.StatusCode != http.StatusOK || !strings.HasPrefix(cssResp.Header.Get("Content-Type"), "text/css") {
		t.Fatalf("CSS response unexpected: status=%d ct=%q", cssResp.StatusCode, cssResp.Header.Get("Content-Type"))
	}

	// 3. Adversarial requests must never succeed
	badPaths := []string{
		"/ext/grtblog-demo/svelte-counter@" + digest + "/../extension.json",
		"/ext/grtblog-demo/svelte-counter@" + digest + "/%2e%2e/extension.json",
		"/ext/grtblog-demo/svelte-counter@" + digest + "/evil.html",
		"/ext/grtblog-demo/svelte-counter@bad-digest/entry.js",
		"/ext/grtblog-demo/svelte-counter@" + digest + "/missing.js",
	}
	for _, p := range badPaths {
		badReq := httptest.NewRequest(http.MethodGet, p, nil)
		badResp, err := app.Test(badReq)
		if err != nil {
			t.Fatalf("app.Test(%s) err: %v", p, err)
		}
		_ = badResp.Body.Close()
		if badResp.StatusCode == http.StatusOK {
			t.Errorf("expected non-200 for %s, got 200", p)
		}
	}
}

type handlerTestExtRepo struct {
	items map[string]*domainext.Extension
}

func (r *handlerTestExtRepo) ListSources(context.Context) ([]*domainext.Source, error) {
	return nil, nil
}
func (r *handlerTestExtRepo) GetSourceByID(context.Context, int64) (*domainext.Source, error) {
	return nil, domainext.ErrSourceNotFound
}
func (r *handlerTestExtRepo) CreateSource(context.Context, *domainext.Source) error { return nil }
func (r *handlerTestExtRepo) UpdateSource(context.Context, *domainext.Source) error { return nil }
func (r *handlerTestExtRepo) DeleteSource(context.Context, int64) error             { return nil }
func (r *handlerTestExtRepo) ListExtensions(context.Context) ([]*domainext.Extension, error) {
	return nil, nil
}
func (r *handlerTestExtRepo) ListExtensionsBySourceID(context.Context, int64) ([]*domainext.Extension, error) {
	return nil, nil
}
func (r *handlerTestExtRepo) GetExtensionByID(context.Context, int64) (*domainext.Extension, error) {
	return nil, domainext.ErrExtensionNotFound
}
func (r *handlerTestExtRepo) GetExtensionByExtID(_ context.Context, extID string) (*domainext.Extension, error) {
	if item, ok := r.items[extID]; ok {
		return item, nil
	}
	return nil, domainext.ErrExtensionNotFound
}
func (r *handlerTestExtRepo) CreateExtension(context.Context, *domainext.Extension) error { return nil }
func (r *handlerTestExtRepo) UpdateExtension(context.Context, *domainext.Extension) error { return nil }
func (r *handlerTestExtRepo) DeleteExtension(context.Context, int64) error                { return nil }

func TestResolvePublicExtensionsHandler(t *testing.T) {
	digest := strings.Repeat("d", 64)
	manifest, _ := json.Marshal(appext.ExtensionManifest{
		SchemaVersion: 1,
		Name:          "svelte-counter",
		Version:       "0.1.0",
		Kind:          "block",
		DisplayName:   "Counter",
		Engine:        &appext.EngineSpec{SDK: 1},
		Entry:         "dist/entry.js",
		Style:         "dist/style.css",
		Isolation:     "shadow",
		Block:         &appext.BlockMeta{Label: "Counter", InsertTemplate: "::: ext use=\"grtblog-demo/svelte-counter\"\n:::"},
	})
	repo := &handlerTestExtRepo{
		items: map[string]*domainext.Extension{
			"grtblog-demo/svelte-counter": {
				ExtID:       "grtblog-demo/svelte-counter",
				Namespace:   "grtblog-demo",
				Name:        "svelte-counter",
				Kind:        "block",
				Version:     "0.1.0",
				Isolation:   "shadow",
				FilesDigest: digest,
				Manifest:    manifest,
				Enabled:     true,
			},
			"grtblog-demo/disabled": {
				ExtID:       "grtblog-demo/disabled",
				Namespace:   "grtblog-demo",
				Name:        "disabled",
				Kind:        "block",
				Version:     "0.1.0",
				Isolation:   "shadow",
				FilesDigest: digest,
				Manifest:    manifest,
				Enabled:     false,
			},
		},
	}

	svc := appext.NewService(repo, nil, nil, nil, nil)
	app := fiber.New()
	h := NewExtensionHandler(svc, nil)
	app.Get("/api/v2/public/extensions/resolve", h.ResolvePublic)

	req := httptest.NewRequest(http.MethodGet, "/api/v2/public/extensions/resolve?ids=grtblog-demo/svelte-counter,grtblog-demo/disabled,invalid", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", resp.StatusCode, string(body))
	}
	if !strings.Contains(string(body), "/ext/grtblog-demo/svelte-counter@"+digest+"/entry.js") {
		t.Fatalf("expected resolved entry URL in response, got %s", string(body))
	}
	if strings.Contains(string(body), "grtblog-demo/disabled") {
		t.Fatalf("disabled extension must not be returned, got %s", string(body))
	}
}

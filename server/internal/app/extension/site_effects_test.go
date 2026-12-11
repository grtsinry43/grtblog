package extension

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	domainext "github.com/grtsinry43/grtblog-v2/server/internal/domain/extension"
)

func TestSiteEffectsConfigValidationAndPublicResolution(t *testing.T) {
	ctx := context.Background()
	repo := newMemRepo()
	cfgRepo := newMemSysConfigRepo()
	svc := NewService(repo, nil, nil, nil, nil)
	svc.SetConfigRepository(cfgRepo)

	// Seed one enabled site-effect and one enabled block extension
	_ = repo.CreateExtension(ctx, &domainext.Extension{
		SourceID: 1, ExtID: "grtblog/festive", Namespace: "grtblog", Name: "festive",
		Kind: "site-effect", Version: "0.1.0", Isolation: "light", CommitSHA: "aaa", FilesDigest: "d1", Enabled: true,
		Manifest: json.RawMessage(`{"schemaVersion":1,"name":"festive","version":"0.1.0","kind":"site-effect","displayName":"Festive","engine":{"sdk":1},"entry":"dist/entry.js","style":"dist/style.css"}`),
	})
	_ = repo.CreateExtension(ctx, &domainext.Extension{
		SourceID: 1, ExtID: "grtblog/video", Namespace: "grtblog", Name: "video",
		Kind: "block", Version: "0.1.0", Isolation: "shadow", CommitSHA: "aaa", FilesDigest: "d2", Enabled: true,
		Manifest: json.RawMessage(`{"schemaVersion":1,"name":"video","version":"0.1.0","kind":"block","displayName":"Video","engine":{"sdk":1},"entry":"dist/entry.js"}`),
	})

	// Default is disabled and empty
	pub, err := svc.GetPublicSiteEffects(ctx)
	if err != nil || pub.Enabled || len(pub.Rules) != 0 || len(pub.Extensions) != 0 {
		t.Fatalf("unexpected default public site effects: %+v err=%v", pub, err)
	}

	// Invalid date range fails
	_, err = svc.UpdateSiteEffects(ctx, SiteEffectsConfig{
		Enabled: true,
		Rules: []SiteEffectRule{
			{Use: "grtblog/festive", Enabled: true, Schedule: &SiteEffectSchedule{Type: "range", Start: "bad", End: "12-31"}},
		},
	})
	if !errors.Is(err, domainext.ErrInvalidManifest) {
		t.Fatalf("expected ErrInvalidManifest for bad date range, got %v", err)
	}

	// Save valid config including a block extension (should be filtered out on public read)
	saved, err := svc.UpdateSiteEffects(ctx, SiteEffectsConfig{
		Enabled: true,
		Rules: []SiteEffectRule{
			{
				Use:      "grtblog/festive",
				Enabled:  true,
				Params:   map[string]string{"theme": "snow"},
				Schedule: &SiteEffectSchedule{Type: "range", Start: "12-20", End: "01-15"},
				Routes:   []string{"*"},
			},
			{
				Use:     "grtblog/video",
				Enabled: true,
				Routes:  []string{"*"},
			},
		},
	})
	if err != nil {
		t.Fatalf("UpdateSiteEffects: %v", err)
	}
	if !saved.Enabled || len(saved.Rules) != 2 {
		t.Fatalf("unexpected saved config: %+v", saved)
	}

	pub, err = svc.GetPublicSiteEffects(ctx)
	if err != nil {
		t.Fatalf("GetPublicSiteEffects: %v", err)
	}
	if !pub.Enabled || len(pub.Rules) != 1 || len(pub.Extensions) != 1 || pub.Extensions[0].ID != "grtblog/festive" {
		t.Fatalf("expected only site-effect in public response, got %+v", pub)
	}

	// Disabling global switch returns empty public payload
	if _, err := svc.UpdateSiteEffects(ctx, SiteEffectsConfig{Enabled: false, Rules: saved.Rules}); err != nil {
		t.Fatalf("disable site effects: %v", err)
	}
	pub, err = svc.GetPublicSiteEffects(ctx)
	if err != nil || pub.Enabled || len(pub.Rules) != 0 {
		t.Fatalf("expected empty public payload when disabled, got %+v err=%v", pub, err)
	}
}

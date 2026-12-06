package extension

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	domainconfig "github.com/grtsinry43/grtblog-v2/server/internal/domain/config"
	domainext "github.com/grtsinry43/grtblog-v2/server/internal/domain/extension"
)

type memSysConfigRepo struct {
	data map[string]domainconfig.SysConfig
}

func newMemSysConfigRepo() *memSysConfigRepo {
	return &memSysConfigRepo{data: map[string]domainconfig.SysConfig{}}
}

func (m *memSysConfigRepo) GetByKey(_ context.Context, key string) (*domainconfig.SysConfig, error) {
	v, ok := m.data[key]
	if !ok {
		return nil, domainconfig.ErrSysConfigNotFound
	}
	cp := v
	return &cp, nil
}

func (m *memSysConfigRepo) List(_ context.Context, keys []string) ([]domainconfig.SysConfig, error) {
	out := make([]domainconfig.SysConfig, 0, len(keys))
	for _, k := range keys {
		if v, ok := m.data[k]; ok {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *memSysConfigRepo) Upsert(_ context.Context, configs []domainconfig.SysConfig) error {
	for _, cfg := range configs {
		m.data[cfg.Key] = cfg
	}
	return nil
}

func TestExtensionTierModeAndOfficialProtection(t *testing.T) {
	ctx := context.Background()
	repo := newMemRepo()
	cfgRepo := newMemSysConfigRepo()
	svc := NewService(repo, nil, nil, nil, nil)
	svc.SetConfigRepository(cfgRepo)

	officialSrc := &domainext.Source{
		Name:          domainext.OfficialSourceName,
		GitURL:        domainext.OfficialSourceGitURL,
		Ref:           domainext.OfficialSourceRef,
		Namespace:     domainext.OfficialSourceNamespace,
		Trust:         domainext.TrustOfficial,
		CachedCatalog: json.RawMessage(`{"commitSha":"aaa","namespace":"grtblog","extensions":[{"extId":"grtblog/video","name":"video","path":"packages/video","valid":true}]}`),
	}
	if err := repo.CreateSource(ctx, officialSrc); err != nil {
		t.Fatalf("seed official source: %v", err)
	}

	communitySrc := &domainext.Source{
		Name:          "Community Repo",
		GitURL:        "https://example.com/community.git",
		Ref:           "main",
		Namespace:     "third-party",
		Trust:         domainext.TrustCommunity,
		CachedCatalog: json.RawMessage(`{"commitSha":"bbb","namespace":"third-party","extensions":[{"extId":"third-party/widget","name":"widget","path":"packages/widget","valid":true}]}`),
	}
	if err := repo.CreateSource(ctx, communitySrc); err != nil {
		t.Fatalf("seed community source: %v", err)
	}

	// Default mode is official
	settings, err := svc.GetSettings(ctx)
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if settings.Mode != domainext.ModeOfficial || settings.DisclaimerAccepted {
		t.Fatalf("unexpected default settings: %+v", settings)
	}

	// Official source cannot be deleted or redirected
	if err := svc.DeleteSource(ctx, officialSrc.ID); !errors.Is(err, domainext.ErrOfficialSourceProtected) {
		t.Fatalf("expected ErrOfficialSourceProtected, got %v", err)
	}
	newURL := "https://evil.example.com/hijack.git"
	if _, err := svc.UpdateSource(ctx, officialSrc.ID, UpdateSourceInput{GitURL: &newURL}); !errors.Is(err, domainext.ErrOfficialSourceProtected) {
		t.Fatalf("expected ErrOfficialSourceProtected on gitUrl change, got %v", err)
	}

	// Official mode blocks creating community sources and hides community catalog items
	if _, err := svc.CreateSource(ctx, CreateSourceInput{Name: "X", GitURL: "https://example.com/x.git"}); !errors.Is(err, domainext.ErrModeRestricted) {
		t.Fatalf("expected ErrModeRestricted on CreateSource in official mode, got %v", err)
	}
	cat, err := svc.ListCatalog(ctx)
	if err != nil {
		t.Fatalf("ListCatalog: %v", err)
	}
	if len(cat.Sources) != 1 || cat.Sources[0].Trust != domainext.TrustOfficial || len(cat.Items) != 1 {
		t.Fatalf("expected only official source/item in official mode, got sources=%d items=%d", len(cat.Sources), len(cat.Items))
	}

	// Upgrading without disclaimer fails
	if _, err := svc.UpdateMode(ctx, domainext.ModeCommunity, false); !errors.Is(err, domainext.ErrDisclaimerRequired) {
		t.Fatalf("expected ErrDisclaimerRequired, got %v", err)
	}

	// Upgrading with disclaimer succeeds and exposes community catalog
	upRes, err := svc.UpdateMode(ctx, domainext.ModeDeveloper, true)
	if err != nil {
		t.Fatalf("UpdateMode(developer): %v", err)
	}
	if upRes.Mode != domainext.ModeDeveloper || !upRes.DisclaimerAccepted {
		t.Fatalf("unexpected upgrade result: %+v", upRes)
	}
	cat, err = svc.ListCatalog(ctx)
	if err != nil {
		t.Fatalf("ListCatalog in developer mode: %v", err)
	}
	if len(cat.Sources) != 2 || len(cat.Items) != 2 {
		t.Fatalf("expected both sources/items in developer mode, got sources=%d items=%d", len(cat.Sources), len(cat.Items))
	}

	// Seed one official + one community installed extension (both enabled)
	officialExt := &domainext.Extension{
		SourceID: officialSrc.ID, ExtID: "grtblog/video", Namespace: "grtblog", Name: "video",
		Kind: "block", Version: "0.1.0", CommitSHA: "aaa", FilesDigest: "d1", Enabled: true,
	}
	communityExt := &domainext.Extension{
		SourceID: communitySrc.ID, ExtID: "third-party/widget", Namespace: "third-party", Name: "widget",
		Kind: "block", Version: "0.1.0", CommitSHA: "bbb", FilesDigest: "d2", Enabled: true,
	}
	_ = repo.CreateExtension(ctx, officialExt)
	_ = repo.CreateExtension(ctx, communityExt)

	// Downgrading to official auto-disables community extensions but keeps official enabled
	downRes, err := svc.UpdateMode(ctx, domainext.ModeOfficial, false)
	if err != nil {
		t.Fatalf("UpdateMode(official): %v", err)
	}
	if downRes.DisabledCount != 1 {
		t.Fatalf("expected DisabledCount=1, got %d", downRes.DisabledCount)
	}
	gotOfficial, _ := repo.GetExtensionByID(ctx, officialExt.ID)
	gotCommunity, _ := repo.GetExtensionByID(ctx, communityExt.ID)
	if !gotOfficial.Enabled || gotCommunity.Enabled {
		t.Fatalf("expected official enabled=true (%v) and community enabled=false (%v)", gotOfficial.Enabled, gotCommunity.Enabled)
	}

	// Re-enabling community extension in official mode is rejected
	if _, err := svc.SetEnabled(ctx, communityExt.ID, true); !errors.Is(err, domainext.ErrModeRestricted) {
		t.Fatalf("expected ErrModeRestricted on re-enable in official mode, got %v", err)
	}
}

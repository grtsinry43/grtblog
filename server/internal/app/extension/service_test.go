package extension

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	appEvent "github.com/grtsinry43/grtblog-v2/server/internal/app/event"
	domainext "github.com/grtsinry43/grtblog-v2/server/internal/domain/extension"
	"github.com/grtsinry43/grtblog-v2/server/internal/security/secretbox"
)

type memRepo struct {
	sources    map[int64]*domainext.Source
	extensions map[int64]*domainext.Extension
	nextSrcID  int64
	nextExtID  int64
}

func newMemRepo() *memRepo {
	return &memRepo{
		sources:    map[int64]*domainext.Source{},
		extensions: map[int64]*domainext.Extension{},
		nextSrcID:  1,
		nextExtID:  1,
	}
}

func (m *memRepo) ListSources(context.Context) ([]*domainext.Source, error) {
	var out []*domainext.Source
	for _, s := range m.sources {
		cp := *s
		out = append(out, &cp)
	}
	return out, nil
}

func (m *memRepo) GetSourceByID(_ context.Context, id int64) (*domainext.Source, error) {
	s, ok := m.sources[id]
	if !ok {
		return nil, domainext.ErrSourceNotFound
	}
	cp := *s
	return &cp, nil
}

func (m *memRepo) CreateSource(_ context.Context, src *domainext.Source) error {
	for _, existing := range m.sources {
		if existing.GitURL == src.GitURL {
			return domainext.ErrSourceURLConflict
		}
	}
	src.ID = m.nextSrcID
	m.nextSrcID++
	src.CreatedAt = time.Now()
	src.UpdatedAt = src.CreatedAt
	cp := *src
	m.sources[src.ID] = &cp
	return nil
}

func (m *memRepo) UpdateSource(_ context.Context, src *domainext.Source) error {
	if _, ok := m.sources[src.ID]; !ok {
		return domainext.ErrSourceNotFound
	}
	cp := *src
	cp.UpdatedAt = time.Now()
	m.sources[src.ID] = &cp
	return nil
}

func (m *memRepo) DeleteSource(_ context.Context, id int64) error {
	if _, ok := m.sources[id]; !ok {
		return domainext.ErrSourceNotFound
	}
	for _, ext := range m.extensions {
		if ext.SourceID == id {
			return domainext.ErrSourceHasInstalledExtensions
		}
	}
	delete(m.sources, id)
	return nil
}

func (m *memRepo) ListExtensions(context.Context) ([]*domainext.Extension, error) {
	var out []*domainext.Extension
	for _, e := range m.extensions {
		cp := *e
		out = append(out, &cp)
	}
	return out, nil
}

func (m *memRepo) ListExtensionsBySourceID(_ context.Context, sourceID int64) ([]*domainext.Extension, error) {
	var out []*domainext.Extension
	for _, e := range m.extensions {
		if e.SourceID == sourceID {
			cp := *e
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (m *memRepo) GetExtensionByID(_ context.Context, id int64) (*domainext.Extension, error) {
	e, ok := m.extensions[id]
	if !ok {
		return nil, domainext.ErrExtensionNotFound
	}
	cp := *e
	return &cp, nil
}

func (m *memRepo) GetExtensionByExtID(_ context.Context, extID string) (*domainext.Extension, error) {
	for _, e := range m.extensions {
		if e.ExtID == extID {
			cp := *e
			return &cp, nil
		}
	}
	return nil, domainext.ErrExtensionNotFound
}

func (m *memRepo) CreateExtension(_ context.Context, ext *domainext.Extension) error {
	for _, e := range m.extensions {
		if e.ExtID == ext.ExtID {
			return domainext.ErrExtensionConflict
		}
	}
	ext.ID = m.nextExtID
	m.nextExtID++
	ext.InstalledAt = time.Now()
	ext.UpdatedAt = ext.InstalledAt
	cp := *ext
	m.extensions[ext.ID] = &cp
	return nil
}

func (m *memRepo) UpdateExtension(_ context.Context, ext *domainext.Extension) error {
	if _, ok := m.extensions[ext.ID]; !ok {
		return domainext.ErrExtensionNotFound
	}
	cp := *ext
	cp.UpdatedAt = time.Now()
	m.extensions[ext.ID] = &cp
	return nil
}

func (m *memRepo) DeleteExtension(_ context.Context, id int64) error {
	if _, ok := m.extensions[id]; !ok {
		return domainext.ErrExtensionNotFound
	}
	delete(m.extensions, id)
	return nil
}

type memStore struct {
	digests map[string]map[string][]byte
}

func newMemStore() *memStore {
	return &memStore{digests: map[string]map[string][]byte{}}
}

func (s *memStore) key(ns, name, digest string) string { return ns + "/" + name + "@" + digest }

func (s *memStore) HasDigest(ns, name, digest string) bool {
	_, ok := s.digests[s.key(ns, name, digest)]
	return ok
}

func (s *memStore) WriteDist(ns, name, digest string, files map[string][]byte) error {
	s.digests[s.key(ns, name, digest)] = files
	return nil
}

func (s *memStore) PruneExcept(ns, name string, keep ...string) error {
	keepSet := map[string]bool{}
	for _, d := range keep {
		if d != "" {
			keepSet[s.key(ns, name, d)] = true
		}
	}
	prefix := ns + "/" + name + "@"
	for k := range s.digests {
		if strings.HasPrefix(k, prefix) && !keepSet[k] {
			delete(s.digests, k)
		}
	}
	return nil
}

func (s *memStore) RemoveAll(ns, name string) error {
	prefix := ns + "/" + name + "@"
	for k := range s.digests {
		if strings.HasPrefix(k, prefix) {
			delete(s.digests, k)
		}
	}
	return nil
}

type stubFetcher struct {
	repo      *FetchedRepo
	lastToken string
	calls     int
}

func (f *stubFetcher) Fetch(_ context.Context, _, _, authToken string) (*FetchedRepo, error) {
	f.calls++
	f.lastToken = authToken
	return f.repo, nil
}

type recordingBus struct {
	events []appEvent.Event
}

func (b *recordingBus) Publish(_ context.Context, ev appEvent.Event) error {
	b.events = append(b.events, ev)
	return nil
}

func (b *recordingBus) Subscribe(string, appEvent.Handler) {}

func buildFetchedFixture(commitSHA, version, entryCode string) *FetchedRepo {
	repoRaw := validRepoJSON()
	repo, _ := ValidateRepoManifest(repoRaw)
	manifestRaw := []byte(fmt.Sprintf(`{
		"schemaVersion": 1,
		"name": "svelte-counter",
		"version": %q,
		"kind": "block",
		"displayName": "Counter",
		"engine": {"sdk": 1},
		"entry": "dist/entry.js",
		"style": "dist/style.css",
		"block": {"label": "Counter", "attrs": [], "insertTemplate": "::: ext use=\"grtblog-demo/svelte-counter\"\n:::"}
	}`, version))
	styleCode := ".c{color:teal}"
	lockRaw := validLockfileJSON(entryCode, styleCode)
	return &FetchedRepo{
		CommitSHA:       commitSHA,
		RepoManifestRaw: repoRaw,
		RepoManifest:    repo,
		Extensions: map[string]*FetchedExtension{
			"svelte-counter": {
				Name:        "svelte-counter",
				Path:        "packages/svelte-counter",
				ManifestRaw: manifestRaw,
				LockfileRaw: lockRaw,
				DistFiles: map[string][]byte{
					"dist/entry.js":  []byte(entryCode),
					"dist/style.css": []byte(styleCode),
				},
				ActualStats: map[string]ActualFileStat{
					"dist/entry.js":  {SHA256: sha256Hex(entryCode), Size: int64(len(entryCode))},
					"dist/style.css": {SHA256: sha256Hex(styleCode), Size: int64(len(styleCode))},
				},
			},
		},
	}
}

func TestServiceFullLifecycleAndSecurity(t *testing.T) {
	ctx := context.Background()
	repo := newMemRepo()
	store := newMemStore()
	box, _ := secretbox.NewFromSecret("unit-test-secret", "extension-token-v1")
	bus := &recordingBus{}
	fetcher := &stubFetcher{repo: buildFetchedFixture("sha-v1", "1.0.0", "export default {v:1};")}
	svc := NewService(repo, fetcher, store, box, bus)

	// 1. Create source with token (public IP HTTPS literal avoids DNS dependency in sandbox)
	src, err := svc.CreateSource(ctx, CreateSourceInput{
		Name:      "Demo",
		GitURL:    "https://1.1.1.1/demo/exts.git",
		AuthToken: "ghp_secret_123",
	})
	if err != nil {
		t.Fatalf("CreateSource failed: %v", err)
	}
	if !src.HasAuthToken {
		t.Fatalf("expected HasAuthToken=true")
	}

	// 2. Sync decrypts token and previews installable package
	sync1, err := svc.SyncSource(ctx, src.ID)
	if err != nil {
		t.Fatalf("SyncSource failed: %v", err)
	}
	if fetcher.lastToken != "ghp_secret_123" {
		t.Fatalf("expected decrypted token passed to fetcher, got %q", fetcher.lastToken)
	}
	if len(sync1.Extensions) != 1 || !sync1.Extensions[0].Valid || sync1.Extensions[0].Installed {
		t.Fatalf("unexpected sync item: %+v", sync1.Extensions)
	}

	// 3. Install rejects commit SHA mismatch (TOCTOU guard)
	if _, err := svc.Install(ctx, InstallInput{
		SourceID: src.ID, Name: "svelte-counter", ExpectedCommitSHA: "stale-sha",
	}); !errors.Is(err, domainext.ErrCommitMismatch) {
		t.Fatalf("expected ErrCommitMismatch, got %v", err)
	}

	// 4. Install succeeds with reviewed SHA
	ext, err := svc.Install(ctx, InstallInput{
		SourceID: src.ID, Name: "svelte-counter", ExpectedCommitSHA: "sha-v1",
	})
	if err != nil {
		t.Fatalf("Install failed: %v", err)
	}
	digestV1 := ext.FilesDigest

	// Cannot delete source while extension installed
	if err := svc.DeleteSource(ctx, src.ID); !errors.Is(err, domainext.ErrSourceHasInstalledExtensions) {
		t.Fatalf("expected ErrSourceHasInstalledExtensions, got %v", err)
	}

	// 5. Remote advances to v2 -> sync reports diff without auto-upgrading
	fetcher.repo = buildFetchedFixture("sha-v2", "1.1.0", "export default {v:2};")
	sync2, err := svc.SyncSource(ctx, src.ID)
	if err != nil {
		t.Fatalf("SyncSource v2 failed: %v", err)
	}
	if !sync2.Extensions[0].HasUpdate || len(sync2.Extensions[0].ChangedFiles) != 1 {
		t.Fatalf("expected HasUpdate and 1 changed file, got %+v", sync2.Extensions[0])
	}

	// 6. Upgrade to v2 and v3 -> v1 is pruned, v2 kept as previous
	ext, err = svc.Upgrade(ctx, ext.ID, "sha-v2")
	if err != nil {
		t.Fatalf("Upgrade v2 failed: %v", err)
	}
	digestV2 := ext.FilesDigest
	if !store.HasDigest("grtblog-demo", "svelte-counter", digestV1) {
		t.Fatalf("expected v1 kept as previous after v2 upgrade")
	}

	fetcher.repo = buildFetchedFixture("sha-v3", "1.2.0", "export default {v:3};")
	ext, err = svc.Upgrade(ctx, ext.ID, "sha-v3")
	if err != nil {
		t.Fatalf("Upgrade v3 failed: %v", err)
	}
	digestV3 := ext.FilesDigest
	if store.HasDigest("grtblog-demo", "svelte-counter", digestV1) {
		t.Fatalf("expected v1 pruned after v3 upgrade")
	}
	if !store.HasDigest("grtblog-demo", "svelte-counter", digestV2) || !store.HasDigest("grtblog-demo", "svelte-counter", digestV3) {
		t.Fatalf("expected v2 and v3 present")
	}

	// 7. Rollback restores v2
	ext, err = svc.Rollback(ctx, ext.ID)
	if err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}
	if ext.Version != "1.1.0" || ext.FilesDigest != digestV2 || ext.PreviousFilesDigest != digestV3 {
		t.Fatalf("unexpected rollback state: %+v", ext)
	}

	// 8. Toggle & Uninstall
	ext, err = svc.SetEnabled(ctx, ext.ID, false)
	if err != nil || ext.Enabled {
		t.Fatalf("SetEnabled(false) failed: ext=%+v err=%v", ext, err)
	}
	if err := svc.Uninstall(ctx, ext.ID); err != nil {
		t.Fatalf("Uninstall failed: %v", err)
	}
	if store.HasDigest("grtblog-demo", "svelte-counter", digestV2) || store.HasDigest("grtblog-demo", "svelte-counter", digestV3) {
		t.Fatalf("expected all digests cleaned on uninstall")
	}
	if err := svc.DeleteSource(ctx, src.ID); err != nil {
		t.Fatalf("DeleteSource after uninstall failed: %v", err)
	}
	if len(bus.events) != 6 {
		t.Fatalf("expected 6 extension.updated events, got %d", len(bus.events))
	}
}

func TestServiceCatalogCacheHashDiffAndTTLCheckUpdates(t *testing.T) {
	ctx := context.Background()
	repo := newMemRepo()
	store := newMemStore()
	fetcher := &stubFetcher{repo: buildFetchedFixture("sha-1", "1.0.0", "export default {v:1};")}
	svc := NewService(repo, fetcher, store, nil, nil)

	src, err := svc.CreateSource(ctx, CreateSourceInput{
		Name:   "Official",
		GitURL: "https://1.1.1.1/demo/exts.git",
	})
	if err != nil {
		t.Fatalf("CreateSource failed: %v", err)
	}

	// Sync persists cached catalog
	if _, err := svc.SyncSource(ctx, src.ID); err != nil {
		t.Fatalf("SyncSource failed: %v", err)
	}
	if fetcher.calls != 1 {
		t.Fatalf("expected 1 fetch after SyncSource, got %d", fetcher.calls)
	}

	// ListCatalog reads cached catalog without calling fetcher
	cat1, err := svc.ListCatalog(ctx)
	if err != nil {
		t.Fatalf("ListCatalog failed: %v", err)
	}
	if fetcher.calls != 1 {
		t.Fatalf("expected ListCatalog to make 0 fetch calls, total now %d", fetcher.calls)
	}
	if len(cat1.Items) != 1 || cat1.Items[0].Installed || cat1.UpdatableCount != 0 {
		t.Fatalf("unexpected initial catalog: %+v", cat1)
	}

	// Install marks item installed dynamically in ListCatalog
	ext, err := svc.Install(ctx, InstallInput{
		SourceID:          src.ID,
		Name:              "svelte-counter",
		ExpectedCommitSHA: "sha-1",
	})
	if err != nil {
		t.Fatalf("Install failed: %v", err)
	}
	fetcher.calls = 0

	cat2, err := svc.ListCatalog(ctx)
	if err != nil {
		t.Fatalf("ListCatalog after install failed: %v", err)
	}
	if !cat2.Items[0].Installed || cat2.Items[0].HasUpdate {
		t.Fatalf("expected installed=true hasUpdate=false, got %+v", cat2.Items[0])
	}

	// Unrelated commit bump (same version, same dist digest, same manifest) must NOT mark HasUpdate
	fetcher.repo = buildFetchedFixture("sha-2-unrelated", "1.0.0", "export default {v:1};")
	catCheckFresh, err := svc.CheckUpdates(ctx, false)
	if err != nil {
		t.Fatalf("CheckUpdates(false) on fresh source failed: %v", err)
	}
	if fetcher.calls != 0 || catCheckFresh.CheckedSources != 0 {
		t.Fatalf("expected fresh source skipped by 30m TTL, calls=%d checked=%d", fetcher.calls, catCheckFresh.CheckedSources)
	}

	// Force check pulls sha-2-unrelated, but HasUpdate remains false due to identical hashes/manifest
	catForceSame, err := svc.CheckUpdates(ctx, true)
	if err != nil {
		t.Fatalf("CheckUpdates(true) failed: %v", err)
	}
	if fetcher.calls != 1 || catForceSame.CheckedSources != 1 {
		t.Fatalf("expected force check to pull 1 source, calls=%d checked=%d", fetcher.calls, catForceSame.CheckedSources)
	}
	if catForceSame.Items[0].HasUpdate || catForceSame.UpdatableCount != 0 {
		t.Fatalf("expected unrelated commit NOT to report update, got item=%+v updatable=%d", catForceSame.Items[0], catForceSame.UpdatableCount)
	}

	// Stale source (> 30m) + actual new version triggers automatic update discovery on CheckUpdates(false)
	staleTime := time.Now().UTC().Add(-31 * time.Minute)
	storedSrc, _ := repo.GetSourceByID(ctx, src.ID)
	storedSrc.LastSyncedAt = &staleTime
	_ = repo.UpdateSource(ctx, storedSrc)

	fetcher.repo = buildFetchedFixture("sha-3-real-update", "1.1.0", "export default {v:2};")
	fetcher.calls = 0
	catStaleUpdate, err := svc.CheckUpdates(ctx, false)
	if err != nil {
		t.Fatalf("CheckUpdates(false) on stale source failed: %v", err)
	}
	if fetcher.calls != 1 || catStaleUpdate.CheckedSources != 1 {
		t.Fatalf("expected stale source to be checked, calls=%d checked=%d", fetcher.calls, catStaleUpdate.CheckedSources)
	}
	if !catStaleUpdate.Items[0].HasUpdate || catStaleUpdate.UpdatableCount != 1 {
		t.Fatalf("expected real update flagged, got item=%+v updatable=%d", catStaleUpdate.Items[0], catStaleUpdate.UpdatableCount)
	}

	// Cleanup
	_ = svc.Uninstall(ctx, ext.ID)
}

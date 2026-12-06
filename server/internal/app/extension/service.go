package extension

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	appEvent "github.com/grtsinry43/grtblog-v2/server/internal/app/event"
	domainconfig "github.com/grtsinry43/grtblog-v2/server/internal/domain/config"
	domainext "github.com/grtsinry43/grtblog-v2/server/internal/domain/extension"
	"github.com/grtsinry43/grtblog-v2/server/internal/security/secretbox"
	"github.com/grtsinry43/grtblog-v2/server/internal/security/ssrf"
)

const (
	EventExtensionUpdated         = "extension.updated"
	defaultUpdateCheckTTL         = 30 * time.Minute
	configKeyExtensionMode        = "extension.mode"
	configKeyDisclaimerAcceptedAt = "extension.community_disclaimer_accepted_at"
)

type Settings struct {
	Mode                 string `json:"mode"`
	DisclaimerAccepted   bool   `json:"disclaimerAccepted"`
	DisclaimerAcceptedAt string `json:"disclaimerAcceptedAt"`
}

type UpdateModeResult struct {
	Settings
	DisabledCount int `json:"disabledCount"`
}

type Service struct {
	repo    domainext.Repository
	cfgRepo domainconfig.SysConfigRepository
	fetcher GitFetcher
	store   AssetStore
	box     *secretbox.Box
	bus     appEvent.Bus
	checkMu sync.Mutex
}

func NewService(
	repo domainext.Repository,
	fetcher GitFetcher,
	store AssetStore,
	box *secretbox.Box,
	bus appEvent.Bus,
) *Service {
	if bus == nil {
		bus = appEvent.NopBus{}
	}
	return &Service{
		repo:    repo,
		fetcher: fetcher,
		store:   store,
		box:     box,
		bus:     bus,
	}
}

func (s *Service) SetConfigRepository(cfgRepo domainconfig.SysConfigRepository) {
	s.cfgRepo = cfgRepo
}

func normalizeMode(raw string) string {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case domainext.ModeCommunity:
		return domainext.ModeCommunity
	case domainext.ModeDeveloper:
		return domainext.ModeDeveloper
	default:
		return domainext.ModeOfficial
	}
}

func normalizeSourceTrust(trust string) string {
	if strings.TrimSpace(trust) == domainext.TrustOfficial {
		return domainext.TrustOfficial
	}
	return domainext.TrustCommunity
}

func (s *Service) GetSettings(ctx context.Context) (Settings, error) {
	if s.cfgRepo == nil {
		// Unconfigured in-memory service (e.g. legacy unit tests without sys_config): allow all modes.
		return Settings{
			Mode:               domainext.ModeDeveloper,
			DisclaimerAccepted: true,
		}, nil
	}

	items, err := s.cfgRepo.List(ctx, []string{configKeyExtensionMode, configKeyDisclaimerAcceptedAt})
	if err != nil {
		return Settings{}, err
	}
	kv := make(map[string]string, len(items))
	for _, it := range items {
		kv[it.Key] = strings.TrimSpace(it.Value)
	}
	mode := normalizeMode(kv[configKeyExtensionMode])
	acceptedAt := kv[configKeyDisclaimerAcceptedAt]
	return Settings{
		Mode:                 mode,
		DisclaimerAccepted:   acceptedAt != "",
		DisclaimerAcceptedAt: acceptedAt,
	}, nil
}

func (s *Service) allowsCommunity(ctx context.Context) (bool, error) {
	settings, err := s.GetSettings(ctx)
	if err != nil {
		return false, err
	}
	return settings.Mode == domainext.ModeCommunity || settings.Mode == domainext.ModeDeveloper, nil
}

func (s *Service) UpdateMode(ctx context.Context, rawMode string, acceptDisclaimer bool) (*UpdateModeResult, error) {
	trimmed := strings.TrimSpace(strings.ToLower(rawMode))
	if trimmed != domainext.ModeOfficial && trimmed != domainext.ModeCommunity && trimmed != domainext.ModeDeveloper {
		return nil, fmt.Errorf("%w: %q", domainext.ErrInvalidMode, rawMode)
	}

	current, err := s.GetSettings(ctx)
	if err != nil {
		return nil, err
	}

	acceptedAt := current.DisclaimerAcceptedAt
	if (trimmed == domainext.ModeCommunity || trimmed == domainext.ModeDeveloper) && acceptedAt == "" {
		if !acceptDisclaimer {
			return nil, domainext.ErrDisclaimerRequired
		}
		acceptedAt = time.Now().UTC().Format(time.RFC3339)
	}

	if s.cfgRepo != nil {
		toSave := []domainconfig.SysConfig{
			{
				Key:         configKeyExtensionMode,
				Value:       trimmed,
				GroupPath:   "extension/internal",
				Label:       "扩展运行模式",
				Description: "控制扩展中心权限等级：official / community / developer",
				ValueType:   "string",
				EnumOptions: json.RawMessage("[]"),
				VisibleWhen: json.RawMessage("[]"),
				Sort:        1,
				Meta:        json.RawMessage("{}"),
			},
		}
		if acceptedAt != current.DisclaimerAcceptedAt {
			toSave = append(toSave, domainconfig.SysConfig{
				Key:         configKeyDisclaimerAcceptedAt,
				Value:       acceptedAt,
				GroupPath:   "extension/internal",
				Label:       "第三方扩展免责声明同意时间",
				Description: "管理员同意第三方扩展风险提示的时间戳（RFC3339）",
				ValueType:   "string",
				EnumOptions: json.RawMessage("[]"),
				VisibleWhen: json.RawMessage("[]"),
				Sort:        2,
				Meta:        json.RawMessage("{}"),
			})
		}
		if err := s.cfgRepo.Upsert(ctx, toSave); err != nil {
			return nil, err
		}
	}

	disabledCount := 0
	if trimmed == domainext.ModeOfficial {
		count, err := s.disableCommunityExtensions(ctx)
		if err != nil {
			return nil, err
		}
		disabledCount = count
	}

	return &UpdateModeResult{
		Settings: Settings{
			Mode:                 trimmed,
			DisclaimerAccepted:   acceptedAt != "",
			DisclaimerAcceptedAt: acceptedAt,
		},
		DisabledCount: disabledCount,
	}, nil
}

func (s *Service) disableCommunityExtensions(ctx context.Context) (int, error) {
	sources, err := s.repo.ListSources(ctx)
	if err != nil {
		return 0, err
	}
	officialIDs := make(map[int64]bool, len(sources))
	for _, src := range sources {
		if src.IsOfficial() {
			officialIDs[src.ID] = true
		}
	}
	exts, err := s.repo.ListExtensions(ctx)
	if err != nil {
		return 0, err
	}
	disabled := 0
	for _, ext := range exts {
		if !ext.Enabled || officialIDs[ext.SourceID] {
			continue
		}
		ext.Enabled = false
		if err := s.repo.UpdateExtension(ctx, ext); err != nil {
			return disabled, err
		}
		s.publishUpdated(ctx, ext, "auto_disabled")
		disabled++
	}
	return disabled, nil
}

type SourceView struct {
	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	GitURL         string     `json:"gitUrl"`
	Ref            string     `json:"ref"`
	Namespace      string     `json:"namespace"`
	Trust          string     `json:"trust"`
	HasAuthToken   bool       `json:"hasAuthToken"`
	LastCommitSHA  string     `json:"lastCommitSha"`
	LastSyncedAt   *time.Time `json:"lastSyncedAt"`
	LastError      string     `json:"lastError"`
	CachedCount    int        `json:"cachedCount"`
	UpdatableCount int        `json:"updatableCount"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

type CachedCatalogEntry struct {
	ExtID            string             `json:"extId"`
	Name             string             `json:"name"`
	Path             string             `json:"path"`
	Valid            bool               `json:"valid"`
	ValidationErrors []string           `json:"validationErrors,omitempty"`
	Manifest         *ExtensionManifest `json:"manifest,omitempty"`
	ManifestRaw      json.RawMessage    `json:"manifestRaw,omitempty"`
	Lockfile         *Lockfile          `json:"lockfile,omitempty"`
	FilesDigest      string             `json:"filesDigest,omitempty"`
}

type CachedSourceCatalog struct {
	CommitSHA  string               `json:"commitSha"`
	Namespace  string               `json:"namespace"`
	Extensions []CachedCatalogEntry `json:"extensions"`
}

type CatalogItem struct {
	SourceID    int64     `json:"sourceId"`
	SourceName  string    `json:"sourceName"`
	SourceTrust string    `json:"sourceTrust"`
	CommitSHA   string    `json:"commitSha"`
	Namespace   string    `json:"namespace"`
	Lockfile    *Lockfile `json:"lockfile,omitempty"`
	SyncExtensionItem
}

type CatalogResult struct {
	Sources        []SourceView  `json:"sources"`
	Items          []CatalogItem `json:"items"`
	UpdatableCount int           `json:"updatableCount"`
	CheckedSources int           `json:"checkedSources"`
}

type CreateSourceInput struct {
	Name      string
	GitURL    string
	Ref       string
	AuthToken string
}

type UpdateSourceInput struct {
	Name           *string
	GitURL         *string
	Ref            *string
	AuthToken      *string
	ClearAuthToken bool
}

type SyncExtensionItem struct {
	ExtID                   string             `json:"extId"`
	Name                    string             `json:"name"`
	Path                    string             `json:"path"`
	Valid                   bool               `json:"valid"`
	ValidationErrors        []string           `json:"validationErrors,omitempty"`
	Manifest                *ExtensionManifest `json:"manifest,omitempty"`
	FilesDigest             string             `json:"filesDigest,omitempty"`
	Installed               bool               `json:"installed"`
	InstalledID             int64              `json:"installedId,omitempty"`
	InstalledVersion        string             `json:"installedVersion,omitempty"`
	InstalledCommitSHA      string             `json:"installedCommitSha,omitempty"`
	InstalledDigest         string             `json:"installedDigest,omitempty"`
	ConflictWithOtherSource bool               `json:"conflictWithOtherSource,omitempty"`
	HasUpdate               bool               `json:"hasUpdate"`
	AddedFiles              []string           `json:"addedFiles,omitempty"`
	ChangedFiles            []string           `json:"changedFiles,omitempty"`
	RemovedFiles            []string           `json:"removedFiles,omitempty"`
}

type SyncSourceResult struct {
	Source     SourceView          `json:"source"`
	CommitSHA  string              `json:"commitSha"`
	Namespace  string              `json:"namespace"`
	Extensions []SyncExtensionItem `json:"extensions"`
}

type InstallInput struct {
	SourceID          int64
	Name              string
	ExpectedCommitSHA string
}

func toSourceView(s *domainext.Source) SourceView {
	return SourceView{
		ID:            s.ID,
		Name:          s.Name,
		GitURL:        s.GitURL,
		Ref:           s.Ref,
		Namespace:     s.Namespace,
		Trust:         normalizeSourceTrust(s.Trust),
		HasAuthToken:  s.AuthTokenEnc != "",
		LastCommitSHA: s.LastCommitSHA,
		LastSyncedAt:  s.LastSyncedAt,
		LastError:     s.LastError,
		CreatedAt:     s.CreatedAt,
		UpdatedAt:     s.UpdatedAt,
	}
}

func (s *Service) ListSources(ctx context.Context) ([]SourceView, error) {
	items, err := s.repo.ListSources(ctx)
	if err != nil {
		return nil, err
	}
	installedMap, err := s.indexInstalledExtensions(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]SourceView, 0, len(items))
	for _, item := range items {
		views = append(views, buildSourceViewWithStats(item, installedMap))
	}
	return views, nil
}

func (s *Service) CreateSource(ctx context.Context, input CreateSourceInput) (*SourceView, error) {
	allowed, err := s.allowsCommunity(ctx)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, domainext.ErrModeRestricted
	}
	name := strings.TrimSpace(input.Name)
	gitURL := strings.TrimSpace(input.GitURL)
	ref := strings.TrimSpace(input.Ref)
	if name == "" {
		return nil, fmt.Errorf("%w: source name is required", domainext.ErrInvalidManifest)
	}
	if err := ssrf.ValidateHTTPSURL(ctx, gitURL); err != nil {
		return nil, fmt.Errorf("%w: %v", domainext.ErrInvalidURL, err)
	}
	if ref == "" {
		ref = "main"
	}

	encToken, err := s.encryptToken(strings.TrimSpace(input.AuthToken))
	if err != nil {
		return nil, err
	}

	src := &domainext.Source{
		Name:         name,
		GitURL:       gitURL,
		Ref:          ref,
		Trust:        domainext.TrustCommunity,
		AuthTokenEnc: encToken,
	}
	if err := s.repo.CreateSource(ctx, src); err != nil {
		return nil, err
	}
	view := toSourceView(src)
	return &view, nil
}

func (s *Service) UpdateSource(ctx context.Context, id int64, input UpdateSourceInput) (*SourceView, error) {
	src, err := s.repo.GetSourceByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !src.IsOfficial() {
		allowed, err := s.allowsCommunity(ctx)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, domainext.ErrModeRestricted
		}
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, fmt.Errorf("%w: source name is required", domainext.ErrInvalidManifest)
		}
		src.Name = name
	}
	if input.GitURL != nil {
		gitURL := strings.TrimSpace(*input.GitURL)
		if src.IsOfficial() && gitURL != src.GitURL {
			return nil, domainext.ErrOfficialSourceProtected
		}
		if err := ssrf.ValidateHTTPSURL(ctx, gitURL); err != nil {
			return nil, fmt.Errorf("%w: %v", domainext.ErrInvalidURL, err)
		}
		src.GitURL = gitURL
	}
	if input.Ref != nil {
		ref := strings.TrimSpace(*input.Ref)
		if ref == "" {
			ref = "main"
		}
		src.Ref = ref
	}
	if input.ClearAuthToken {
		src.AuthTokenEnc = ""
	} else if input.AuthToken != nil && strings.TrimSpace(*input.AuthToken) != "" {
		enc, err := s.encryptToken(strings.TrimSpace(*input.AuthToken))
		if err != nil {
			return nil, err
		}
		src.AuthTokenEnc = enc
	}

	if err := s.repo.UpdateSource(ctx, src); err != nil {
		return nil, err
	}
	view := toSourceView(src)
	return &view, nil
}

func (s *Service) DeleteSource(ctx context.Context, id int64) error {
	src, err := s.repo.GetSourceByID(ctx, id)
	if err != nil {
		return err
	}
	if src.IsOfficial() {
		return domainext.ErrOfficialSourceProtected
	}
	allowed, err := s.allowsCommunity(ctx)
	if err != nil {
		return err
	}
	if !allowed {
		return domainext.ErrModeRestricted
	}
	return s.repo.DeleteSource(ctx, id)
}

func (s *Service) SyncSource(ctx context.Context, id int64) (*SyncSourceResult, error) {
	src, err := s.repo.GetSourceByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !src.IsOfficial() {
		allowed, err := s.allowsCommunity(ctx)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, domainext.ErrModeRestricted
		}
	}

	fetched, err := s.fetchSource(ctx, src)
	if err != nil {
		src.LastError = err.Error()
		_ = s.repo.UpdateSource(ctx, src)
		return nil, err
	}

	installedMap, err := s.indexInstalledExtensions(ctx)
	if err != nil {
		return nil, err
	}

	cachedEntries := make([]CachedCatalogEntry, 0, len(fetched.RepoManifest.Extensions))
	items := make([]SyncExtensionItem, 0, len(fetched.RepoManifest.Extensions))
	updatableCount := 0

	for _, entry := range fetched.RepoManifest.Extensions {
		extID := fetched.RepoManifest.Namespace + "/" + entry.Name
		cached := CachedCatalogEntry{
			ExtID: extID,
			Name:  entry.Name,
			Path:  entry.Path,
		}

		rawExt := fetched.Extensions[entry.Name]
		if rawExt == nil {
			cached.ValidationErrors = []string{"extension missing from fetched tree"}
			cachedEntries = append(cachedEntries, cached)
			items = append(items, enrichSyncItem(src.ID, cached, installedMap))
			continue
		}
		if rawExt.ReadError != nil {
			cached.ValidationErrors = []string{rawExt.ReadError.Error()}
			cachedEntries = append(cachedEntries, cached)
			items = append(items, enrichSyncItem(src.ID, cached, installedMap))
			continue
		}

		validated, valErr := ValidateExtensionPackage(
			fetched.RepoManifestRaw,
			entry.Name,
			rawExt.ManifestRaw,
			rawExt.LockfileRaw,
			rawExt.ActualStats,
		)
		if valErr != nil {
			cached.ValidationErrors = flattenValidationErrors(valErr)
			cachedEntries = append(cachedEntries, cached)
			items = append(items, enrichSyncItem(src.ID, cached, installedMap))
			continue
		}

		cached.Valid = true
		cached.Manifest = validated.Manifest
		cached.ManifestRaw = json.RawMessage(rawExt.ManifestRaw)
		cached.Lockfile = validated.Lockfile
		cached.FilesDigest = validated.FilesDigest
		cachedEntries = append(cachedEntries, cached)

		enriched := enrichSyncItem(src.ID, cached, installedMap)
		if enriched.Valid && enriched.HasUpdate && !enriched.ConflictWithOtherSource {
			updatableCount++
		}
		items = append(items, enriched)
	}

	snapshot := CachedSourceCatalog{
		CommitSHA:  fetched.CommitSHA,
		Namespace:  fetched.RepoManifest.Namespace,
		Extensions: cachedEntries,
	}
	snapshotRaw, err := json.Marshal(snapshot)
	if err != nil {
		return nil, fmt.Errorf("marshal cached catalog: %w", err)
	}

	now := time.Now().UTC()
	src.Namespace = fetched.RepoManifest.Namespace
	src.LastCommitSHA = fetched.CommitSHA
	src.LastSyncedAt = &now
	src.LastError = ""
	src.CachedCatalog = json.RawMessage(snapshotRaw)
	if err := s.repo.UpdateSource(ctx, src); err != nil {
		return nil, err
	}

	srcView := toSourceView(src)
	srcView.CachedCount = len(cachedEntries)
	srcView.UpdatableCount = updatableCount

	return &SyncSourceResult{
		Source:     srcView,
		CommitSHA:  fetched.CommitSHA,
		Namespace:  fetched.RepoManifest.Namespace,
		Extensions: items,
	}, nil
}

func (s *Service) ListCatalog(ctx context.Context) (*CatalogResult, error) {
	allowedCommunity, err := s.allowsCommunity(ctx)
	if err != nil {
		return nil, err
	}
	sources, err := s.repo.ListSources(ctx)
	if err != nil {
		return nil, err
	}
	installedMap, err := s.indexInstalledExtensions(ctx)
	if err != nil {
		return nil, err
	}

	result := &CatalogResult{
		Sources: make([]SourceView, 0, len(sources)),
		Items:   make([]CatalogItem, 0),
	}

	for _, src := range sources {
		if !allowedCommunity && !src.IsOfficial() {
			continue
		}
		snapshot, ok := decodeCachedCatalog(src.CachedCatalog)
		srcView := toSourceView(src)
		if ok {
			commitSHA := snapshot.CommitSHA
			if commitSHA == "" {
				commitSHA = src.LastCommitSHA
			}
			namespace := snapshot.Namespace
			if namespace == "" {
				namespace = src.Namespace
			}
			srcView.CachedCount = len(snapshot.Extensions)

			for _, entry := range snapshot.Extensions {
				enriched := enrichSyncItem(src.ID, entry, installedMap)
				if enriched.Valid && enriched.HasUpdate && !enriched.ConflictWithOtherSource {
					srcView.UpdatableCount++
					result.UpdatableCount++
				}
				result.Items = append(result.Items, CatalogItem{
					SourceID:          src.ID,
					SourceName:        src.Name,
					SourceTrust:       normalizeSourceTrust(src.Trust),
					CommitSHA:         commitSHA,
					Namespace:         namespace,
					Lockfile:          entry.Lockfile,
					SyncExtensionItem: enriched,
				})
			}
		}
		result.Sources = append(result.Sources, srcView)
	}

	return result, nil
}

func (s *Service) CheckUpdates(ctx context.Context, force bool) (*CatalogResult, error) {
	s.checkMu.Lock()
	defer s.checkMu.Unlock()

	allowedCommunity, err := s.allowsCommunity(ctx)
	if err != nil {
		return nil, err
	}
	sources, err := s.repo.ListSources(ctx)
	if err != nil {
		return nil, err
	}

	checkedCount := 0
	for _, src := range sources {
		if !allowedCommunity && !src.IsOfficial() {
			continue
		}
		if !needsUpdateCheck(src, force, defaultUpdateCheckTTL) {
			continue
		}
		checkedCount++
		_, _ = s.SyncSource(ctx, src.ID)
	}

	res, err := s.ListCatalog(ctx)
	if err != nil {
		return nil, err
	}
	res.CheckedSources = checkedCount
	return res, nil
}

func (s *Service) ListExtensions(ctx context.Context) ([]*domainext.Extension, error) {
	return s.repo.ListExtensions(ctx)
}

func (s *Service) SourceTrustMap(ctx context.Context) (map[int64]string, error) {
	sources, err := s.repo.ListSources(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]string, len(sources))
	for _, src := range sources {
		out[src.ID] = normalizeSourceTrust(src.Trust)
	}
	return out, nil
}

func (s *Service) Install(ctx context.Context, input InstallInput) (*domainext.Extension, error) {
	src, err := s.repo.GetSourceByID(ctx, input.SourceID)
	if err != nil {
		return nil, err
	}
	if !src.IsOfficial() {
		allowed, err := s.allowsCommunity(ctx)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, domainext.ErrModeRestricted
		}
	}
	name := strings.TrimSpace(input.Name)
	expectedSHA := strings.TrimSpace(input.ExpectedCommitSHA)
	if name == "" || expectedSHA == "" {
		return nil, fmt.Errorf("%w: extension name and commitSha are required", domainext.ErrInvalidManifest)
	}

	fetched, rawExt, validated, err := s.fetchAndValidatePackage(ctx, src, name, expectedSHA)
	if err != nil {
		return nil, err
	}

	extID := fetched.RepoManifest.Namespace + "/" + name
	existing, err := s.repo.GetExtensionByExtID(ctx, extID)
	if err != nil && !errors.Is(err, domainext.ErrExtensionNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, domainext.ErrExtensionConflict
	}

	if err := s.store.WriteDist(fetched.RepoManifest.Namespace, name, validated.FilesDigest, rawExt.DistFiles); err != nil {
		return nil, err
	}

	ext := &domainext.Extension{
		SourceID:    src.ID,
		ExtID:       extID,
		Namespace:   fetched.RepoManifest.Namespace,
		Name:        name,
		Kind:        validated.Manifest.Kind,
		Version:     validated.Manifest.Version,
		Isolation:   validated.Manifest.EffectiveIsolation(),
		CommitSHA:   fetched.CommitSHA,
		FilesDigest: validated.FilesDigest,
		Manifest:    json.RawMessage(rawExt.ManifestRaw),
		Lockfile:    json.RawMessage(rawExt.LockfileRaw),
		Enabled:     true,
	}
	if err := s.repo.CreateExtension(ctx, ext); err != nil {
		_ = s.store.RemoveAll(ext.Namespace, ext.Name)
		return nil, err
	}

	s.publishUpdated(ctx, ext, "installed")
	return ext, nil
}

func (s *Service) Upgrade(ctx context.Context, id int64, expectedCommitSHA string) (*domainext.Extension, error) {
	ext, err := s.repo.GetExtensionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	expectedSHA := strings.TrimSpace(expectedCommitSHA)
	if expectedSHA == "" {
		return nil, fmt.Errorf("%w: commitSha is required", domainext.ErrInvalidManifest)
	}

	src, err := s.repo.GetSourceByID(ctx, ext.SourceID)
	if err != nil {
		return nil, err
	}
	if !src.IsOfficial() {
		allowed, err := s.allowsCommunity(ctx)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, domainext.ErrModeRestricted
		}
	}

	fetched, rawExt, validated, err := s.fetchAndValidatePackage(ctx, src, ext.Name, expectedSHA)
	if err != nil {
		return nil, err
	}
	if fetched.RepoManifest.Namespace != ext.Namespace {
		return nil, fmt.Errorf("%w: namespace changed from %q to %q", domainext.ErrInvalidManifest, ext.Namespace, fetched.RepoManifest.Namespace)
	}

	if err := s.store.WriteDist(ext.Namespace, ext.Name, validated.FilesDigest, rawExt.DistFiles); err != nil {
		return nil, err
	}

	ext.PreviousVersion = ext.Version
	ext.PreviousCommitSHA = ext.CommitSHA
	ext.PreviousFilesDigest = ext.FilesDigest
	ext.PreviousManifest = ext.Manifest
	ext.PreviousLockfile = ext.Lockfile

	ext.Kind = validated.Manifest.Kind
	ext.Version = validated.Manifest.Version
	ext.Isolation = validated.Manifest.EffectiveIsolation()
	ext.CommitSHA = fetched.CommitSHA
	ext.FilesDigest = validated.FilesDigest
	ext.Manifest = json.RawMessage(rawExt.ManifestRaw)
	ext.Lockfile = json.RawMessage(rawExt.LockfileRaw)

	if err := s.repo.UpdateExtension(ctx, ext); err != nil {
		return nil, err
	}
	if err := s.store.PruneExcept(ext.Namespace, ext.Name, ext.FilesDigest, ext.PreviousFilesDigest); err != nil {
		return nil, err
	}

	s.publishUpdated(ctx, ext, "upgraded")
	return ext, nil
}

func (s *Service) Rollback(ctx context.Context, id int64) (*domainext.Extension, error) {
	ext, err := s.repo.GetExtensionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	src, err := s.repo.GetSourceByID(ctx, ext.SourceID)
	if err != nil {
		return nil, err
	}
	if !src.IsOfficial() {
		allowed, err := s.allowsCommunity(ctx)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, domainext.ErrModeRestricted
		}
	}
	if ext.PreviousFilesDigest == "" || len(ext.PreviousManifest) == 0 || len(ext.PreviousLockfile) == 0 {
		return nil, domainext.ErrNoPreviousVersion
	}
	if !s.store.HasDigest(ext.Namespace, ext.Name, ext.PreviousFilesDigest) {
		return nil, fmt.Errorf("%w: previous bundle files are missing on disk", domainext.ErrIntegrityViolation)
	}

	prevManifest, err := ValidateExtensionManifest(ext.PreviousManifest, ext.Name)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domainext.ErrInvalidManifest, err)
	}

	curVersion := ext.Version
	curCommit := ext.CommitSHA
	curDigest := ext.FilesDigest
	curManifest := ext.Manifest
	curLockfile := ext.Lockfile

	ext.Version = ext.PreviousVersion
	ext.CommitSHA = ext.PreviousCommitSHA
	ext.FilesDigest = ext.PreviousFilesDigest
	ext.Manifest = ext.PreviousManifest
	ext.Lockfile = ext.PreviousLockfile
	ext.Kind = prevManifest.Kind
	ext.Isolation = prevManifest.EffectiveIsolation()

	ext.PreviousVersion = curVersion
	ext.PreviousCommitSHA = curCommit
	ext.PreviousFilesDigest = curDigest
	ext.PreviousManifest = curManifest
	ext.PreviousLockfile = curLockfile

	if err := s.repo.UpdateExtension(ctx, ext); err != nil {
		return nil, err
	}

	s.publishUpdated(ctx, ext, "rolled_back")
	return ext, nil
}

func (s *Service) SetEnabled(ctx context.Context, id int64, enabled bool) (*domainext.Extension, error) {
	ext, err := s.repo.GetExtensionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if enabled {
		src, err := s.repo.GetSourceByID(ctx, ext.SourceID)
		if err != nil {
			return nil, err
		}
		if !src.IsOfficial() {
			allowed, err := s.allowsCommunity(ctx)
			if err != nil {
				return nil, err
			}
			if !allowed {
				return nil, domainext.ErrModeRestricted
			}
		}
	}
	if ext.Enabled == enabled {
		return ext, nil
	}
	ext.Enabled = enabled
	if err := s.repo.UpdateExtension(ctx, ext); err != nil {
		return nil, err
	}
	s.publishUpdated(ctx, ext, "toggled")
	return ext, nil
}

func (s *Service) Uninstall(ctx context.Context, id int64) error {
	ext, err := s.repo.GetExtensionByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteExtension(ctx, id); err != nil {
		return err
	}
	if err := s.store.RemoveAll(ext.Namespace, ext.Name); err != nil {
		return err
	}
	s.publishUpdated(ctx, ext, "uninstalled")
	return nil
}

func (s *Service) fetchSource(ctx context.Context, src *domainext.Source) (*FetchedRepo, error) {
	token, err := s.decryptToken(src.AuthTokenEnc)
	if err != nil {
		return nil, err
	}
	return s.fetcher.Fetch(ctx, src.GitURL, src.Ref, token)
}

func (s *Service) fetchAndValidatePackage(
	ctx context.Context,
	src *domainext.Source,
	name string,
	expectedCommitSHA string,
) (*FetchedRepo, *FetchedExtension, *ValidatedPackage, error) {
	fetched, err := s.fetchSource(ctx, src)
	if err != nil {
		return nil, nil, nil, err
	}
	if fetched.CommitSHA != expectedCommitSHA {
		return nil, nil, nil, fmt.Errorf("%w: expected %s, remote is %s", domainext.ErrCommitMismatch, expectedCommitSHA, fetched.CommitSHA)
	}

	rawExt, ok := fetched.Extensions[name]
	if !ok {
		return nil, nil, nil, fmt.Errorf("%w: extension %q not found in repository", domainext.ErrExtensionNotFound, name)
	}
	if rawExt.ReadError != nil {
		return nil, nil, nil, rawExt.ReadError
	}

	validated, err := ValidateExtensionPackage(
		fetched.RepoManifestRaw,
		name,
		rawExt.ManifestRaw,
		rawExt.LockfileRaw,
		rawExt.ActualStats,
	)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("%w: %v", domainext.ErrIntegrityViolation, err)
	}
	return fetched, rawExt, validated, nil
}

func (s *Service) encryptToken(token string) (string, error) {
	if token == "" {
		return "", nil
	}
	if s.box == nil {
		return "", errors.New("secretbox is not configured")
	}
	return s.box.Encrypt(token)
}

func (s *Service) decryptToken(enc string) (string, error) {
	if enc == "" {
		return "", nil
	}
	if s.box == nil {
		return "", errors.New("secretbox is not configured")
	}
	return s.box.Decrypt(enc)
}

func (s *Service) publishUpdated(ctx context.Context, ext *domainext.Extension, action string) {
	if s.bus == nil {
		return
	}
	_ = s.bus.Publish(ctx, appEvent.Generic{
		EventName: EventExtensionUpdated,
		At:        time.Now(),
		Payload: map[string]any{
			"ExtID":   ext.ExtID,
			"Kind":    ext.Kind,
			"Version": ext.Version,
			"Action":  action,
		},
	})
}

func flattenValidationErrors(err error) []string {
	var ve *ValidationError
	if errors.As(err, &ve) {
		out := make([]string, 0, len(ve.Issues))
		for _, iss := range ve.Issues {
			out = append(out, fmt.Sprintf("%s (%s): %s", iss.Path, iss.Code, iss.Message))
		}
		return out
	}
	return []string{err.Error()}
}

func diffLockfiles(oldLock, newLock *Lockfile) (added, changed, removed []string) {
	for path, newEntry := range newLock.Files {
		oldEntry, ok := oldLock.Files[path]
		if !ok {
			added = append(added, path)
			continue
		}
		if oldEntry.SHA256 != newEntry.SHA256 || oldEntry.Size != newEntry.Size {
			changed = append(changed, path)
		}
	}
	for path := range oldLock.Files {
		if _, ok := newLock.Files[path]; !ok {
			removed = append(removed, path)
		}
	}
	sort.Strings(added)
	sort.Strings(changed)
	sort.Strings(removed)
	return added, changed, removed
}

func (s *Service) indexInstalledExtensions(ctx context.Context) (map[string]*domainext.Extension, error) {
	list, err := s.repo.ListExtensions(ctx)
	if err != nil {
		return nil, err
	}
	indexed := make(map[string]*domainext.Extension, len(list))
	for _, ext := range list {
		indexed[ext.ExtID] = ext
	}
	return indexed, nil
}

func buildSourceViewWithStats(src *domainext.Source, installed map[string]*domainext.Extension) SourceView {
	view := toSourceView(src)
	snapshot, ok := decodeCachedCatalog(src.CachedCatalog)
	if !ok {
		return view
	}
	view.CachedCount = len(snapshot.Extensions)
	for _, entry := range snapshot.Extensions {
		enriched := enrichSyncItem(src.ID, entry, installed)
		if enriched.Valid && enriched.HasUpdate && !enriched.ConflictWithOtherSource {
			view.UpdatableCount++
		}
	}
	return view
}

func decodeCachedCatalog(raw json.RawMessage) (*CachedSourceCatalog, bool) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil, false
	}
	var snapshot CachedSourceCatalog
	if err := json.Unmarshal([]byte(trimmed), &snapshot); err != nil {
		return nil, false
	}
	return &snapshot, true
}

func enrichSyncItem(
	sourceID int64,
	entry CachedCatalogEntry,
	installed map[string]*domainext.Extension,
) SyncExtensionItem {
	item := SyncExtensionItem{
		ExtID:            entry.ExtID,
		Name:             entry.Name,
		Path:             entry.Path,
		Valid:            entry.Valid,
		ValidationErrors: entry.ValidationErrors,
		Manifest:         entry.Manifest,
		FilesDigest:      entry.FilesDigest,
	}
	if !entry.Valid || entry.Manifest == nil {
		return item
	}

	existing := installed[entry.ExtID]
	if existing == nil {
		return item
	}

	item.Installed = true
	item.InstalledID = existing.ID
	item.InstalledVersion = existing.Version
	item.InstalledCommitSHA = existing.CommitSHA
	item.InstalledDigest = existing.FilesDigest
	item.ConflictWithOtherSource = existing.SourceID != sourceID

	manifestRaw := entry.ManifestRaw
	if len(manifestRaw) == 0 {
		manifestRaw, _ = json.Marshal(entry.Manifest)
	}
	item.HasUpdate = hasPackageUpdate(existing, entry.Manifest.Version, entry.FilesDigest, manifestRaw)

	if entry.Lockfile != nil {
		var oldLock Lockfile
		if jsonErr := json.Unmarshal(existing.Lockfile, &oldLock); jsonErr == nil {
			item.AddedFiles, item.ChangedFiles, item.RemovedFiles = diffLockfiles(&oldLock, entry.Lockfile)
		}
	}
	return item
}

func hasPackageUpdate(
	existing *domainext.Extension,
	remoteVersion string,
	remoteFilesDigest string,
	remoteManifestRaw json.RawMessage,
) bool {
	if existing == nil {
		return false
	}
	if existing.FilesDigest != remoteFilesDigest || existing.Version != remoteVersion {
		return true
	}
	return canonicalJSONDigest(existing.Manifest) != canonicalJSONDigest(remoteManifestRaw)
}

func canonicalJSONDigest(raw json.RawMessage) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return ""
	}
	var normalized []byte
	var v any
	if err := json.Unmarshal([]byte(trimmed), &v); err == nil {
		if encoded, err := json.Marshal(v); err == nil {
			normalized = encoded
		}
	}
	if len(normalized) == 0 {
		normalized = []byte(trimmed)
	}
	sum := sha256.Sum256(normalized)
	return hex.EncodeToString(sum[:])
}

func needsUpdateCheck(src *domainext.Source, force bool, ttl time.Duration) bool {
	if force || src.LastSyncedAt == nil || len(strings.TrimSpace(string(src.CachedCatalog))) == 0 {
		return true
	}
	return time.Since(*src.LastSyncedAt) >= ttl
}

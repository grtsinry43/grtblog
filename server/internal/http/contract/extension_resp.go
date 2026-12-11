package contract

import "time"

type ExtensionSourceResp struct {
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

type ExtensionSyncItemResp struct {
	ExtID                   string   `json:"extId"`
	Name                    string   `json:"name"`
	Path                    string   `json:"path"`
	Valid                   bool     `json:"valid"`
	ValidationErrors        []string `json:"validationErrors,omitempty"`
	Manifest                any      `json:"manifest,omitempty" swaggertype:"object"`
	FilesDigest             string   `json:"filesDigest,omitempty"`
	Installed               bool     `json:"installed"`
	InstalledID             int64    `json:"installedId,omitempty"`
	InstalledVersion        string   `json:"installedVersion,omitempty"`
	InstalledCommitSHA      string   `json:"installedCommitSha,omitempty"`
	InstalledDigest         string   `json:"installedDigest,omitempty"`
	ConflictWithOtherSource bool     `json:"conflictWithOtherSource,omitempty"`
	HasUpdate               bool     `json:"hasUpdate"`
	AddedFiles              []string `json:"addedFiles,omitempty"`
	ChangedFiles            []string `json:"changedFiles,omitempty"`
	RemovedFiles            []string `json:"removedFiles,omitempty"`
}

type ExtensionSyncResp struct {
	Source     ExtensionSourceResp     `json:"source"`
	CommitSHA  string                  `json:"commitSha"`
	Namespace  string                  `json:"namespace"`
	Extensions []ExtensionSyncItemResp `json:"extensions"`
}

type ExtensionCatalogItemResp struct {
	SourceID                int64    `json:"sourceId"`
	SourceName              string   `json:"sourceName"`
	SourceTrust             string   `json:"sourceTrust"`
	CommitSHA               string   `json:"commitSha"`
	Namespace               string   `json:"namespace"`
	ExtID                   string   `json:"extId"`
	Name                    string   `json:"name"`
	Path                    string   `json:"path"`
	Valid                   bool     `json:"valid"`
	ValidationErrors        []string `json:"validationErrors,omitempty"`
	Manifest                any      `json:"manifest,omitempty" swaggertype:"object"`
	Lockfile                any      `json:"lockfile,omitempty" swaggertype:"object"`
	FilesDigest             string   `json:"filesDigest,omitempty"`
	Installed               bool     `json:"installed"`
	InstalledID             int64    `json:"installedId,omitempty"`
	InstalledVersion        string   `json:"installedVersion,omitempty"`
	InstalledCommitSHA      string   `json:"installedCommitSha,omitempty"`
	InstalledDigest         string   `json:"installedDigest,omitempty"`
	ConflictWithOtherSource bool     `json:"conflictWithOtherSource,omitempty"`
	HasUpdate               bool     `json:"hasUpdate"`
	AddedFiles              []string `json:"addedFiles,omitempty"`
	ChangedFiles            []string `json:"changedFiles,omitempty"`
	RemovedFiles            []string `json:"removedFiles,omitempty"`
}

type ExtensionCatalogResp struct {
	Sources        []ExtensionSourceResp      `json:"sources"`
	Items          []ExtensionCatalogItemResp `json:"items"`
	UpdatableCount int                        `json:"updatableCount"`
	CheckedSources int                        `json:"checkedSources"`
}

type ExtensionResp struct {
	ID                  int64     `json:"id"`
	SourceID            int64     `json:"sourceId"`
	SourceTrust         string    `json:"sourceTrust"`
	ExtID               string    `json:"extId"`
	Namespace           string    `json:"namespace"`
	Name                string    `json:"name"`
	Kind                string    `json:"kind"`
	Version             string    `json:"version"`
	Isolation           string    `json:"isolation"`
	CommitSHA           string    `json:"commitSha"`
	FilesDigest         string    `json:"filesDigest"`
	Manifest            JSONRaw   `json:"manifest" swaggertype:"object"`
	Lockfile            JSONRaw   `json:"lockfile" swaggertype:"object"`
	Enabled             bool      `json:"enabled"`
	PreviousVersion     string    `json:"previousVersion"`
	PreviousCommitSHA   string    `json:"previousCommitSha"`
	PreviousFilesDigest string    `json:"previousFilesDigest"`
	HasPreviousVersion  bool      `json:"hasPreviousVersion"`
	AssetBase           string    `json:"assetBase"`
	InstalledAt         time.Time `json:"installedAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

type ExtensionRefResp struct {
	ID            string `json:"id"`
	Version       string `json:"version"`
	Kind          string `json:"kind"`
	Isolation     string `json:"isolation"`
	Entry         string `json:"entry"`
	Style         string `json:"style,omitempty"`
	AssetBase     string `json:"assetBase"`
	Digest        string `json:"digest"`
	ReserveHeight string `json:"reserveHeight,omitempty"`
	FallbackText  string `json:"fallbackText,omitempty"`
}

type ExtensionSettingsResp struct {
	Mode                 string `json:"mode"`
	DisclaimerAccepted   bool   `json:"disclaimerAccepted"`
	DisclaimerAcceptedAt string `json:"disclaimerAcceptedAt"`
}

type UpdateExtensionModeResp struct {
	Mode                 string `json:"mode"`
	DisclaimerAccepted   bool   `json:"disclaimerAccepted"`
	DisclaimerAcceptedAt string `json:"disclaimerAcceptedAt"`
	DisabledCount        int    `json:"disabledCount"`
}

type SiteEffectScheduleResp struct {
	Type  string `json:"type"`
	Start string `json:"start,omitempty"`
	End   string `json:"end,omitempty"`
}

type SiteEffectRuleResp struct {
	Use      string                  `json:"use"`
	Enabled  bool                    `json:"enabled"`
	Params   map[string]string       `json:"params,omitempty"`
	Schedule *SiteEffectScheduleResp `json:"schedule,omitempty"`
	Routes   []string                `json:"routes,omitempty"`
}

type SiteEffectsConfigResp struct {
	Enabled bool                 `json:"enabled"`
	Rules   []SiteEffectRuleResp `json:"rules"`
}

type PublicSiteEffectsResp struct {
	Enabled    bool                 `json:"enabled"`
	Rules      []SiteEffectRuleResp `json:"rules"`
	Extensions []ExtensionRefResp   `json:"extensions"`
}

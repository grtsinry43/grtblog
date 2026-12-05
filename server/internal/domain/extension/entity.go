package extension

import (
	"encoding/json"
	"time"
)

// Source represents a registered Git extension repository.
type Source struct {
	ID            int64
	Name          string
	GitURL        string
	Ref           string
	Namespace     string
	AuthTokenEnc  string
	LastCommitSHA string
	LastSyncedAt  *time.Time
	LastError     string
	CachedCatalog json.RawMessage
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Extension represents an installed extension package pinned to a specific commit & digest.
type Extension struct {
	ID                  int64
	SourceID            int64
	ExtID               string
	Namespace           string
	Name                string
	Kind                string
	Version             string
	Isolation           string
	CommitSHA           string
	FilesDigest         string
	Manifest            json.RawMessage
	Lockfile            json.RawMessage
	Enabled             bool
	PreviousVersion     string
	PreviousCommitSHA   string
	PreviousFilesDigest string
	PreviousManifest    json.RawMessage
	PreviousLockfile    json.RawMessage
	InstalledAt         time.Time
	UpdatedAt           time.Time
}

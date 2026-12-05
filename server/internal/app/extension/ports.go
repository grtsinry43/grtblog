package extension

import "context"

// FetchedExtension holds raw files and measured stats extracted from a Git commit tree for one package.
type FetchedExtension struct {
	Name        string
	Path        string
	ManifestRaw []byte
	LockfileRaw []byte
	DistFiles   map[string][]byte
	ActualStats map[string]ActualFileStat
	ReadError   error
}

// FetchedRepo represents the validated repository manifest and extracted packages at a specific commit SHA.
type FetchedRepo struct {
	CommitSHA       string
	RepoManifestRaw []byte
	RepoManifest    *RepoManifest
	Extensions      map[string]*FetchedExtension
}

// GitFetcher retrieves a repository snapshot at a ref without touching the local working tree.
type GitFetcher interface {
	Fetch(ctx context.Context, gitURL, ref, authToken string) (*FetchedRepo, error)
}

// AssetStore persists immutable content-addressed extension bundles on disk.
type AssetStore interface {
	HasDigest(namespace, name, digest string) bool
	WriteDist(namespace, name, digest string, files map[string][]byte) error
	PruneExcept(namespace, name string, keepDigests ...string) error
	RemoveAll(namespace, name string) error
}

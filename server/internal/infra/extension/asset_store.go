package extension

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	appext "github.com/grtsinry43/grtblog-v2/server/internal/app/extension"
)

var (
	ErrAssetNotFound = errors.New("extension asset not found")
	ErrInvalidAsset  = errors.New("invalid extension asset path or digest")
)

// AssetStore manages immutable, content-addressed extension bundles under rootDir.
// Layout: <rootDir>/<namespace>/<name>/<files_digest>/dist/...
type AssetStore struct {
	rootDir string
}

func NewAssetStore(rootDir string) *AssetStore {
	if strings.TrimSpace(rootDir) == "" {
		rootDir = filepath.Join("storage", "extensions")
	}
	return &AssetStore{rootDir: filepath.Clean(rootDir)}
}

func validateStoreCoords(namespace, name, digest string) error {
	if !appext.NamespaceRegex.MatchString(namespace) || !appext.ExtensionNameRegex.MatchString(name) {
		return ErrInvalidAsset
	}
	if !appext.SHA256Regex.MatchString(digest) {
		return ErrInvalidAsset
	}
	return nil
}

// HasDigest reports whether the immutable digest directory already exists on disk.
func (s *AssetStore) HasDigest(namespace, name, digest string) bool {
	if err := validateStoreCoords(namespace, name, digest); err != nil {
		return false
	}
	target := filepath.Join(s.rootDir, namespace, name, digest, "dist")
	info, err := os.Stat(target)
	return err == nil && info.IsDir()
}

// WriteDist atomically materializes validated dist/ files under <root>/<namespace>/<name>/<digest>/.
// Keys in files must be safe POSIX relative paths starting with "dist/" and using allowed extensions.
func (s *AssetStore) WriteDist(namespace, name, digest string, files map[string][]byte) error {
	if err := validateStoreCoords(namespace, name, digest); err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("%w: empty file map", ErrInvalidAsset)
	}

	pkgRoot := filepath.Join(s.rootDir, namespace, name)
	targetDir := filepath.Join(pkgRoot, digest)
	if s.HasDigest(namespace, name, digest) {
		return nil
	}

	if err := os.MkdirAll(pkgRoot, 0o755); err != nil {
		return err
	}
	tmpDir, err := os.MkdirTemp(pkgRoot, ".tmp-"+digest[:12]+"-")
	if err != nil {
		return err
	}
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.RemoveAll(tmpDir)
		}
	}()

	for relPosix, data := range files {
		if !appext.IsSafeRelativePosixPath(relPosix, "dist/") || !appext.IsAllowedAssetFile(relPosix) {
			return fmt.Errorf("%w: %s", ErrInvalidAsset, relPosix)
		}
		destPath := filepath.Join(tmpDir, filepath.FromSlash(relPosix))
		if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(destPath, data, 0o644); err != nil {
			return err
		}
	}

	if err := os.Rename(tmpDir, targetDir); err != nil {
		// Handle benign race if another goroutine materialized the exact same immutable digest.
		if s.HasDigest(namespace, name, digest) {
			return nil
		}
		return err
	}
	cleanupTmp = false
	return nil
}

// ResolveFile safely resolves a relative asset path (without "dist/" prefix) inside a specific digest.
func (s *AssetStore) ResolveFile(namespace, name, digest, relFile string) (string, error) {
	if err := validateStoreCoords(namespace, name, digest); err != nil {
		return "", err
	}
	if !appext.IsSafeRelativePosixPath(relFile, "") {
		return "", ErrInvalidAsset
	}
	fullRel := "dist/" + relFile
	if !appext.IsAllowedAssetFile(fullRel) {
		return "", ErrInvalidAsset
	}

	distRoot := filepath.Join(s.rootDir, namespace, name, digest, "dist")
	candidate := filepath.Join(distRoot, filepath.FromSlash(relFile))

	rel, err := filepath.Rel(distRoot, candidate)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return "", ErrInvalidAsset
	}

	info, err := os.Lstat(candidate)
	if err != nil {
		if os.IsNotExist(err) {
			return "", ErrAssetNotFound
		}
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return "", ErrInvalidAsset
	}
	return candidate, nil
}

// PruneExcept deletes all digest directories for an extension except those in keepDigests.
func (s *AssetStore) PruneExcept(namespace, name string, keepDigests ...string) error {
	if !appext.NamespaceRegex.MatchString(namespace) || !appext.ExtensionNameRegex.MatchString(name) {
		return ErrInvalidAsset
	}
	pkgRoot := filepath.Join(s.rootDir, namespace, name)
	entries, err := os.ReadDir(pkgRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	keep := make(map[string]struct{}, len(keepDigests))
	for _, d := range keepDigests {
		if d != "" {
			keep[d] = struct{}{}
		}
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if strings.HasPrefix(entry.Name(), ".tmp-") {
			continue
		}
		if _, ok := keep[entry.Name()]; ok {
			continue
		}
		if err := os.RemoveAll(filepath.Join(pkgRoot, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

// RemoveAll deletes all materialized versions of an extension.
func (s *AssetStore) RemoveAll(namespace, name string) error {
	if !appext.NamespaceRegex.MatchString(namespace) || !appext.ExtensionNameRegex.MatchString(name) {
		return ErrInvalidAsset
	}
	return os.RemoveAll(filepath.Join(s.rootDir, namespace, name))
}

package extension

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-billy/v5/memfs"
	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/storage/memory"

	appext "github.com/grtsinry43/grtblog-v2/server/internal/app/extension"
	domainext "github.com/grtsinry43/grtblog-v2/server/internal/domain/extension"
)

func sha256Of(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func buildInMemoryCommit(t *testing.T, files map[string]string, symlinks map[string]string) *object.Commit {
	t.Helper()
	storer := memory.NewStorage()
	fs := memfs.New()
	repo, err := git.Init(storer, fs)
	if err != nil {
		t.Fatalf("git.Init failed: %v", err)
	}
	wt, err := repo.Worktree()
	if err != nil {
		t.Fatalf("Worktree failed: %v", err)
	}

	for p, content := range files {
		f, err := fs.Create(p)
		if err != nil {
			t.Fatalf("fs.Create(%s) failed: %v", p, err)
		}
		if _, err := f.Write([]byte(content)); err != nil {
			t.Fatalf("write(%s) failed: %v", p, err)
		}
		_ = f.Close()
		if _, err := wt.Add(p); err != nil {
			t.Fatalf("wt.Add(%s) failed: %v", p, err)
		}
	}

	sig := &object.Signature{Name: "test", Email: "test@example.com", When: time.Now()}
	commitHash, err := wt.Commit("initial", &git.CommitOptions{Author: sig, Committer: sig})
	if err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	if len(symlinks) == 0 {
		c, err := repo.CommitObject(commitHash)
		if err != nil {
			t.Fatalf("CommitObject failed: %v", err)
		}
		return c
	}

	// Inject symlink entries directly into the dist tree for adversarial testing.
	c, err := repo.CommitObject(commitHash)
	if err != nil {
		t.Fatalf("CommitObject failed: %v", err)
	}
	rootTree, err := c.Tree()
	if err != nil {
		t.Fatalf("Tree failed: %v", err)
	}

	// Construct a symlink blob and patch dist tree inside packages/demo
	blobObj := storer.NewEncodedObject()
	blobObj.SetType(plumbing.BlobObject)
	w, _ := blobObj.Writer()
	_, _ = w.Write([]byte("/etc/passwd"))
	_ = w.Close()
	blobHash, _ := storer.SetEncodedObject(blobObj)

	pkgTree, _ := rootTree.Tree("packages/demo")
	distTree, _ := pkgTree.Tree("dist")
	distTree.Entries = append(distTree.Entries, object.TreeEntry{
		Name: "evil.js",
		Mode: filemode.Symlink,
		Hash: blobHash,
	})
	distEnc := storer.NewEncodedObject()
	_ = distTree.Encode(distEnc)
	distHash, _ := storer.SetEncodedObject(distEnc)

	for i := range pkgTree.Entries {
		if pkgTree.Entries[i].Name == "dist" {
			pkgTree.Entries[i].Hash = distHash
		}
	}
	pkgEnc := storer.NewEncodedObject()
	_ = pkgTree.Encode(pkgEnc)
	pkgHash, _ := storer.SetEncodedObject(pkgEnc)

	packagesTree, _ := rootTree.Tree("packages")
	for i := range packagesTree.Entries {
		if packagesTree.Entries[i].Name == "demo" {
			packagesTree.Entries[i].Hash = pkgHash
		}
	}
	packagesEnc := storer.NewEncodedObject()
	_ = packagesTree.Encode(packagesEnc)
	packagesHash, _ := storer.SetEncodedObject(packagesEnc)

	for i := range rootTree.Entries {
		if rootTree.Entries[i].Name == "packages" {
			rootTree.Entries[i].Hash = packagesHash
		}
	}
	rootEnc := storer.NewEncodedObject()
	_ = rootTree.Encode(rootEnc)
	newRootHash, _ := storer.SetEncodedObject(rootEnc)

	newCommit := &object.Commit{
		Author:    *sig,
		Committer: *sig,
		Message:   "with-symlink",
		TreeHash:  newRootHash,
	}
	cEnc := storer.NewEncodedObject()
	_ = newCommit.Encode(cEnc)
	newCommitHash, _ := storer.SetEncodedObject(cEnc)
	patched, err := repo.CommitObject(newCommitHash)
	if err != nil {
		t.Fatalf("patched CommitObject failed: %v", err)
	}
	return patched
}

func TestGoGitFetcherRejectsUnsafeURLsBeforeClone(t *testing.T) {
	fetcher := NewGoGitFetcher(5*time.Second, 1024*1024)
	ctx := context.Background()
	for _, bad := range []string{
		"file:///tmp/repo",
		"http://example.com/repo.git",
		"https://127.0.0.1/repo.git",
		"https://localhost/repo.git",
	} {
		if _, err := fetcher.Fetch(ctx, bad, "main", ""); !errors.Is(err, domainext.ErrInvalidURL) {
			t.Errorf("Fetch(%q) expected ErrInvalidURL, got %v", bad, err)
		}
	}
}

func TestReadRepoFromCommitValidAndAdversarial(t *testing.T) {
	entryJS := "export default { apiVersion: 1, kind: 'block', mount() {} };"
	lockJSON := fmt.Sprintf(`{"schemaVersion":1,"algorithm":"sha256","files":{"dist/entry.js":{"sha256":%q,"size":%d}}}`, sha256Of([]byte(entryJS)), len(entryJS))
	baseFiles := map[string]string{
		"grtblog-extensions.json":          `{"schemaVersion":1,"namespace":"demo-ns","extensions":[{"name":"demo","path":"packages/demo"}]}`,
		"packages/demo/extension.json":     `{"schemaVersion":1,"name":"demo","version":"1.0.0","kind":"block","displayName":"Demo","engine":{"sdk":1},"entry":"dist/entry.js","block":{"label":"Demo","attrs":[],"insertTemplate":"::: ext use=\"demo-ns/demo\"\n:::"}}`,
		"packages/demo/manifest.lock.json": lockJSON,
		"packages/demo/dist/entry.js":      entryJS,
	}

	commit := buildInMemoryCommit(t, baseFiles, nil)
	fetched, err := ReadRepoFromCommit(commit, appext.MaxSingleFileBytes, appext.MaxExtensionBytes, appext.MaxFileCount)
	if err != nil {
		t.Fatalf("ReadRepoFromCommit failed: %v", err)
	}
	ext := fetched.Extensions["demo"]
	if ext == nil || ext.ReadError != nil {
		t.Fatalf("expected clean extension extraction, got %+v", ext)
	}
	if _, err := appext.ValidateExtensionPackage(fetched.RepoManifestRaw, "demo", ext.ManifestRaw, ext.LockfileRaw, ext.ActualStats); err != nil {
		t.Fatalf("ValidateExtensionPackage failed: %v", err)
	}

	// Symlink inside dist/ must be rejected
	symCommit := buildInMemoryCommit(t, baseFiles, map[string]string{"evil.js": "/etc/passwd"})
	symFetched, err := ReadRepoFromCommit(symCommit, appext.MaxSingleFileBytes, appext.MaxExtensionBytes, appext.MaxFileCount)
	if err != nil {
		t.Fatalf("ReadRepoFromCommit failed unexpectedly at repo root: %v", err)
	}
	if !errors.Is(symFetched.Extensions["demo"].ReadError, domainext.ErrSymlinkForbidden) {
		t.Fatalf("expected ErrSymlinkForbidden for symlink in dist/, got %v", symFetched.Extensions["demo"].ReadError)
	}

	// Oversized file limit enforced
	limitFetched, err := ReadRepoFromCommit(commit, 16, appext.MaxExtensionBytes, appext.MaxFileCount)
	if err == nil && !errors.Is(limitFetched.Extensions["demo"].ReadError, domainext.ErrLimitExceeded) {
		t.Fatalf("expected ErrLimitExceeded when maxSingleFile=16")
	}

	// Missing grtblog-extensions.json fails at repo level
	emptyCommit := buildInMemoryCommit(t, map[string]string{"README.md": strings.Repeat("x", 10)}, nil)
	if _, err := ReadRepoFromCommit(emptyCommit, appext.MaxSingleFileBytes, appext.MaxExtensionBytes, appext.MaxFileCount); !errors.Is(err, domainext.ErrInvalidManifest) {
		t.Fatalf("expected ErrInvalidManifest for missing repo manifest, got %v", err)
	}
}

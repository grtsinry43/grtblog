package extension

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/client"
	githttp "github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/storage/memory"

	appext "github.com/grtsinry43/grtblog-v2/server/internal/app/extension"
	domainext "github.com/grtsinry43/grtblog-v2/server/internal/domain/extension"
	"github.com/grtsinry43/grtblog-v2/server/internal/security/ssrf"
)

type byteBudgetKey struct{}

type byteBudget struct {
	limit int64
	read  atomic.Int64
}

type budgetRoundTripper struct {
	base http.RoundTripper
}

func (b *budgetRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	budget, _ := req.Context().Value(byteBudgetKey{}).(*byteBudget)
	if budget != nil && budget.limit > 0 && budget.read.Load() > budget.limit {
		return nil, ssrf.ErrResponseTooLarge
	}
	resp, err := b.base.RoundTrip(req)
	if err != nil || resp == nil || resp.Body == nil || budget == nil || budget.limit <= 0 {
		return resp, err
	}
	resp.Body = &budgetReadCloser{
		rc:     resp.Body,
		budget: budget,
	}
	return resp, nil
}

type budgetReadCloser struct {
	rc     io.ReadCloser
	budget *byteBudget
}

func (r *budgetReadCloser) Read(p []byte) (int, error) {
	remaining := r.budget.limit - r.budget.read.Load()
	if remaining <= 0 {
		var probe [1]byte
		n, err := r.rc.Read(probe[:])
		if n > 0 {
			r.budget.read.Add(int64(n))
			return 0, ssrf.ErrResponseTooLarge
		}
		if err != nil {
			return 0, err
		}
		return 0, ssrf.ErrResponseTooLarge
	}
	if int64(len(p)) > remaining {
		p = p[:remaining]
	}
	n, err := r.rc.Read(p)
	if n > 0 {
		if r.budget.read.Add(int64(n)) > r.budget.limit {
			return n, ssrf.ErrResponseTooLarge
		}
	}
	return n, err
}

func (r *budgetReadCloser) Close() error {
	return r.rc.Close()
}

var registerHTTPSOnce sync.Once

func ensureSafeHTTPSProtocol(timeout time.Duration) {
	registerHTTPSOnce.Do(func() {
		safeClient := ssrf.NewSafeHTTPClientWithOptions(ssrf.Options{
			Timeout:      timeout,
			RequireHTTPS: true,
			MaxRedirects: 5,
		})
		safeClient.Transport = &budgetRoundTripper{base: safeClient.Transport}
		client.InstallProtocol("https", githttp.NewClientWithOptions(safeClient, &githttp.ClientOptions{
			RedirectPolicy: githttp.FollowInitialRedirects,
		}))
	})
}

// GoGitFetcher clones Git repositories into memory over SSRF-hardened HTTPS.
type GoGitFetcher struct {
	timeout      time.Duration
	maxRepoBytes int64
}

func NewGoGitFetcher(timeout time.Duration, maxRepoBytes int64) *GoGitFetcher {
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	if maxRepoBytes <= 0 {
		maxRepoBytes = appext.MaxRepoBytes
	}
	ensureSafeHTTPSProtocol(timeout)
	return &GoGitFetcher{
		timeout:      timeout,
		maxRepoBytes: maxRepoBytes,
	}
}

func (f *GoGitFetcher) Fetch(ctx context.Context, gitURL, ref, authToken string) (*appext.FetchedRepo, error) {
	if err := ssrf.ValidateHTTPSURL(ctx, gitURL); err != nil {
		return nil, fmt.Errorf("%w: %v", domainext.ErrInvalidURL, err)
	}

	cloneCtx, cancel := context.WithTimeout(ctx, f.timeout)
	defer cancel()
	cloneCtx = context.WithValue(cloneCtx, byteBudgetKey{}, &byteBudget{limit: f.maxRepoBytes})

	var auth transport.AuthMethod
	if strings.TrimSpace(authToken) != "" {
		auth = &githttp.BasicAuth{
			Username: "x-access-token",
			Password: authToken,
		}
	}

	repo, err := f.cloneRef(cloneCtx, gitURL, strings.TrimSpace(ref), auth)
	if err != nil {
		if errors.Is(err, ssrf.ErrResponseTooLarge) {
			return nil, fmt.Errorf("%w: %v", domainext.ErrLimitExceeded, err)
		}
		return nil, err
	}

	head, err := repo.Head()
	if err != nil {
		return nil, fmt.Errorf("resolve repository head: %w", err)
	}
	commit, err := repo.CommitObject(head.Hash())
	if err != nil {
		return nil, fmt.Errorf("read commit object: %w", err)
	}

	return ReadRepoFromCommit(commit, appext.MaxSingleFileBytes, appext.MaxExtensionBytes, appext.MaxFileCount)
}

func (f *GoGitFetcher) cloneRef(ctx context.Context, gitURL, ref string, auth transport.AuthMethod) (*git.Repository, error) {
	baseOpts := func(refName plumbing.ReferenceName) *git.CloneOptions {
		opts := &git.CloneOptions{
			URL:          gitURL,
			Auth:         auth,
			Depth:        1,
			SingleBranch: true,
			Tags:         git.NoTags,
		}
		if refName != "" {
			opts.ReferenceName = refName
		}
		return opts
	}

	if ref == "" {
		return git.CloneContext(ctx, memory.NewStorage(), nil, baseOpts(""))
	}

	if strings.HasPrefix(ref, "refs/") {
		return git.CloneContext(ctx, memory.NewStorage(), nil, baseOpts(plumbing.ReferenceName(ref)))
	}

	repo, err := git.CloneContext(ctx, memory.NewStorage(), nil, baseOpts(plumbing.NewBranchReferenceName(ref)))
	if err == nil {
		return repo, nil
	}
	// If the ref isn't a branch, retry as an explicit tag before failing.
	if errors.Is(err, git.NoMatchingRefSpecError{}) || errors.Is(err, plumbing.ErrReferenceNotFound) || strings.Contains(err.Error(), "couldn't find remote ref") {
		return git.CloneContext(ctx, memory.NewStorage(), nil, baseOpts(plumbing.NewTagReferenceName(ref)))
	}
	return nil, err
}

// ReadRepoFromCommit extracts grtblog-extensions.json and each package's manifest, lockfile, and dist/ blobs
// directly from a Git commit tree, rejecting symbolic links, submodules, and oversized files.
func ReadRepoFromCommit(
	commit *object.Commit,
	maxSingleFile int64,
	maxExtBytes int64,
	maxFiles int,
) (*appext.FetchedRepo, error) {
	if commit == nil {
		return nil, fmt.Errorf("%w: nil commit", domainext.ErrInvalidManifest)
	}

	rootTree, err := commit.Tree()
	if err != nil {
		return nil, fmt.Errorf("read root tree: %w", err)
	}

	repoManifestRaw, err := readTreeFileBounded(rootTree, "grtblog-extensions.json", maxSingleFile)
	if err != nil {
		return nil, fmt.Errorf("%w: grtblog-extensions.json: %v", domainext.ErrInvalidManifest, err)
	}
	repoManifest, err := appext.ValidateRepoManifest(repoManifestRaw)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domainext.ErrInvalidManifest, err)
	}

	out := &appext.FetchedRepo{
		CommitSHA:       commit.Hash.String(),
		RepoManifestRaw: repoManifestRaw,
		RepoManifest:    repoManifest,
		Extensions:      make(map[string]*appext.FetchedExtension, len(repoManifest.Extensions)),
	}

	for _, entry := range repoManifest.Extensions {
		fetched := &appext.FetchedExtension{
			Name: entry.Name,
			Path: entry.Path,
		}
		pkgTree, treeErr := rootTree.Tree(entry.Path)
		if treeErr != nil {
			fetched.ReadError = fmt.Errorf("%w: package directory %q: %v", domainext.ErrInvalidManifest, entry.Path, treeErr)
			out.Extensions[entry.Name] = fetched
			continue
		}

		manifestRaw, mErr := readTreeFileBounded(pkgTree, "extension.json", maxSingleFile)
		if mErr != nil {
			fetched.ReadError = mErr
			out.Extensions[entry.Name] = fetched
			continue
		}
		lockRaw, lErr := readTreeFileBounded(pkgTree, "manifest.lock.json", maxSingleFile)
		if lErr != nil {
			fetched.ReadError = lErr
			out.Extensions[entry.Name] = fetched
			continue
		}

		distTree, dErr := pkgTree.Tree("dist")
		if dErr != nil {
			fetched.ReadError = fmt.Errorf("%w: dist/: %v", domainext.ErrInvalidManifest, dErr)
			out.Extensions[entry.Name] = fetched
			continue
		}

		distFiles := make(map[string][]byte)
		actualStats := make(map[string]appext.ActualFileStat)
		var totalBytes int64
		if walkErr := collectDistTree(distTree, "dist", maxSingleFile, maxExtBytes, maxFiles, &totalBytes, distFiles, actualStats); walkErr != nil {
			fetched.ReadError = walkErr
			out.Extensions[entry.Name] = fetched
			continue
		}

		fetched.ManifestRaw = manifestRaw
		fetched.LockfileRaw = lockRaw
		fetched.DistFiles = distFiles
		fetched.ActualStats = actualStats
		out.Extensions[entry.Name] = fetched
	}

	return out, nil
}

func readTreeFileBounded(tree *object.Tree, relPath string, maxBytes int64) ([]byte, error) {
	entry, err := tree.FindEntry(relPath)
	if err != nil {
		return nil, err
	}
	if entry.Mode == filemode.Symlink || entry.Mode == filemode.Submodule {
		return nil, fmt.Errorf("%w: %s", domainext.ErrSymlinkForbidden, relPath)
	}
	if entry.Mode != filemode.Regular && entry.Mode != filemode.Executable {
		return nil, fmt.Errorf("%w: %s is not a regular file", domainext.ErrInvalidManifest, relPath)
	}
	f, err := tree.TreeEntryFile(entry)
	if err != nil {
		return nil, err
	}
	return readFileBounded(f, maxBytes, relPath)
}

func collectDistTree(
	tree *object.Tree,
	prefix string,
	maxSingleFile int64,
	maxExtBytes int64,
	maxFiles int,
	totalBytes *int64,
	distFiles map[string][]byte,
	actualStats map[string]appext.ActualFileStat,
) error {
	for _, entry := range tree.Entries {
		relPosix := path.Join(prefix, entry.Name)
		switch entry.Mode {
		case filemode.Dir:
			subTree, err := tree.Tree(entry.Name)
			if err != nil {
				return err
			}
			if err := collectDistTree(subTree, relPosix, maxSingleFile, maxExtBytes, maxFiles, totalBytes, distFiles, actualStats); err != nil {
				return err
			}
		case filemode.Symlink, filemode.Submodule:
			return fmt.Errorf("%w: %s", domainext.ErrSymlinkForbidden, relPosix)
		case filemode.Regular, filemode.Executable:
			if len(distFiles) >= maxFiles {
				return fmt.Errorf("%w: dist file count exceeds %d", domainext.ErrLimitExceeded, maxFiles)
			}
			f, err := tree.TreeEntryFile(&entry)
			if err != nil {
				return err
			}
			data, err := readFileBounded(f, maxSingleFile, relPosix)
			if err != nil {
				return err
			}
			*totalBytes += int64(len(data))
			if *totalBytes > maxExtBytes {
				return fmt.Errorf("%w: extension dist exceeds %d bytes", domainext.ErrLimitExceeded, maxExtBytes)
			}
			sum := sha256.Sum256(data)
			distFiles[relPosix] = data
			actualStats[relPosix] = appext.ActualFileStat{
				SHA256: hex.EncodeToString(sum[:]),
				Size:   int64(len(data)),
			}
		default:
			return fmt.Errorf("%w: unsupported git tree mode %v at %s", domainext.ErrInvalidManifest, entry.Mode, relPosix)
		}
	}
	return nil
}

func readFileBounded(f *object.File, maxBytes int64, name string) ([]byte, error) {
	if f.Size > maxBytes {
		return nil, fmt.Errorf("%w: %s exceeds %d bytes", domainext.ErrLimitExceeded, name, maxBytes)
	}
	rc, err := f.Reader()
	if err != nil {
		return nil, err
	}
	defer func() { _ = rc.Close() }()

	limited := io.LimitReader(rc, maxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("%w: %s exceeds %d bytes", domainext.ErrLimitExceeded, name, maxBytes)
	}
	return data, nil
}

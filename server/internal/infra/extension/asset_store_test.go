package extension

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAssetStoreLifecycleAndSecurity(t *testing.T) {
	store := NewAssetStore(t.TempDir())
	digest1 := strings.Repeat("a", 64)
	digest2 := strings.Repeat("b", 64)
	digest3 := strings.Repeat("c", 64)

	err := store.WriteDist("grtblog-demo", "svelte-counter", digest1, map[string][]byte{
		"dist/entry.js":  []byte("console.log(1)"),
		"dist/style.css": []byte("body{}"),
	})
	if err != nil {
		t.Fatalf("WriteDist failed: %v", err)
	}

	// Idempotent rewrite
	if err := store.WriteDist("grtblog-demo", "svelte-counter", digest1, map[string][]byte{
		"dist/entry.js": []byte("console.log(1)"),
	}); err != nil {
		t.Fatalf("idempotent WriteDist failed: %v", err)
	}

	resolved, err := store.ResolveFile("grtblog-demo", "svelte-counter", digest1, "entry.js")
	if err != nil {
		t.Fatalf("ResolveFile failed: %v", err)
	}
	content, err := os.ReadFile(resolved)
	if err != nil || string(content) != "console.log(1)" {
		t.Fatalf("unexpected resolved file content: %q, err=%v", string(content), err)
	}

	// Traversal & disallowed extension rejection
	for _, bad := range []string{"../entry.js", "entry.html", "/etc/passwd", "sub\\entry.js", ""} {
		if _, err := store.ResolveFile("grtblog-demo", "svelte-counter", digest1, bad); !errors.Is(err, ErrInvalidAsset) {
			t.Errorf("expected ErrInvalidAsset for %q, got %v", bad, err)
		}
	}

	// Symlink inside dist rejected
	symPath := filepath.Join(filepath.Dir(resolved), "link.js")
	if err := os.Symlink(resolved, symPath); err == nil {
		if _, err := store.ResolveFile("grtblog-demo", "svelte-counter", digest1, "link.js"); !errors.Is(err, ErrInvalidAsset) {
			t.Fatalf("expected ErrInvalidAsset for symlink, got %v", err)
		}
	}

	// Missing file returns ErrAssetNotFound
	if _, err := store.ResolveFile("grtblog-demo", "svelte-counter", digest1, "missing.js"); !errors.Is(err, ErrAssetNotFound) {
		t.Fatalf("expected ErrAssetNotFound, got %v", err)
	}

	// Prune keeps current + previous only
	_ = store.WriteDist("grtblog-demo", "svelte-counter", digest2, map[string][]byte{"dist/entry.js": []byte("2")})
	_ = store.WriteDist("grtblog-demo", "svelte-counter", digest3, map[string][]byte{"dist/entry.js": []byte("3")})
	if err := store.PruneExcept("grtblog-demo", "svelte-counter", digest3, digest2); err != nil {
		t.Fatalf("PruneExcept failed: %v", err)
	}
	if store.HasDigest("grtblog-demo", "svelte-counter", digest1) {
		t.Fatalf("expected digest1 to be pruned")
	}
	if !store.HasDigest("grtblog-demo", "svelte-counter", digest2) || !store.HasDigest("grtblog-demo", "svelte-counter", digest3) {
		t.Fatalf("expected digest2 and digest3 to remain")
	}

	if err := store.RemoveAll("grtblog-demo", "svelte-counter"); err != nil {
		t.Fatalf("RemoveAll failed: %v", err)
	}
	if store.HasDigest("grtblog-demo", "svelte-counter", digest3) {
		t.Fatalf("expected all digests removed after RemoveAll")
	}
}

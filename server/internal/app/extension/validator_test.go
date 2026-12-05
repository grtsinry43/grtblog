package extension

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func validRepoJSON() []byte {
	return []byte(`{
		"schemaVersion": 1,
		"namespace": "grtblog-demo",
		"extensions": [{"name": "svelte-counter", "path": "packages/svelte-counter"}]
	}`)
}

func validManifestJSON() []byte {
	return []byte(`{
		"schemaVersion": 1,
		"name": "svelte-counter",
		"version": "1.0.0",
		"kind": "block",
		"displayName": "Counter",
		"engine": {"sdk": 1},
		"entry": "dist/entry.js",
		"style": "dist/style.css",
		"isolation": "shadow",
		"block": {
			"label": "Counter",
			"attrs": [{"key": "initial", "label": "Initial", "inputType": "number"}],
			"insertTemplate": "::: ext use=\"grtblog-demo/svelte-counter\"\n:::"
		}
	}`)
}

func validLockfileJSON(entryBody, styleBody string) []byte {
	return []byte(fmt.Sprintf(`{
		"schemaVersion": 1,
		"algorithm": "sha256",
		"files": {
			"dist/entry.js": {"sha256": %q, "size": %d},
			"dist/style.css": {"sha256": %q, "size": %d}
		}
	}`, sha256Hex(entryBody), len(entryBody), sha256Hex(styleBody), len(styleBody)))
}

func TestIsSafeRelativePosixPath(t *testing.T) {
	cases := []struct {
		path   string
		prefix string
		ok     bool
	}{
		{"dist/entry.js", "dist/", true},
		{"packages/svelte-counter", "", true},
		{"", "", false},
		{"/etc/passwd", "", false},
		{"dist/", "dist/", false},
		{"dist/../secret.js", "dist/", false},
		{"../escape", "", false},
		{"dist/./entry.js", "dist/", false},
		{"dist//entry.js", "dist/", false},
		{"dist\\entry.js", "dist/", false},
		{"dist/entry.js\x00", "dist/", false},
		{"src/entry.js", "dist/", false},
	}
	for _, tc := range cases {
		if got := IsSafeRelativePosixPath(tc.path, tc.prefix); got != tc.ok {
			t.Errorf("IsSafeRelativePosixPath(%q, %q) = %v, want %v", tc.path, tc.prefix, got, tc.ok)
		}
	}
}

func TestValidateExtensionPackage_ValidAndFailures(t *testing.T) {
	entryBody := "export default { apiVersion: 1, kind: 'block', mount() {} };"
	styleBody := ".card { color: red; }"
	actual := map[string]ActualFileStat{
		"dist/entry.js":  {SHA256: sha256Hex(entryBody), Size: int64(len(entryBody))},
		"dist/style.css": {SHA256: sha256Hex(styleBody), Size: int64(len(styleBody))},
	}

	pkg, err := ValidateExtensionPackage(validRepoJSON(), "svelte-counter", validManifestJSON(), validLockfileJSON(entryBody, styleBody), actual)
	if err != nil {
		t.Fatalf("expected valid package, got %v", err)
	}
	if pkg.FilesDigest == "" || len(pkg.FilesDigest) != 64 {
		t.Fatalf("unexpected files digest: %q", pkg.FilesDigest)
	}

	// Deterministic digest regardless of map iteration order
	if d2 := ComputeLockfileDigest(pkg.Lockfile); d2 != pkg.FilesDigest {
		t.Fatalf("digest not deterministic: %s != %s", d2, pkg.FilesDigest)
	}

	// Tampered sha256 & extra file
	badActual := map[string]ActualFileStat{
		"dist/entry.js": {SHA256: strings.Repeat("f", 64), Size: int64(len(entryBody))},
		"dist/extra.js": {SHA256: sha256Hex("x"), Size: 1},
	}
	_, err = ValidateExtensionPackage(validRepoJSON(), "svelte-counter", validManifestJSON(), validLockfileJSON(entryBody, styleBody), badActual)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected ValidationError, got %v", err)
	}
	codes := map[string]bool{}
	for _, iss := range ve.Issues {
		codes[iss.Code] = true
	}
	for _, wantCode := range []string{"sha256_mismatch", "missing_actual_file", "unrecorded_file"} {
		if !codes[wantCode] {
			t.Errorf("expected issue code %q in %v", wantCode, ve.Issues)
		}
	}
}

func TestValidateLockfileDisallowedAndLimits(t *testing.T) {
	_, err := ValidateLockfile([]byte(`{
		"schemaVersion": 1,
		"algorithm": "sha256",
		"files": {
			"dist/index.html": {"sha256": "` + strings.Repeat("a", 64) + `", "size": 10}
		}
	}`))
	if err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("expected disallowed extension error, got %v", err)
	}

	_, err = ValidateLockfile([]byte(fmt.Sprintf(`{
		"schemaVersion": 1,
		"algorithm": "sha256",
		"files": {
			"dist/huge.js": {"sha256": "%s", "size": %d}
		}
	}`, strings.Repeat("a", 64), MaxSingleFileBytes+1)))
	if err == nil || !strings.Contains(err.Error(), "exceeds limit") {
		t.Fatalf("expected single file limit error, got %v", err)
	}
}

func TestValidateManifestRejectsShadowForPageEffect(t *testing.T) {
	raw := []byte(`{
		"schemaVersion": 1,
		"name": "paper-texture",
		"version": "1.0.0",
		"kind": "page-effect",
		"displayName": "Paper",
		"engine": {"sdk": 1},
		"entry": "dist/entry.js",
		"isolation": "shadow"
	}`)
	_, err := ValidateExtensionManifest(raw, "paper-texture")
	if err == nil || !strings.Contains(err.Error(), "only allowed for kind") {
		t.Fatalf("expected shadow isolation rejection for page-effect, got %v", err)
	}
}

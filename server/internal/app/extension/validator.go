package extension

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
)

const (
	SchemaVersionV1 = 1
	SDKVersionV1    = 1

	MaxRepoBytes       int64 = 50 * 1024 * 1024
	MaxExtensionBytes  int64 = 10 * 1024 * 1024
	MaxSingleFileBytes int64 = 5 * 1024 * 1024
	MaxFileCount             = 100
)

var (
	NamespaceRegex     = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,31}$`)
	ExtensionNameRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,47}$`)
	ExtensionIDRegex   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,31}/[a-z0-9][a-z0-9-]{1,47}$`)
	SemVerRegex        = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)
	SHA256Regex        = regexp.MustCompile(`^[a-f0-9]{64}$`)

	allowedAssetExts = map[string]struct{}{
		".js":    {},
		".mjs":   {},
		".css":   {},
		".json":  {},
		".svg":   {},
		".png":   {},
		".jpg":   {},
		".jpeg":  {},
		".webp":  {},
		".avif":  {},
		".woff2": {},
		".wasm":  {},
	}
	allowedEntryExts = map[string]struct{}{
		".js":  {},
		".mjs": {},
	}
	allowedStyleExts = map[string]struct{}{
		".css": {},
	}
	validKinds = map[string]struct{}{
		"block":       {},
		"page-effect": {},
		"site-effect": {},
	}
	validIsolations = map[string]struct{}{
		"shadow": {},
		"light":  {},
	}
	validPermissions = map[string]struct{}{
		"network":   {},
		"storage":   {},
		"clipboard": {},
	}
	validInputTypes = map[string]struct{}{
		"text":   {},
		"switch": {},
		"number": {},
	}
)

type RepoEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type RepoManifest struct {
	SchemaVersion int         `json:"schemaVersion"`
	Namespace     string      `json:"namespace"`
	Repository    string      `json:"repository,omitempty"`
	Extensions    []RepoEntry `json:"extensions"`
}

type EngineSpec struct {
	Grtblog string `json:"grtblog,omitempty"`
	SDK     int    `json:"sdk"`
}

type BlockAttribute struct {
	Key          string `json:"key"`
	Label        string `json:"label"`
	Placeholder  string `json:"placeholder,omitempty"`
	DefaultValue string `json:"defaultValue,omitempty"`
	InputType    string `json:"inputType,omitempty"`
}

type BlockBody struct {
	Label        string `json:"label,omitempty"`
	Placeholder  string `json:"placeholder,omitempty"`
	DefaultValue string `json:"defaultValue,omitempty"`
}

type BlockMeta struct {
	Label          string           `json:"label"`
	Attrs          []BlockAttribute `json:"attrs"`
	Body           *BlockBody       `json:"body,omitempty"`
	InsertTemplate string           `json:"insertTemplate"`
	ReserveHeight  string           `json:"reserveHeight,omitempty"`
	FallbackText   string           `json:"fallbackText,omitempty"`
}

type ExtensionManifest struct {
	SchemaVersion int              `json:"schemaVersion"`
	Name          string           `json:"name"`
	Version       string           `json:"version"`
	Kind          string           `json:"kind"`
	DisplayName   string           `json:"displayName"`
	Description   string           `json:"description,omitempty"`
	Author        string           `json:"author,omitempty"`
	License       string           `json:"license,omitempty"`
	Engine        *EngineSpec      `json:"engine"`
	Entry         string           `json:"entry"`
	Style         string           `json:"style,omitempty"`
	Isolation     string           `json:"isolation,omitempty"`
	Permissions   []string         `json:"permissions,omitempty"`
	Block         *BlockMeta       `json:"block,omitempty"`
	Params        []BlockAttribute `json:"params,omitempty"`
}

type LockfileEntry struct {
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type Lockfile struct {
	SchemaVersion int                      `json:"schemaVersion"`
	Algorithm     string                   `json:"algorithm"`
	Files         map[string]LockfileEntry `json:"files"`
}

type ActualFileStat struct {
	SHA256 string
	Size   int64
}

type ValidationIssue struct {
	Path    string `json:"path"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ValidationError struct {
	Issues []ValidationIssue
}

func (e *ValidationError) Error() string {
	if len(e.Issues) == 0 {
		return "validation failed"
	}
	return fmt.Sprintf("validation failed (%d issues): %s: %s", len(e.Issues), e.Issues[0].Path, e.Issues[0].Message)
}

// EffectiveIsolation resolves the runtime DOM isolation mode for a validated manifest.
func (m *ExtensionManifest) EffectiveIsolation() string {
	if m.Kind != "block" {
		return "light"
	}
	if m.Isolation == "light" {
		return "light"
	}
	return "shadow"
}

// IsSafeRelativePosixPath validates that value is a non-empty relative POSIX path without traversal.
func IsSafeRelativePosixPath(value string, mustStartWith string) bool {
	if value == "" {
		return false
	}
	if strings.ContainsRune(value, '\x00') || strings.ContainsRune(value, '\\') {
		return false
	}
	if strings.HasPrefix(value, "/") || strings.HasSuffix(value, "/") {
		return false
	}
	if strings.Contains(value, "//") {
		return false
	}
	for _, seg := range strings.Split(value, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	if mustStartWith != "" {
		if !strings.HasPrefix(value, mustStartWith) || len(value) <= len(mustStartWith) {
			return false
		}
	}
	return true
}

func lowerExt(relPath string) string {
	base := path.Base(relPath)
	idx := strings.LastIndex(base, ".")
	if idx <= 0 {
		return ""
	}
	return strings.ToLower(base[idx:])
}

// IsAllowedAssetFile checks path safety and extension against the static asset whitelist.
func IsAllowedAssetFile(relPath string) bool {
	if !IsSafeRelativePosixPath(relPath, "") {
		return false
	}
	_, ok := allowedAssetExts[lowerExt(relPath)]
	return ok
}

func ValidateRepoManifest(raw []byte) (*RepoManifest, error) {
	var m RepoManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, &ValidationError{Issues: []ValidationIssue{{
			Path: "$", Code: "invalid_json", Message: err.Error(),
		}}}
	}

	var issues []ValidationIssue
	if m.SchemaVersion != SchemaVersionV1 {
		issues = append(issues, ValidationIssue{
			Path: "schemaVersion", Code: "invalid_schema_version",
			Message: fmt.Sprintf("schemaVersion must be %d", SchemaVersionV1),
		})
	}
	if !NamespaceRegex.MatchString(m.Namespace) {
		issues = append(issues, ValidationIssue{
			Path: "namespace", Code: "invalid_namespace",
			Message: "namespace must match ^[a-z0-9][a-z0-9-]{1,31}$",
		})
	}
	if len(m.Extensions) == 0 {
		issues = append(issues, ValidationIssue{
			Path: "extensions", Code: "invalid_extensions",
			Message: "extensions must be a non-empty array",
		})
	}

	seenNames := make(map[string]struct{}, len(m.Extensions))
	seenPaths := make(map[string]struct{}, len(m.Extensions))
	for i, entry := range m.Extensions {
		itemPath := fmt.Sprintf("extensions[%d]", i)
		if !ExtensionNameRegex.MatchString(entry.Name) {
			issues = append(issues, ValidationIssue{
				Path: itemPath + ".name", Code: "invalid_name",
				Message: "extension name must match ^[a-z0-9][a-z0-9-]{1,47}$",
			})
		} else if _, dup := seenNames[entry.Name]; dup {
			issues = append(issues, ValidationIssue{
				Path: itemPath + ".name", Code: "duplicate_name",
				Message: fmt.Sprintf("duplicate extension name %q", entry.Name),
			})
		} else {
			seenNames[entry.Name] = struct{}{}
		}

		if !IsSafeRelativePosixPath(entry.Path, "") {
			issues = append(issues, ValidationIssue{
				Path: itemPath + ".path", Code: "unsafe_path",
				Message: "extension path must be a safe relative POSIX path",
			})
		} else if _, dup := seenPaths[entry.Path]; dup {
			issues = append(issues, ValidationIssue{
				Path: itemPath + ".path", Code: "duplicate_path",
				Message: fmt.Sprintf("duplicate extension path %q", entry.Path),
			})
		} else {
			seenPaths[entry.Path] = struct{}{}
		}
	}

	if len(issues) > 0 {
		return nil, &ValidationError{Issues: issues}
	}
	return &m, nil
}

func validateAttributeList(attrs []BlockAttribute, basePath string, issues *[]ValidationIssue) {
	seenKeys := make(map[string]struct{}, len(attrs))
	for i, attr := range attrs {
		itemPath := fmt.Sprintf("%s[%d]", basePath, i)
		if strings.TrimSpace(attr.Key) == "" {
			*issues = append(*issues, ValidationIssue{
				Path: itemPath + ".key", Code: "invalid_string",
				Message: "attribute key must be a non-empty string",
			})
		} else if _, dup := seenKeys[attr.Key]; dup {
			*issues = append(*issues, ValidationIssue{
				Path: itemPath + ".key", Code: "duplicate_key",
				Message: fmt.Sprintf("duplicate attribute key %q", attr.Key),
			})
		} else {
			seenKeys[attr.Key] = struct{}{}
		}

		if strings.TrimSpace(attr.Label) == "" {
			*issues = append(*issues, ValidationIssue{
				Path: itemPath + ".label", Code: "invalid_string",
				Message: "attribute label must be a non-empty string",
			})
		}
		if attr.InputType != "" {
			if _, ok := validInputTypes[attr.InputType]; !ok {
				*issues = append(*issues, ValidationIssue{
					Path: itemPath + ".inputType", Code: "invalid_enum",
					Message: "inputType must be one of text, switch, number",
				})
			}
		}
	}
}

func ValidateExtensionManifest(raw []byte, expectedName string) (*ExtensionManifest, error) {
	var m ExtensionManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, &ValidationError{Issues: []ValidationIssue{{
			Path: "$", Code: "invalid_json", Message: err.Error(),
		}}}
	}

	var issues []ValidationIssue
	if m.SchemaVersion != SchemaVersionV1 {
		issues = append(issues, ValidationIssue{
			Path: "schemaVersion", Code: "invalid_schema_version",
			Message: fmt.Sprintf("schemaVersion must be %d", SchemaVersionV1),
		})
	}
	if !ExtensionNameRegex.MatchString(m.Name) {
		issues = append(issues, ValidationIssue{
			Path: "name", Code: "invalid_name",
			Message: "name must match ^[a-z0-9][a-z0-9-]{1,47}$",
		})
	} else if expectedName != "" && m.Name != expectedName {
		issues = append(issues, ValidationIssue{
			Path: "name", Code: "name_mismatch",
			Message: fmt.Sprintf("manifest name %q does not match expected %q", m.Name, expectedName),
		})
	}
	if !SemVerRegex.MatchString(m.Version) {
		issues = append(issues, ValidationIssue{
			Path: "version", Code: "invalid_version",
			Message: "version must be a valid SemVer string",
		})
	}
	if _, ok := validKinds[m.Kind]; !ok {
		issues = append(issues, ValidationIssue{
			Path: "kind", Code: "invalid_kind",
			Message: "kind must be one of block, page-effect, site-effect",
		})
	}
	if strings.TrimSpace(m.DisplayName) == "" {
		issues = append(issues, ValidationIssue{
			Path: "displayName", Code: "invalid_string",
			Message: "displayName must be a non-empty string",
		})
	}
	if m.Engine == nil || m.Engine.SDK != SDKVersionV1 {
		issues = append(issues, ValidationIssue{
			Path: "engine.sdk", Code: "unsupported_sdk",
			Message: fmt.Sprintf("engine.sdk must be %d", SDKVersionV1),
		})
	}
	if !IsSafeRelativePosixPath(m.Entry, "dist/") {
		issues = append(issues, ValidationIssue{
			Path: "entry", Code: "invalid_entry",
			Message: "entry must be a safe path under dist/ ending in .js or .mjs",
		})
	} else if _, ok := allowedEntryExts[lowerExt(m.Entry)]; !ok {
		issues = append(issues, ValidationIssue{
			Path: "entry", Code: "invalid_entry",
			Message: "entry must end in .js or .mjs",
		})
	}

	if m.Style != "" {
		if !IsSafeRelativePosixPath(m.Style, "dist/") {
			issues = append(issues, ValidationIssue{
				Path: "style", Code: "invalid_style",
				Message: "style must be a safe path under dist/ ending in .css",
			})
		} else if _, ok := allowedStyleExts[lowerExt(m.Style)]; !ok {
			issues = append(issues, ValidationIssue{
				Path: "style", Code: "invalid_style",
				Message: "style must end in .css",
			})
		}
	}

	if m.Isolation != "" {
		if _, ok := validIsolations[m.Isolation]; !ok {
			issues = append(issues, ValidationIssue{
				Path: "isolation", Code: "invalid_isolation",
				Message: "isolation must be shadow or light",
			})
		} else if m.Kind != "" && m.Kind != "block" && m.Isolation == "shadow" {
			issues = append(issues, ValidationIssue{
				Path: "isolation", Code: "invalid_isolation_for_kind",
				Message: `isolation "shadow" is only allowed for kind "block"`,
			})
		}
	}

	seenPerms := make(map[string]struct{}, len(m.Permissions))
	for i, perm := range m.Permissions {
		if _, ok := validPermissions[perm]; !ok {
			issues = append(issues, ValidationIssue{
				Path: fmt.Sprintf("permissions[%d]", i), Code: "invalid_permission",
				Message: "permission must be one of network, storage, clipboard",
			})
		} else if _, dup := seenPerms[perm]; dup {
			issues = append(issues, ValidationIssue{
				Path: fmt.Sprintf("permissions[%d]", i), Code: "duplicate_permission",
				Message: fmt.Sprintf("duplicate permission %q", perm),
			})
		} else {
			seenPerms[perm] = struct{}{}
		}
	}

	if m.Kind == "block" {
		if m.Block == nil {
			issues = append(issues, ValidationIssue{
				Path: "block", Code: "missing_block_meta",
				Message: `block metadata is required when kind is "block"`,
			})
		} else {
			if strings.TrimSpace(m.Block.Label) == "" {
				issues = append(issues, ValidationIssue{
					Path: "block.label", Code: "invalid_string",
					Message: "block.label must be a non-empty string",
				})
			}
			validateAttributeList(m.Block.Attrs, "block.attrs", &issues)
		}
	} else if m.Block != nil {
		issues = append(issues, ValidationIssue{
			Path: "block", Code: "unexpected_block_meta",
			Message: `block metadata is only allowed when kind is "block"`,
		})
	}

	if len(m.Params) > 0 {
		validateAttributeList(m.Params, "params", &issues)
	}

	if len(issues) > 0 {
		return nil, &ValidationError{Issues: issues}
	}
	return &m, nil
}

func ValidateLockfile(raw []byte) (*Lockfile, error) {
	var l Lockfile
	if err := json.Unmarshal(raw, &l); err != nil {
		return nil, &ValidationError{Issues: []ValidationIssue{{
			Path: "$", Code: "invalid_json", Message: err.Error(),
		}}}
	}

	var issues []ValidationIssue
	if l.SchemaVersion != SchemaVersionV1 {
		issues = append(issues, ValidationIssue{
			Path: "schemaVersion", Code: "invalid_schema_version",
			Message: fmt.Sprintf("schemaVersion must be %d", SchemaVersionV1),
		})
	}
	if l.Algorithm != "sha256" {
		issues = append(issues, ValidationIssue{
			Path: "algorithm", Code: "unsupported_algorithm",
			Message: `algorithm must be "sha256"`,
		})
	}
	if len(l.Files) == 0 {
		issues = append(issues, ValidationIssue{
			Path: "files", Code: "empty_files",
			Message: "files must contain at least one artifact",
		})
	}
	if len(l.Files) > MaxFileCount {
		issues = append(issues, ValidationIssue{
			Path: "files", Code: "too_many_files",
			Message: fmt.Sprintf("file count %d exceeds limit of %d", len(l.Files), MaxFileCount),
		})
	}

	var totalBytes int64
	keys := make([]string, 0, len(l.Files))
	for k := range l.Files {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, filePath := range keys {
		entry := l.Files[filePath]
		fieldPath := fmt.Sprintf(`files[%q]`, filePath)
		if !IsSafeRelativePosixPath(filePath, "dist/") {
			issues = append(issues, ValidationIssue{
				Path: fieldPath, Code: "unsafe_path",
				Message: "lockfile path must be a safe relative POSIX path under dist/",
			})
			continue
		}
		if !IsAllowedAssetFile(filePath) {
			issues = append(issues, ValidationIssue{
				Path: fieldPath, Code: "disallowed_extension",
				Message: fmt.Sprintf("file extension for %q is not allowed", filePath),
			})
			continue
		}
		if !SHA256Regex.MatchString(entry.SHA256) {
			issues = append(issues, ValidationIssue{
				Path: fieldPath + ".sha256", Code: "invalid_sha256",
				Message: "sha256 must be a 64-character lowercase hex digest",
			})
			continue
		}
		if entry.Size < 0 {
			issues = append(issues, ValidationIssue{
				Path: fieldPath + ".size", Code: "invalid_size",
				Message: "size must be non-negative",
			})
			continue
		}
		if entry.Size > MaxSingleFileBytes {
			issues = append(issues, ValidationIssue{
				Path: fieldPath + ".size", Code: "file_too_large",
				Message: fmt.Sprintf("file size %d exceeds limit of %d", entry.Size, MaxSingleFileBytes),
			})
			continue
		}
		totalBytes += entry.Size
	}

	if totalBytes > MaxExtensionBytes {
		issues = append(issues, ValidationIssue{
			Path: "files", Code: "extension_too_large",
			Message: fmt.Sprintf("total bundle size %d exceeds limit of %d", totalBytes, MaxExtensionBytes),
		})
	}

	if len(issues) > 0 {
		return nil, &ValidationError{Issues: issues}
	}
	return &l, nil
}

// ValidatedPackage bundles validated metadata and canonical files digest.
type ValidatedPackage struct {
	Repo        *RepoManifest
	Manifest    *ExtensionManifest
	Lockfile    *Lockfile
	FilesDigest string
}

// ValidateExtensionPackage validates repo manifest, extension manifest, lockfile, and exact 1:1 file integrity.
func ValidateExtensionPackage(
	repoRaw []byte,
	extensionName string,
	manifestRaw []byte,
	lockfileRaw []byte,
	actualFiles map[string]ActualFileStat,
) (*ValidatedPackage, error) {
	var issues []ValidationIssue

	repo, repoErr := ValidateRepoManifest(repoRaw)
	if repoErr != nil {
		if ve, ok := repoErr.(*ValidationError); ok {
			for _, iss := range ve.Issues {
				iss.Path = "repo." + iss.Path
				issues = append(issues, iss)
			}
		} else {
			return nil, repoErr
		}
	}

	manifest, manifestErr := ValidateExtensionManifest(manifestRaw, extensionName)
	if manifestErr != nil {
		if ve, ok := manifestErr.(*ValidationError); ok {
			for _, iss := range ve.Issues {
				iss.Path = "manifest." + iss.Path
				issues = append(issues, iss)
			}
		} else {
			return nil, manifestErr
		}
	}

	lock, lockErr := ValidateLockfile(lockfileRaw)
	if lockErr != nil {
		if ve, ok := lockErr.(*ValidationError); ok {
			for _, iss := range ve.Issues {
				iss.Path = "lockfile." + iss.Path
				issues = append(issues, iss)
			}
		} else {
			return nil, lockErr
		}
	}

	if repo != nil {
		listed := false
		for _, item := range repo.Extensions {
			if item.Name == extensionName {
				listed = true
				break
			}
		}
		if !listed {
			issues = append(issues, ValidationIssue{
				Path: "repo.extensions", Code: "extension_not_listed",
				Message: fmt.Sprintf("extension %q is not listed in repository manifest", extensionName),
			})
		}
	}

	if manifest != nil && lock != nil {
		if _, ok := lock.Files[manifest.Entry]; !ok {
			issues = append(issues, ValidationIssue{
				Path: "manifest.entry", Code: "entry_missing_from_lockfile",
				Message: fmt.Sprintf("entry %q is missing from manifest.lock.json", manifest.Entry),
			})
		}
		if manifest.Style != "" {
			if _, ok := lock.Files[manifest.Style]; !ok {
				issues = append(issues, ValidationIssue{
					Path: "manifest.style", Code: "style_missing_from_lockfile",
					Message: fmt.Sprintf("style %q is missing from manifest.lock.json", manifest.Style),
				})
			}
		}
	}

	if lock != nil && actualFiles != nil {
		actualKeys := make([]string, 0, len(actualFiles))
		for k := range actualFiles {
			actualKeys = append(actualKeys, k)
		}
		sort.Strings(actualKeys)

		for _, actualPath := range actualKeys {
			if !IsSafeRelativePosixPath(actualPath, "dist/") {
				issues = append(issues, ValidationIssue{
					Path: fmt.Sprintf("actualFiles[%q]", actualPath), Code: "unsafe_actual_path",
					Message: fmt.Sprintf("actual file path %q is unsafe", actualPath),
				})
			} else if !IsAllowedAssetFile(actualPath) {
				issues = append(issues, ValidationIssue{
					Path: fmt.Sprintf("actualFiles[%q]", actualPath), Code: "disallowed_actual_extension",
					Message: fmt.Sprintf("actual file %q has a disallowed extension", actualPath),
				})
			} else if _, ok := lock.Files[actualPath]; !ok {
				issues = append(issues, ValidationIssue{
					Path: fmt.Sprintf("actualFiles[%q]", actualPath), Code: "unrecorded_file",
					Message: fmt.Sprintf("file %q exists in dist/ but is missing from manifest.lock.json", actualPath),
				})
			}
		}

		lockKeys := make([]string, 0, len(lock.Files))
		for k := range lock.Files {
			lockKeys = append(lockKeys, k)
		}
		sort.Strings(lockKeys)

		for _, lockedPath := range lockKeys {
			expected := lock.Files[lockedPath]
			actual, ok := actualFiles[lockedPath]
			if !ok {
				issues = append(issues, ValidationIssue{
					Path: fmt.Sprintf("lockfile.files[%q]", lockedPath), Code: "missing_actual_file",
					Message: fmt.Sprintf("locked file %q does not exist in dist/", lockedPath),
				})
				continue
			}
			if actual.Size != expected.Size {
				issues = append(issues, ValidationIssue{
					Path: fmt.Sprintf("lockfile.files[%q].size", lockedPath), Code: "size_mismatch",
					Message: fmt.Sprintf("size mismatch for %q: expected %d, got %d", lockedPath, expected.Size, actual.Size),
				})
			}
			if actual.SHA256 != expected.SHA256 {
				issues = append(issues, ValidationIssue{
					Path: fmt.Sprintf("lockfile.files[%q].sha256", lockedPath), Code: "sha256_mismatch",
					Message: fmt.Sprintf("sha256 mismatch for %q", lockedPath),
				})
			}
		}
	}

	if len(issues) > 0 {
		return nil, &ValidationError{Issues: issues}
	}

	return &ValidatedPackage{
		Repo:        repo,
		Manifest:    manifest,
		Lockfile:    lock,
		FilesDigest: ComputeLockfileDigest(lock),
	}, nil
}

// ComputeLockfileDigest hashes a canonical sorted representation of lockfile entries.
func ComputeLockfileDigest(lock *Lockfile) string {
	keys := make([]string, 0, len(lock.Files))
	for k := range lock.Files {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	h := sha256.New()
	_, _ = fmt.Fprintf(h, "v%d:%s\n", lock.SchemaVersion, lock.Algorithm)
	for _, k := range keys {
		entry := lock.Files[k]
		_, _ = fmt.Fprintf(h, "%s:%s:%d\n", k, entry.SHA256, entry.Size)
	}
	return hex.EncodeToString(h.Sum(nil))
}

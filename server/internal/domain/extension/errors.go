package extension

import "errors"

var (
	ErrSourceNotFound               = errors.New("extension source not found")
	ErrSourceURLConflict            = errors.New("extension source git url already exists")
	ErrSourceHasInstalledExtensions = errors.New("extension source still has installed extensions")
	ErrExtensionNotFound            = errors.New("extension not found")
	ErrExtensionConflict            = errors.New("extension id already exists")
	ErrCommitMismatch               = errors.New("remote commit sha does not match reviewed commit sha")
	ErrNoPreviousVersion            = errors.New("extension has no previous version to roll back to")
	ErrInvalidManifest              = errors.New("invalid extension manifest")
	ErrInvalidURL                   = errors.New("invalid or blocked extension git url")
	ErrIntegrityViolation           = errors.New("extension artifact integrity check failed")
	ErrSymlinkForbidden             = errors.New("symbolic links and submodules are forbidden in extension repositories")
	ErrLimitExceeded                = errors.New("extension repository or bundle exceeds size limits")
)

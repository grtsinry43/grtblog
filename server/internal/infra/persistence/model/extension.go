package model

import (
	"time"

	"gorm.io/datatypes"
)

type ExtensionSource struct {
	ID            int64          `gorm:"column:id;primaryKey;autoIncrement"`
	Name          string         `gorm:"column:name;size:120;not null"`
	GitURL        string         `gorm:"column:git_url;type:text;uniqueIndex;not null"`
	Ref           string         `gorm:"column:ref;size:128;not null;default:'main'"`
	Namespace     string         `gorm:"column:namespace;size:64;not null;default:''"`
	Trust         string         `gorm:"column:trust;size:16;not null;default:'community'"`
	AuthTokenEnc  string         `gorm:"column:auth_token_enc;type:text;not null;default:''"`
	LastCommitSHA string         `gorm:"column:last_commit_sha;size:64;not null;default:''"`
	LastSyncedAt  *time.Time     `gorm:"column:last_synced_at"`
	LastError     string         `gorm:"column:last_error;type:text;not null;default:''"`
	CachedCatalog datatypes.JSON `gorm:"column:cached_catalog;type:jsonb"`
	CreatedAt     time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time      `gorm:"column:updated_at;autoUpdateTime"`
}

func (ExtensionSource) TableName() string { return "extension_sources" }

type Extension struct {
	ID                  int64          `gorm:"column:id;primaryKey;autoIncrement"`
	SourceID            int64          `gorm:"column:source_id;not null;index"`
	ExtID               string         `gorm:"column:ext_id;size:128;uniqueIndex;not null"`
	Namespace           string         `gorm:"column:namespace;size:64;not null"`
	Name                string         `gorm:"column:name;size:64;not null"`
	Kind                string         `gorm:"column:kind;size:32;not null"`
	Version             string         `gorm:"column:version;size:64;not null"`
	Isolation           string         `gorm:"column:isolation;size:16;not null;default:'shadow'"`
	CommitSHA           string         `gorm:"column:commit_sha;size:64;not null"`
	FilesDigest         string         `gorm:"column:files_digest;size:64;not null"`
	Manifest            datatypes.JSON `gorm:"column:manifest;type:jsonb;not null"`
	Lockfile            datatypes.JSON `gorm:"column:lockfile;type:jsonb;not null"`
	Enabled             bool           `gorm:"column:enabled;not null;default:true"`
	PreviousVersion     string         `gorm:"column:previous_version;size:64;not null;default:''"`
	PreviousCommitSHA   string         `gorm:"column:previous_commit_sha;size:64;not null;default:''"`
	PreviousFilesDigest string         `gorm:"column:previous_files_digest;size:64;not null;default:''"`
	PreviousManifest    datatypes.JSON `gorm:"column:previous_manifest;type:jsonb"`
	PreviousLockfile    datatypes.JSON `gorm:"column:previous_lockfile;type:jsonb"`
	InstalledAt         time.Time      `gorm:"column:installed_at;autoCreateTime"`
	UpdatedAt           time.Time      `gorm:"column:updated_at;autoUpdateTime"`
}

func (Extension) TableName() string { return "extensions" }

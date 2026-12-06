package persistence

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"gorm.io/datatypes"
	"gorm.io/gorm"

	domainext "github.com/grtsinry43/grtblog-v2/server/internal/domain/extension"
	"github.com/grtsinry43/grtblog-v2/server/internal/infra/persistence/model"
)

type ExtensionRepository struct {
	db *gorm.DB
}

func NewExtensionRepository(db *gorm.DB) *ExtensionRepository {
	return &ExtensionRepository{db: db}
}

func (r *ExtensionRepository) ListSources(ctx context.Context) ([]*domainext.Source, error) {
	var rows []model.ExtensionSource
	if err := r.db.WithContext(ctx).
		Order("CASE WHEN trust = 'official' THEN 0 ELSE 1 END ASC, id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]*domainext.Source, 0, len(rows))
	for i := range rows {
		res = append(res, mapSourceToDomain(&rows[i]))
	}
	return res, nil
}

func (r *ExtensionRepository) GetSourceByID(ctx context.Context, id int64) (*domainext.Source, error) {
	var rec model.ExtensionSource
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&rec).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainext.ErrSourceNotFound
		}
		return nil, err
	}
	return mapSourceToDomain(&rec), nil
}

func (r *ExtensionRepository) CreateSource(ctx context.Context, src *domainext.Source) error {
	rec := mapSourceToModel(src)
	if err := r.db.WithContext(ctx).Create(&rec).Error; err != nil {
		if isUniqueConstraintErr(err) {
			return domainext.ErrSourceURLConflict
		}
		return err
	}
	src.ID = rec.ID
	src.CreatedAt = rec.CreatedAt
	src.UpdatedAt = rec.UpdatedAt
	return nil
}

func (r *ExtensionRepository) UpdateSource(ctx context.Context, src *domainext.Source) error {
	result := r.db.WithContext(ctx).
		Model(&model.ExtensionSource{}).
		Where("id = ?", src.ID).
		Updates(map[string]any{
			"name":            src.Name,
			"git_url":         src.GitURL,
			"ref":             src.Ref,
			"namespace":       src.Namespace,
			"trust":           normalizeTrust(src.Trust),
			"auth_token_enc":  src.AuthTokenEnc,
			"last_commit_sha": src.LastCommitSHA,
			"last_synced_at":  src.LastSyncedAt,
			"last_error":      src.LastError,
			"cached_catalog":  nullableJSONBytes(src.CachedCatalog),
		})
	if result.Error != nil {
		if isUniqueConstraintErr(result.Error) {
			return domainext.ErrSourceURLConflict
		}
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domainext.ErrSourceNotFound
	}
	return nil
}

func (r *ExtensionRepository) DeleteSource(ctx context.Context, id int64) error {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Extension{}).Where("source_id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return domainext.ErrSourceHasInstalledExtensions
	}
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.ExtensionSource{})
	if result.Error != nil {
		if isForeignKeyErr(result.Error) {
			return domainext.ErrSourceHasInstalledExtensions
		}
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domainext.ErrSourceNotFound
	}
	return nil
}

func (r *ExtensionRepository) ListExtensions(ctx context.Context) ([]*domainext.Extension, error) {
	var rows []model.Extension
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]*domainext.Extension, 0, len(rows))
	for i := range rows {
		res = append(res, mapExtensionToDomain(&rows[i]))
	}
	return res, nil
}

func (r *ExtensionRepository) ListExtensionsBySourceID(ctx context.Context, sourceID int64) ([]*domainext.Extension, error) {
	var rows []model.Extension
	if err := r.db.WithContext(ctx).Where("source_id = ?", sourceID).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]*domainext.Extension, 0, len(rows))
	for i := range rows {
		res = append(res, mapExtensionToDomain(&rows[i]))
	}
	return res, nil
}

func (r *ExtensionRepository) GetExtensionByID(ctx context.Context, id int64) (*domainext.Extension, error) {
	var rec model.Extension
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&rec).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainext.ErrExtensionNotFound
		}
		return nil, err
	}
	return mapExtensionToDomain(&rec), nil
}

func (r *ExtensionRepository) GetExtensionByExtID(ctx context.Context, extID string) (*domainext.Extension, error) {
	var rec model.Extension
	if err := r.db.WithContext(ctx).Where("ext_id = ?", extID).First(&rec).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainext.ErrExtensionNotFound
		}
		return nil, err
	}
	return mapExtensionToDomain(&rec), nil
}

func (r *ExtensionRepository) CreateExtension(ctx context.Context, ext *domainext.Extension) error {
	rec := mapExtensionToModel(ext)
	if err := r.db.WithContext(ctx).Create(&rec).Error; err != nil {
		if isUniqueConstraintErr(err) {
			return domainext.ErrExtensionConflict
		}
		return err
	}
	ext.ID = rec.ID
	ext.InstalledAt = rec.InstalledAt
	ext.UpdatedAt = rec.UpdatedAt
	return nil
}

func (r *ExtensionRepository) UpdateExtension(ctx context.Context, ext *domainext.Extension) error {
	rec := mapExtensionToModel(ext)
	result := r.db.WithContext(ctx).
		Model(&model.Extension{}).
		Where("id = ?", ext.ID).
		Updates(map[string]any{
			"source_id":             rec.SourceID,
			"ext_id":                rec.ExtID,
			"namespace":             rec.Namespace,
			"name":                  rec.Name,
			"kind":                  rec.Kind,
			"version":               rec.Version,
			"isolation":             rec.Isolation,
			"commit_sha":            rec.CommitSHA,
			"files_digest":          rec.FilesDigest,
			"manifest":              rec.Manifest,
			"lockfile":              rec.Lockfile,
			"enabled":               rec.Enabled,
			"previous_version":      rec.PreviousVersion,
			"previous_commit_sha":   rec.PreviousCommitSHA,
			"previous_files_digest": rec.PreviousFilesDigest,
			"previous_manifest":     rec.PreviousManifest,
			"previous_lockfile":     rec.PreviousLockfile,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domainext.ErrExtensionNotFound
	}
	return nil
}

func (r *ExtensionRepository) DeleteExtension(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Extension{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domainext.ErrExtensionNotFound
	}
	return nil
}

func nullableJSONBytes(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}
	return datatypes.JSON(raw)
}

func normalizeTrust(trust string) string {
	if strings.TrimSpace(trust) == domainext.TrustOfficial {
		return domainext.TrustOfficial
	}
	return domainext.TrustCommunity
}

func mapSourceToModel(src *domainext.Source) model.ExtensionSource {
	return model.ExtensionSource{
		ID:            src.ID,
		Name:          src.Name,
		GitURL:        src.GitURL,
		Ref:           src.Ref,
		Namespace:     src.Namespace,
		Trust:         normalizeTrust(src.Trust),
		AuthTokenEnc:  src.AuthTokenEnc,
		LastCommitSHA: src.LastCommitSHA,
		LastSyncedAt:  src.LastSyncedAt,
		LastError:     src.LastError,
		CachedCatalog: datatypes.JSON(src.CachedCatalog),
	}
}

func mapSourceToDomain(rec *model.ExtensionSource) *domainext.Source {
	return &domainext.Source{
		ID:            rec.ID,
		Name:          rec.Name,
		GitURL:        rec.GitURL,
		Ref:           rec.Ref,
		Namespace:     rec.Namespace,
		Trust:         normalizeTrust(rec.Trust),
		AuthTokenEnc:  rec.AuthTokenEnc,
		LastCommitSHA: rec.LastCommitSHA,
		LastSyncedAt:  rec.LastSyncedAt,
		LastError:     rec.LastError,
		CachedCatalog: json.RawMessage(rec.CachedCatalog),
		CreatedAt:     rec.CreatedAt,
		UpdatedAt:     rec.UpdatedAt,
	}
}

func mapExtensionToModel(ext *domainext.Extension) model.Extension {
	var prevManifest datatypes.JSON
	if len(ext.PreviousManifest) > 0 {
		prevManifest = datatypes.JSON(ext.PreviousManifest)
	}
	var prevLockfile datatypes.JSON
	if len(ext.PreviousLockfile) > 0 {
		prevLockfile = datatypes.JSON(ext.PreviousLockfile)
	}
	return model.Extension{
		ID:                  ext.ID,
		SourceID:            ext.SourceID,
		ExtID:               ext.ExtID,
		Namespace:           ext.Namespace,
		Name:                ext.Name,
		Kind:                ext.Kind,
		Version:             ext.Version,
		Isolation:           ext.Isolation,
		CommitSHA:           ext.CommitSHA,
		FilesDigest:         ext.FilesDigest,
		Manifest:            datatypes.JSON(ext.Manifest),
		Lockfile:            datatypes.JSON(ext.Lockfile),
		Enabled:             ext.Enabled,
		PreviousVersion:     ext.PreviousVersion,
		PreviousCommitSHA:   ext.PreviousCommitSHA,
		PreviousFilesDigest: ext.PreviousFilesDigest,
		PreviousManifest:    prevManifest,
		PreviousLockfile:    prevLockfile,
	}
}

func mapExtensionToDomain(rec *model.Extension) *domainext.Extension {
	return &domainext.Extension{
		ID:                  rec.ID,
		SourceID:            rec.SourceID,
		ExtID:               rec.ExtID,
		Namespace:           rec.Namespace,
		Name:                rec.Name,
		Kind:                rec.Kind,
		Version:             rec.Version,
		Isolation:           rec.Isolation,
		CommitSHA:           rec.CommitSHA,
		FilesDigest:         rec.FilesDigest,
		Manifest:            json.RawMessage(rec.Manifest),
		Lockfile:            json.RawMessage(rec.Lockfile),
		Enabled:             rec.Enabled,
		PreviousVersion:     rec.PreviousVersion,
		PreviousCommitSHA:   rec.PreviousCommitSHA,
		PreviousFilesDigest: rec.PreviousFilesDigest,
		PreviousManifest:    json.RawMessage(rec.PreviousManifest),
		PreviousLockfile:    json.RawMessage(rec.PreviousLockfile),
		InstalledAt:         rec.InstalledAt,
		UpdatedAt:           rec.UpdatedAt,
	}
}

func isUniqueConstraintErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key") || strings.Contains(msg, "23505")
}

func isForeignKeyErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "foreign key") || strings.Contains(msg, "23503")
}

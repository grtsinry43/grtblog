package persistence

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/grtsinry43/grtblog-v2/server/internal/domain/media"
	"github.com/grtsinry43/grtblog-v2/server/internal/infra/persistence/model"
)

type UploadFileRepository struct {
	db   *gorm.DB
	repo *GormRepository[model.UploadFile]
}

func NewUploadFileRepository(db *gorm.DB) *UploadFileRepository {
	return &UploadFileRepository{
		db:   db,
		repo: NewGormRepository[model.UploadFile](db),
	}
}

func (r *UploadFileRepository) FindByHash(ctx context.Context, hash string) (*media.UploadFile, error) {
	rec, err := r.repo.First(ctx, "hash = ?", hash)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, media.ErrUploadFileNotFound
		}
		return nil, err
	}
	entity := mapUploadFileToDomain(*rec)
	return &entity, nil
}

func (r *UploadFileRepository) FindByID(ctx context.Context, id int64) (*media.UploadFile, error) {
	rec, err := r.repo.FirstByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, media.ErrUploadFileNotFound
		}
		return nil, err
	}
	entity := mapUploadFileToDomain(*rec)
	return &entity, nil
}

func (r *UploadFileRepository) Create(ctx context.Context, file *media.UploadFile) error {
	rec := mapUploadFileToModel(file)
	if err := r.repo.Create(ctx, &rec); err != nil {
		return err
	}
	file.ID = rec.ID
	file.CreatedAt = rec.CreatedAt
	return nil
}

func (r *UploadFileRepository) Update(ctx context.Context, file *media.UploadFile) error {
	return r.db.WithContext(ctx).
		Model(&model.UploadFile{}).
		Where("id = ?", file.ID).
		Updates(map[string]any{
			"name": file.Name,
			"path": file.Path,
			"type": file.Type,
			"size": file.Size,
			"hash": file.Hash,
		}).Error
}

func (r *UploadFileRepository) UpdatePath(ctx context.Context, id int64, path string) error {
	return r.db.WithContext(ctx).
		Model(&model.UploadFile{}).
		Where("id = ?", id).
		Update("path", path).Error
}

func (r *UploadFileRepository) UpdateName(ctx context.Context, id int64, name string) error {
	return r.db.WithContext(ctx).
		Model(&model.UploadFile{}).
		Where("id = ?", id).
		Update("name", name).Error
}

func (r *UploadFileRepository) List(ctx context.Context, offset int, limit int) ([]media.UploadFile, int64, error) {
	return r.ListWithFilter(ctx, media.ListFilter{}, offset, limit)
}

func (r *UploadFileRepository) ListWithFilter(ctx context.Context, filter media.ListFilter, offset int, limit int) ([]media.UploadFile, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.UploadFile{})

	if t := strings.ToLower(strings.TrimSpace(filter.Type)); t == "picture" || t == "file" {
		query = query.Where("type = ?", t)
	}
	if filter.MinSize > 0 {
		query = query.Where("size >= ?", filter.MinSize)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orderCol := "created_at"
	if strings.EqualFold(strings.TrimSpace(filter.SortBy), "size") {
		orderCol = "size"
	}
	orderDir := "DESC"
	if strings.EqualFold(strings.TrimSpace(filter.SortOrder), "asc") {
		orderDir = "ASC"
	}

	var records []model.UploadFile
	if err := query.
		Order(orderCol + " " + orderDir + ", id DESC").
		Offset(offset).
		Limit(limit).
		Find(&records).Error; err != nil {
		return nil, 0, err
	}

	files := make([]media.UploadFile, len(records))
	for i, rec := range records {
		files[i] = mapUploadFileToDomain(rec)
	}
	return files, total, nil
}

// ReplaceURLReferences 在单个数据库事务内将旧公开路径批量替换为新路径，并返回受影响实体以便触发 ISR。
func (r *UploadFileRepository) ReplaceURLReferences(ctx context.Context, oldPublicURL string, newPublicURL string) (*media.ReferenceReplaceResult, error) {
	result := &media.ReferenceReplaceResult{}
	if oldPublicURL == "" || newPublicURL == "" || oldPublicURL == newPublicURL {
		return result, nil
	}

	jsonOld := jsonStringFragment(oldPublicURL)
	jsonNew := jsonStringFragment(newPublicURL)
	oldThumbURL := strings.Replace(oldPublicURL, "/uploads/", "/uploads/thumbnails/", 1)
	newThumbURL := strings.Replace(newPublicURL, "/uploads/", "/uploads/thumbnails/", 1)
	jsonOldThumb := jsonStringFragment(oldThumbURL)
	jsonNewThumb := jsonStringFragment(newThumbURL)

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		type entityRow struct {
			ID       int64  `gorm:"column:id"`
			ShortURL string `gorm:"column:short_url"`
		}

		var articles []entityRow
		if err := tx.Raw(`
			UPDATE article
			SET
				content = replace(content, ?, ?),
				summary = replace(summary, ?, ?),
				lead_in = CASE WHEN lead_in IS NOT NULL THEN replace(lead_in, ?, ?) ELSE NULL END,
				cover = CASE WHEN cover IS NOT NULL THEN replace(cover, ?, ?) ELSE NULL END,
				ext_info = CASE WHEN ext_info IS NOT NULL THEN replace(replace(ext_info::text, ?, ?), ?, ?)::jsonb ELSE NULL END
			WHERE strpos(content, ?) > 0
			   OR strpos(summary, ?) > 0
			   OR strpos(COALESCE(lead_in, ''), ?) > 0
			   OR strpos(COALESCE(cover, ''), ?) > 0
			   OR strpos(COALESCE(ext_info::text, ''), ?) > 0
			   OR strpos(COALESCE(ext_info::text, ''), ?) > 0
			RETURNING id, short_url
		`,
			oldPublicURL, newPublicURL,
			oldPublicURL, newPublicURL,
			oldPublicURL, newPublicURL,
			oldPublicURL, newPublicURL,
			jsonOld, jsonNew, jsonOldThumb, jsonNewThumb,
			oldPublicURL, oldPublicURL, oldPublicURL, oldPublicURL, jsonOld, jsonOldThumb,
		).Scan(&articles).Error; err != nil {
			return err
		}
		for _, a := range articles {
			result.Articles = append(result.Articles, media.AffectedEntity{ID: a.ID, ShortURL: a.ShortURL})
		}

		var moments []entityRow
		if err := tx.Raw(`
			UPDATE moment
			SET
				content = replace(content, ?, ?),
				summary = replace(summary, ?, ?),
				img = CASE WHEN img IS NOT NULL THEN replace(img, ?, ?) ELSE NULL END,
				ext_info = CASE WHEN ext_info IS NOT NULL THEN replace(replace(ext_info::text, ?, ?), ?, ?)::jsonb ELSE NULL END
			WHERE strpos(content, ?) > 0
			   OR strpos(summary, ?) > 0
			   OR strpos(COALESCE(img, ''), ?) > 0
			   OR strpos(COALESCE(ext_info::text, ''), ?) > 0
			   OR strpos(COALESCE(ext_info::text, ''), ?) > 0
			RETURNING id, short_url
		`,
			oldPublicURL, newPublicURL,
			oldPublicURL, newPublicURL,
			oldPublicURL, newPublicURL,
			jsonOld, jsonNew, jsonOldThumb, jsonNewThumb,
			oldPublicURL, oldPublicURL, oldPublicURL, jsonOld, jsonOldThumb,
		).Scan(&moments).Error; err != nil {
			return err
		}
		for _, m := range moments {
			result.Moments = append(result.Moments, media.AffectedEntity{ID: m.ID, ShortURL: m.ShortURL})
		}

		var pages []entityRow
		if err := tx.Raw(`
			UPDATE page
			SET
				content = replace(content, ?, ?),
				ext_info = CASE WHEN ext_info IS NOT NULL THEN replace(replace(ext_info::text, ?, ?), ?, ?)::jsonb ELSE NULL END
			WHERE strpos(content, ?) > 0
			   OR strpos(COALESCE(ext_info::text, ''), ?) > 0
			   OR strpos(COALESCE(ext_info::text, ''), ?) > 0
			RETURNING id, short_url
		`,
			oldPublicURL, newPublicURL,
			jsonOld, jsonNew, jsonOldThumb, jsonNewThumb,
			oldPublicURL, jsonOld, jsonOldThumb,
		).Scan(&pages).Error; err != nil {
			return err
		}
		for _, p := range pages {
			result.Pages = append(result.Pages, media.AffectedEntity{ID: p.ID, ShortURL: p.ShortURL})
		}

		thinkingRes := tx.Exec(`
			UPDATE thinking
			SET content = replace(content, ?, ?)
			WHERE strpos(content, ?) > 0
		`, oldPublicURL, newPublicURL, oldPublicURL)
		if thinkingRes.Error != nil {
			return thinkingRes.Error
		}
		result.ThinkingCount = thinkingRes.RowsAffected

		albumSeen := make(map[int64]struct{})
		var albums []entityRow
		if err := tx.Raw(`
			UPDATE album
			SET cover = replace(cover, ?, ?)
			WHERE cover IS NOT NULL AND strpos(cover, ?) > 0
			RETURNING id, short_url
		`, oldPublicURL, newPublicURL, oldPublicURL).Scan(&albums).Error; err != nil {
			return err
		}
		for _, al := range albums {
			albumSeen[al.ID] = struct{}{}
			result.Albums = append(result.Albums, media.AffectedEntity{ID: al.ID, ShortURL: al.ShortURL})
		}

		var photoAlbumIDs []*int64
		if err := tx.Raw(`
			UPDATE photo
			SET url = replace(url, ?, ?)
			WHERE strpos(url, ?) > 0
			RETURNING album_id
		`, oldPublicURL, newPublicURL, oldPublicURL).Scan(&photoAlbumIDs).Error; err != nil {
			return err
		}
		result.PhotoCount = int64(len(photoAlbumIDs))

		var extraAlbumIDs []int64
		for _, aid := range photoAlbumIDs {
			if aid == nil || *aid <= 0 {
				continue
			}
			if _, ok := albumSeen[*aid]; ok {
				continue
			}
			albumSeen[*aid] = struct{}{}
			extraAlbumIDs = append(extraAlbumIDs, *aid)
		}
		if len(extraAlbumIDs) > 0 {
			var extraAlbums []entityRow
			if err := tx.Raw(`SELECT id, short_url FROM album WHERE id IN ?`, extraAlbumIDs).Scan(&extraAlbums).Error; err != nil {
				return err
			}
			for _, al := range extraAlbums {
				result.Albums = append(result.Albums, media.AffectedEntity{ID: al.ID, ShortURL: al.ShortURL})
			}
		}

		userRes := tx.Exec(`
			UPDATE app_user
			SET avatar = replace(avatar, ?, ?)
			WHERE strpos(COALESCE(avatar, ''), ?) > 0
		`, oldPublicURL, newPublicURL, oldPublicURL)
		if userRes.Error != nil {
			return userRes.Error
		}
		result.UserCount = userRes.RowsAffected

		cfgRes := tx.Exec(`
			UPDATE sys_config
			SET value = replace(value, ?, ?)
			WHERE strpos(value, ?) > 0
		`, oldPublicURL, newPublicURL, oldPublicURL)
		if cfgRes.Error != nil {
			return cfgRes.Error
		}
		result.SysConfigCount = cfgRes.RowsAffected

		flRes := tx.Exec(`
			UPDATE friend_link
			SET logo = replace(logo, ?, ?)
			WHERE strpos(COALESCE(logo, ''), ?) > 0
		`, oldPublicURL, newPublicURL, oldPublicURL)
		if flRes.Error != nil {
			return flRes.Error
		}
		result.FriendLinkCount = flRes.RowsAffected

		result.TotalUpdated = int64(len(result.Articles)) +
			int64(len(result.Moments)) +
			int64(len(result.Pages)) +
			int64(len(albums)) +
			result.PhotoCount +
			result.ThinkingCount +
			result.UserCount +
			result.SysConfigCount +
			result.FriendLinkCount
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func jsonStringFragment(s string) string {
	raw, err := json.Marshal(s)
	if err != nil || len(raw) < 2 {
		return s
	}
	return string(raw[1 : len(raw)-1])
}

// CollectReferencedUploadPaths 单次聚合扫描全站业务表中所有 /uploads/... 引用路径。
func (r *UploadFileRepository) CollectReferencedUploadPaths(ctx context.Context) ([]string, error) {
	const query = `
		WITH sources AS (
			SELECT COALESCE(content, '') || ' ' || COALESCE(summary, '') || ' ' || COALESCE(lead_in, '') || ' ' || COALESCE(cover, '') || ' ' || COALESCE(ext_info::text, '') AS txt
			FROM article WHERE deleted_at IS NULL
			UNION ALL
			SELECT COALESCE(content, '') || ' ' || COALESCE(summary, '') || ' ' || COALESCE(img, '') || ' ' || COALESCE(ext_info::text, '') AS txt
			FROM moment WHERE deleted_at IS NULL
			UNION ALL
			SELECT COALESCE(content, '') || ' ' || COALESCE(ext_info::text, '') AS txt
			FROM page WHERE deleted_at IS NULL
			UNION ALL
			SELECT COALESCE(content, '') AS txt
			FROM thinking
			UNION ALL
			SELECT COALESCE(cover, '') AS txt
			FROM album WHERE deleted_at IS NULL
			UNION ALL
			SELECT COALESCE(url, '') AS txt
			FROM photo WHERE deleted_at IS NULL
			UNION ALL
			SELECT COALESCE(avatar, '') AS txt
			FROM app_user WHERE deleted_at IS NULL
			UNION ALL
			SELECT COALESCE(value, '') AS txt
			FROM sys_config
			UNION ALL
			SELECT COALESCE(logo, '') AS txt
			FROM friend_link WHERE deleted_at IS NULL
			UNION ALL
			SELECT COALESCE(logo, '') AS txt
			FROM friend_link_applications
			UNION ALL
			SELECT COALESCE(url, '') || ' ' || COALESCE(icon, '') AS txt
			FROM nav_menu WHERE deleted_at IS NULL
			UNION ALL
			SELECT COALESCE(links::text, '') AS txt
			FROM footer_section
			UNION ALL
			SELECT COALESCE(content, '') AS txt
			FROM global_notification
			UNION ALL
			SELECT COALESCE(content, '') || ' ' || COALESCE(avatar, '') AS txt
			FROM comment WHERE deleted_at IS NULL
		),
		matches AS (
			SELECT (regexp_matches(txt, '/uploads/[^[:space:]"''()<>\\]+', 'g'))[1] AS matched_path
			FROM sources
			WHERE strpos(txt, '/uploads/') > 0
		)
		SELECT DISTINCT matched_path FROM matches
	`
	var paths []string
	if err := r.db.WithContext(ctx).Raw(query).Scan(&paths).Error; err != nil {
		return nil, err
	}
	return paths, nil
}

// ListContentExtInfoRecords 读取所有未软删除的文章、手记、自定义页面用于图片元信息补全。
func (r *UploadFileRepository) ListContentExtInfoRecords(ctx context.Context) ([]media.ContentExtInfoRecord, error) {
	type row struct {
		Kind       string `gorm:"column:kind"`
		ID         int64  `gorm:"column:id"`
		Title      string `gorm:"column:title"`
		ShortURL   string `gorm:"column:short_url"`
		Content    string `gorm:"column:content"`
		ExtraImage string `gorm:"column:extra_image"`
		ExtInfo    []byte `gorm:"column:ext_info"`
	}

	const query = `
		SELECT 'article' AS kind, id, title, short_url, content, COALESCE(cover, '') AS extra_image, ext_info
		FROM article WHERE deleted_at IS NULL
		UNION ALL
		SELECT 'moment' AS kind, id, title, short_url, content, COALESCE(img, '') AS extra_image, ext_info
		FROM moment WHERE deleted_at IS NULL
		UNION ALL
		SELECT 'page' AS kind, id, title, short_url, content, '' AS extra_image, ext_info
		FROM page WHERE deleted_at IS NULL
		ORDER BY kind ASC, id DESC
	`
	var rows []row
	if err := r.db.WithContext(ctx).Raw(query).Scan(&rows).Error; err != nil {
		return nil, err
	}
	records := make([]media.ContentExtInfoRecord, len(rows))
	for i, item := range rows {
		records[i] = media.ContentExtInfoRecord{
			Kind:       item.Kind,
			ID:         item.ID,
			Title:      item.Title,
			ShortURL:   item.ShortURL,
			Content:    item.Content,
			ExtraImage: item.ExtraImage,
			ExtInfo:    item.ExtInfo,
		}
	}
	return records, nil
}

// UpdateContentExtInfo 回写单条文章/手记/页面的 ext_info 字段。
func (r *UploadFileRepository) UpdateContentExtInfo(ctx context.Context, kind string, id int64, extInfo []byte) error {
	switch kind {
	case "article":
		return r.db.WithContext(ctx).Model(&model.Article{}).Where("id = ?", id).Update("ext_info", extInfo).Error
	case "moment":
		return r.db.WithContext(ctx).Model(&model.Moment{}).Where("id = ?", id).Update("ext_info", extInfo).Error
	case "page":
		return r.db.WithContext(ctx).Model(&model.Page{}).Where("id = ?", id).Update("ext_info", extInfo).Error
	default:
		return errors.New("unsupported content kind: " + kind)
	}
}

func (r *UploadFileRepository) ListAll(ctx context.Context) ([]media.UploadFile, error) {
	var records []model.UploadFile
	if err := r.db.WithContext(ctx).
		Order("id ASC").
		Find(&records).Error; err != nil {
		return nil, err
	}

	files := make([]media.UploadFile, len(records))
	for i, rec := range records {
		files[i] = mapUploadFileToDomain(rec)
	}
	return files, nil
}

func (r *UploadFileRepository) DeleteByID(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&model.UploadFile{}, id).Error
}

func mapUploadFileToDomain(rec model.UploadFile) media.UploadFile {
	return media.UploadFile{
		ID:        rec.ID,
		Name:      rec.Name,
		Path:      rec.Path,
		Type:      rec.Type,
		Size:      rec.Size,
		Hash:      rec.Hash,
		CreatedAt: rec.CreatedAt,
	}
}

func mapUploadFileToModel(file *media.UploadFile) model.UploadFile {
	return model.UploadFile{
		ID:   file.ID,
		Name: file.Name,
		Path: file.Path,
		Type: file.Type,
		Size: file.Size,
		Hash: file.Hash,
	}
}

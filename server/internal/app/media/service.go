package media

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"log"
	"math"
	"mime/multipart"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/disintegration/imaging"
	"github.com/redis/go-redis/v9"
	goexif "github.com/rwcarlsen/goexif/exif"

	appEvent "github.com/grtsinry43/grtblog-v2/server/internal/app/event"
	"github.com/grtsinry43/grtblog-v2/server/internal/domain/media"
)

type Service struct {
	repo                 media.Repository
	uploadDir            string
	events               appEvent.Bus
	gate                 *MutationGate
	refReplacer          media.ReferenceReplacer
	orphanScanner        media.OrphanScanner
	extInfoStore         media.ContentExtInfoStore
	onReferencesReplaced func(ctx context.Context, res *media.ReferenceReplaceResult)
	previewCache         *compressPreviewCache
	processSem           chan struct{}
	disablePacing        bool
	redisClient          *redis.Client
	redisPrefix          string
	jobsOnce             sync.Once
	jobs                 *MediaJobManager
	processingMu         sync.RWMutex
	processingIDs        map[int64]struct{}
}

func (s *Service) SetRedis(client *redis.Client, prefix string) {
	s.redisClient = client
	s.redisPrefix = prefix
}

func (s *Service) SetReferenceReplacer(replacer media.ReferenceReplacer) {
	s.refReplacer = replacer
}

func (s *Service) SetOrphanScanner(scanner media.OrphanScanner) {
	s.orphanScanner = scanner
}

func (s *Service) SetContentExtInfoStore(store media.ContentExtInfoStore) {
	s.extInfoStore = store
}

func (s *Service) SetReferencesReplacedHook(hook func(ctx context.Context, res *media.ReferenceReplaceResult)) {
	s.onReferencesReplaced = hook
}

func NewService(repo media.Repository, uploadDir string, events appEvent.Bus, gates ...*MutationGate) *Service {
	trimmed := strings.TrimSpace(uploadDir)
	if trimmed == "" {
		trimmed = filepath.Join("storage", "uploads")
	}
	if events == nil {
		events = appEvent.NopBus{}
	}
	var gate *MutationGate
	if len(gates) > 0 {
		gate = gates[0]
	}
	svc := &Service{
		repo:          repo,
		uploadDir:     trimmed,
		events:        events,
		gate:          gate,
		previewCache:  newCompressPreviewCache(),
		processSem:    make(chan struct{}, 1),
		processingIDs: make(map[int64]struct{}),
	}
	return svc
}

const (
	mediaMinItemCooldown = 500 * time.Millisecond
	mediaMaxItemCooldown = 3 * time.Second
)

func (s *Service) acquireProcessSlot(ctx context.Context) (func(), error) {
	if s.processSem == nil {
		return func() {}, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case s.processSem <- struct{}{}:
		return func() { <-s.processSem }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func computeItemCooldown(elapsed time.Duration) time.Duration {
	if elapsed < 0 {
		elapsed = 0
	}
	d := time.Duration(float64(elapsed) * 0.6)
	if d < mediaMinItemCooldown {
		return mediaMinItemCooldown
	}
	if d > mediaMaxItemCooldown {
		return mediaMaxItemCooldown
	}
	return d
}

// paceAfterHeavyWork 在每张重图片处理后主动释放大缓冲并让出 CPU，避免小 VPS 持续满载或 OOM。
func (s *Service) paceAfterHeavyWork(ctx context.Context, elapsed time.Duration, releaseMem bool) error {
	if releaseMem && !s.disablePacing {
		runtime.GC()
		debug.FreeOSMemory()
	}
	if s.disablePacing {
		if ctx != nil {
			return ctx.Err()
		}
		return nil
	}
	wait := computeItemCooldown(elapsed)
	if ctx == nil {
		time.Sleep(wait)
		return nil
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (s *Service) jobManager() *MediaJobManager {
	s.jobsOnce.Do(func() {
		s.jobs = newMediaJobManager(s)
	})
	return s.jobs
}

func (s *Service) markProcessing(id int64) func() {
	if id <= 0 {
		return func() {}
	}
	s.processingMu.Lock()
	if s.processingIDs == nil {
		s.processingIDs = make(map[int64]struct{})
	}
	s.processingIDs[id] = struct{}{}
	s.processingMu.Unlock()
	return func() {
		s.processingMu.Lock()
		delete(s.processingIDs, id)
		s.processingMu.Unlock()
	}
}

func (s *Service) IsProcessing(id int64) bool {
	if id <= 0 {
		return false
	}
	s.processingMu.RLock()
	_, ok := s.processingIDs[id]
	s.processingMu.RUnlock()
	return ok
}

const thumbnailMaxWidth = 1200
const thumbnailDir = "thumbnails"
const thumbnailQuality = 82

// FileStatusInfo 描述单条上传资源的磁盘存在性、缩略图与处理状态（纯客观事实，不做主观压缩判定）。
type FileStatusInfo struct {
	DiskExists         bool
	HasThumbnail       bool
	ThumbnailURL       string
	IsWebP             bool
	Compressible       bool
	Processing         bool
	OptimizationStatus string // ready | missing_thumbnail | missing_file
}

// ImageMeta 图片元信息，上传图片时自动提取。
type ImageMeta struct {
	Width         int    `json:"width,omitempty"`
	Height        int    `json:"height,omitempty"`
	DominantColor string `json:"dominantColor,omitempty"` // hex, e.g. "#a3b2c1"
}

type UploadResult struct {
	File         media.UploadFile
	Created      bool
	ThumbnailURL string     // 缩略图公开路径（仅 picture 类型）
	ImageMeta    *ImageMeta // 图片元信息（仅 picture 类型）
}

type SyncResult struct {
	Scanned           int `json:"scanned"`
	Indexed           int `json:"indexed"`
	Created           int `json:"created"`
	Updated           int `json:"updated"`
	Deleted           int `json:"deleted"`
	SkippedDuplicates int `json:"skippedDuplicates"`
}

type CompressResult struct {
	File               media.UploadFile
	ThumbnailURL       string
	OriginalSize       int64
	CompressedSize     int64
	SavedBytes         int64
	OriginalWidth      int
	OriginalHeight     int
	CompressedWidth    int
	CompressedHeight   int
	Quality            int
	Lossless           bool
	ReachedTarget      bool
	PSNR               float64
	SSIM               float64
	Skipped            bool
	SkipReason         string
	PathChanged        bool
	OldPublicURL       string
	NewPublicURL       string
	ReplacedReferences int64
}

type CompressPreviewResult struct {
	PreviewToken     string
	File             media.UploadFile
	OriginalSize     int64
	CompressedSize   int64
	SavedBytes       int64
	OriginalWidth    int
	OriginalHeight   int
	CompressedWidth  int
	CompressedHeight int
	Quality          int
	Lossless         bool
	ReachedTarget    bool
	PSNR             float64
	SSIM             float64
	Format           string
	ContentType      string
	Skipped          bool
	SkipReason       string
}

type SyncStreamEvent struct {
	Phase      string                    `json:"phase"`
	Action     string                    `json:"action,omitempty"`
	Current    int                       `json:"current"`
	Total      int                       `json:"total"`
	FileID     int64                     `json:"fileId,omitempty"`
	Name       string                    `json:"name,omitempty"`
	Path       string                    `json:"path,omitempty"`
	Message    string                    `json:"message,omitempty"`
	Index      *SyncResult               `json:"index,omitempty"`
	Thumbnails *BackfillThumbnailsResult `json:"thumbnails,omitempty"`
}

type BackfillThumbnailsResult struct {
	Total     int `json:"total"`
	Generated int `json:"generated"`
	Skipped   int `json:"skipped"`
	Failed    int `json:"failed"`
}

type OrphanScanResult struct {
	TotalUploads int                `json:"totalUploads"`
	OrphanCount  int                `json:"orphanCount"`
	TotalBytes   int64              `json:"totalBytes"`
	Items        []media.UploadFile `json:"items"`
}

type ExtInfoBackfillSummary struct {
	TotalContents   int `json:"totalContents"`
	UpdatedContents int `json:"updatedContents"`
	SkippedContents int `json:"skippedContents"`
	FailedContents  int `json:"failedContents"`
	EnrichedImages  int `json:"enrichedImages"`
}

type ExtInfoBackfillEvent struct {
	Phase   string                  `json:"phase"`            // "scanning" | "processing" | "done" | "error"
	Action  string                  `json:"action,omitempty"` // "updated" | "skipped" | "failed" | "done"
	Kind    string                  `json:"kind,omitempty"`   // "article" | "moment" | "page"
	ID      int64                   `json:"id,omitempty"`
	Title   string                  `json:"title,omitempty"`
	Current int                     `json:"current"`
	Total   int                     `json:"total"`
	Message string                  `json:"message,omitempty"`
	Summary *ExtInfoBackfillSummary `json:"summary,omitempty"`
}

type indexedDiskFile struct {
	Name string
	Path string
	Type string
	Size int64
	Hash string
}

func (s *Service) Upload(ctx context.Context, file *multipart.FileHeader, fileType string) (*UploadResult, error) {
	unlock := s.beginMutation()
	defer unlock()

	if file == nil {
		return nil, errors.New("file is required")
	}

	dir, err := dirForType(fileType)
	if err != nil {
		return nil, err
	}

	hash, err := hashFile(file)
	if err != nil {
		return nil, err
	}

	existing, err := s.repo.FindByHash(ctx, hash)
	if err != nil && !errors.Is(err, media.ErrUploadFileNotFound) {
		return nil, err
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	filename := s.buildFilename(dir, ext)
	storedPath := "/" + dir + "/" + filename
	diskPath := s.diskPathFromStored(storedPath)

	if existing != nil {
		existingDisk := s.diskPathFromStored(existing.Path)
		if fileExists(existingDisk) {
			thumbURL, meta := s.processImage(existingDisk, existing.Path, dir == "pictures", false)
			return &UploadResult{File: *existing, Created: false, ThumbnailURL: thumbURL, ImageMeta: meta}, nil
		}
		if err := s.saveFile(file, diskPath); err != nil {
			return nil, err
		}
		if existing.Path != storedPath {
			if err := s.repo.UpdatePath(ctx, existing.ID, storedPath); err != nil {
				return nil, err
			}
			existing.Path = storedPath
		}
		thumbURL, meta := s.processImage(diskPath, storedPath, dir == "pictures", false)
		return &UploadResult{File: *existing, Created: false, ThumbnailURL: thumbURL, ImageMeta: meta}, nil
	}

	if err := s.saveFile(file, diskPath); err != nil {
		return nil, err
	}

	record := &media.UploadFile{
		Name: file.Filename,
		Path: storedPath,
		Type: strings.ToLower(strings.TrimSpace(fileType)),
		Size: file.Size,
		Hash: hash,
	}
	if err := s.repo.Create(ctx, record); err != nil {
		return nil, err
	}
	_ = s.events.Publish(ctx, appEvent.Generic{
		EventName: "media.uploaded",
		At:        time.Now(),
		Payload: map[string]any{
			"ID":   record.ID,
			"Name": record.Name,
			"Path": record.Path,
			"Type": record.Type,
			"Size": record.Size,
		},
	})
	thumbURL, meta := s.processImage(diskPath, storedPath, dir == "pictures", false)
	return &UploadResult{File: *record, Created: true, ThumbnailURL: thumbURL, ImageMeta: meta}, nil
}

type ListResult struct {
	Items []media.UploadFile
	Total int64
	Page  int
	Size  int
}

func (s *Service) List(ctx context.Context, page int, size int) (*ListResult, error) {
	return s.ListWithFilter(ctx, media.ListFilter{}, page, size)
}

func (s *Service) ListWithFilter(ctx context.Context, filter media.ListFilter, page int, size int) (*ListResult, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}
	if size > 100 {
		size = 100
	}

	statusFilter := strings.ToLower(strings.TrimSpace(filter.Status))
	if statusFilter == "" || statusFilter == "all" {
		offset := (page - 1) * size
		items, total, err := s.repo.ListWithFilter(ctx, filter, offset, size)
		if err != nil {
			return nil, err
		}
		return &ListResult{
			Items: items,
			Total: total,
			Page:  page,
			Size:  size,
		}, nil
	}

	// 按优化状态筛选涉及磁盘存在性与缩略图状态，在服务层统一过滤并排序后分页。
	allFiles, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	typeFilter := strings.ToLower(strings.TrimSpace(filter.Type))
	matched := make([]media.UploadFile, 0, len(allFiles))
	for _, f := range allFiles {
		if (typeFilter == "picture" || typeFilter == "file") && strings.ToLower(strings.TrimSpace(f.Type)) != typeFilter {
			continue
		}
		if filter.MinSize > 0 && f.Size < filter.MinSize {
			continue
		}
		st := s.InspectFileStatus(f)
		if st.OptimizationStatus != statusFilter {
			continue
		}
		matched = append(matched, f)
	}

	sortBySize := strings.EqualFold(strings.TrimSpace(filter.SortBy), "size")
	sortAsc := strings.EqualFold(strings.TrimSpace(filter.SortOrder), "asc")
	slices.SortFunc(matched, func(a, b media.UploadFile) int {
		var cmp int
		if sortBySize {
			switch {
			case a.Size < b.Size:
				cmp = -1
			case a.Size > b.Size:
				cmp = 1
			}
		} else {
			switch {
			case a.CreatedAt.Before(b.CreatedAt):
				cmp = -1
			case a.CreatedAt.After(b.CreatedAt):
				cmp = 1
			}
		}
		if cmp == 0 {
			if a.ID > b.ID {
				return -1
			}
			if a.ID < b.ID {
				return 1
			}
			return 0
		}
		if sortAsc {
			return cmp
		}
		return -cmp
	})

	total := int64(len(matched))
	offset := (page - 1) * size
	if offset >= len(matched) {
		return &ListResult{Items: []media.UploadFile{}, Total: total, Page: page, Size: size}, nil
	}
	end := offset + size
	if end > len(matched) {
		end = len(matched)
	}
	return &ListResult{
		Items: matched[offset:end],
		Total: total,
		Page:  page,
		Size:  size,
	}, nil
}

// InspectFileStatus 评估单条上传资源的客观磁盘完整性、缩略图状态与处理状态。
func (s *Service) InspectFileStatus(file media.UploadFile) FileStatusInfo {
	diskPath := s.diskPathFromStored(file.Path)
	diskExists := fileExists(diskPath)
	thumbURL := s.ThumbnailURLFor("/uploads" + file.Path)
	isPicture := strings.EqualFold(strings.TrimSpace(file.Type), "picture")
	isWebP := strings.EqualFold(filepath.Ext(file.Path), ".webp")
	compressible := isPicture && !isUnsupportedCompressExt(file.Path)
	needsThumb := isPicture && isDecodableImageExt(file.Path)
	processing := s.IsProcessing(file.ID)

	status := "ready"
	switch {
	case !diskExists:
		status = "missing_file"
	case needsThumb && thumbURL == "":
		status = "missing_thumbnail"
	default:
		status = "ready"
	}

	return FileStatusInfo{
		DiskExists:         diskExists,
		HasThumbnail:       thumbURL != "",
		ThumbnailURL:       thumbURL,
		IsWebP:             isWebP,
		Compressible:       compressible,
		Processing:         processing,
		OptimizationStatus: status,
	}
}

func (s *Service) SyncIndex(ctx context.Context) (*SyncResult, error) {
	unlock := s.beginMutation()
	defer unlock()

	existing, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, err
	}

	diskFiles, scanned, skippedDuplicates, err := s.scanUploadFiles()
	if err != nil {
		return nil, err
	}

	result := &SyncResult{
		Scanned:           scanned,
		Indexed:           len(diskFiles),
		SkippedDuplicates: skippedDuplicates,
	}

	existingByPath := make(map[string]*media.UploadFile, len(existing))
	existingByHash := make(map[string]*media.UploadFile, len(existing))
	for i := range existing {
		file := &existing[i]
		existingByPath[file.Path] = file
		if strings.TrimSpace(file.Hash) != "" {
			existingByHash[file.Hash] = file
		}
	}

	usedIDs := make(map[int64]struct{}, len(diskFiles))
	for _, diskFile := range diskFiles {
		pathRecord := existingByPath[diskFile.Path]
		hashRecord := existingByHash[diskFile.Hash]

		target := resolveSyncTarget(pathRecord, hashRecord)
		if target == nil {
			record := &media.UploadFile{
				Name: diskFile.Name,
				Path: diskFile.Path,
				Type: diskFile.Type,
				Size: diskFile.Size,
				Hash: diskFile.Hash,
			}
			if err := s.repo.Create(ctx, record); err != nil {
				return nil, err
			}
			result.Created++
			usedIDs[record.ID] = struct{}{}
			existingByPath[record.Path] = record
			existingByHash[record.Hash] = record
			continue
		}

		usedIDs[target.ID] = struct{}{}
		if !needsSyncUpdate(*target, diskFile) {
			continue
		}

		originalPath := target.Path
		originalHash := target.Hash
		target.Name = diskFile.Name
		target.Path = diskFile.Path
		target.Type = diskFile.Type
		target.Size = diskFile.Size
		target.Hash = diskFile.Hash
		if err := s.repo.Update(ctx, target); err != nil {
			return nil, err
		}
		result.Updated++
		if originalPath != target.Path {
			delete(existingByPath, originalPath)
		}
		existingByPath[target.Path] = target
		if strings.TrimSpace(originalHash) != "" && originalHash != target.Hash {
			delete(existingByHash, originalHash)
		}
		existingByHash[target.Hash] = target
	}

	for i := range existing {
		file := &existing[i]
		if _, ok := usedIDs[file.ID]; ok {
			continue
		}
		if err := s.repo.DeleteByID(ctx, file.ID); err != nil {
			return nil, err
		}
		result.Deleted++
	}

	return result, nil
}

func (s *Service) Rename(ctx context.Context, id int64, name string) (*media.UploadFile, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, errors.New("name is required")
	}
	file, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if file.Name == trimmed {
		return file, nil
	}
	if err := s.repo.UpdateName(ctx, id, trimmed); err != nil {
		return nil, err
	}
	file.Name = trimmed
	return file, nil
}

func (s *Service) Delete(ctx context.Context, id int64) (*media.UploadFile, error) {
	unlock := s.beginMutation()
	defer unlock()

	file, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	diskPath := s.diskPathFromStored(file.Path)
	if err := removeFile(diskPath); err != nil {
		return nil, err
	}
	_ = s.removeThumbnail(file.Path)
	if err := s.repo.DeleteByID(ctx, id); err != nil {
		return nil, err
	}
	_ = s.events.Publish(ctx, appEvent.Generic{
		EventName: "media.deleted",
		At:        time.Now(),
		Payload: map[string]any{
			"ID":   file.ID,
			"Name": file.Name,
			"Path": file.Path,
			"Type": file.Type,
			"Size": file.Size,
		},
	})
	return file, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*media.UploadFile, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) ResolveDiskPath(storedPath string) (string, error) {
	diskPath := s.diskPathFromStored(storedPath)
	if diskPath == "" {
		return "", errors.New("empty stored path")
	}
	return diskPath, nil
}

// PreviewCompress 执行图片试压预览（不修改磁盘和数据库），缓存结果字节并返回画质对比指标。
func (s *Service) PreviewCompress(ctx context.Context, id int64, targetSizeKB int64, convertToWebP bool) (*CompressPreviewResult, error) {
	if targetSizeKB <= 0 {
		return nil, media.ErrInvalidTargetSize
	}

	file, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if strings.ToLower(strings.TrimSpace(file.Type)) != "picture" {
		return nil, media.ErrNotImage
	}
	if isUnsupportedCompressExt(file.Path) {
		return nil, media.ErrUnsupportedImageFormat
	}

	diskPath := s.diskPathFromStored(file.Path)
	info, err := os.Stat(diskPath)
	if err != nil {
		return nil, err
	}
	originalSize := info.Size()

	releaseSlot, err := s.acquireProcessSlot(ctx)
	if err != nil {
		return nil, err
	}
	encoded, err := compressImageFileCtx(ctx, diskPath, CompressOptions{
		TargetSizeBytes:       targetSizeKB * 1024,
		ConvertToWebP:         convertToWebP,
		ComputeQualityMetrics: true,
	})
	releaseSlot()
	if err != nil {
		return nil, err
	}

	if encoded.Skipped {
		return &CompressPreviewResult{
			File:             *file,
			OriginalSize:     originalSize,
			CompressedSize:   originalSize,
			SavedBytes:       0,
			OriginalWidth:    encoded.OriginalWidth,
			OriginalHeight:   encoded.OriginalHeight,
			CompressedWidth:  encoded.Width,
			CompressedHeight: encoded.Height,
			Skipped:          true,
			SkipReason:       encoded.SkipReason,
		}, nil
	}

	if s.previewCache == nil {
		s.previewCache = newCompressPreviewCache()
	}
	token := s.previewCache.Put(&compressPreviewEntry{
		FileID:        file.ID,
		OriginalHash:  file.Hash,
		OriginalSize:  originalSize,
		TargetSizeKB:  targetSizeKB,
		ConvertToWebP: convertToWebP,
		Encoded:       encoded,
	})

	compressedSize := int64(len(encoded.Data))
	return &CompressPreviewResult{
		PreviewToken:     token,
		File:             *file,
		OriginalSize:     originalSize,
		CompressedSize:   compressedSize,
		SavedBytes:       originalSize - compressedSize,
		OriginalWidth:    encoded.OriginalWidth,
		OriginalHeight:   encoded.OriginalHeight,
		CompressedWidth:  encoded.Width,
		CompressedHeight: encoded.Height,
		Quality:          encoded.Quality,
		Lossless:         encoded.Lossless,
		ReachedTarget:    encoded.ReachedTarget,
		PSNR:             encoded.PSNR,
		SSIM:             encoded.SSIM,
		Format:           encoded.Format,
		ContentType:      encoded.ContentType,
	}, nil
}

// GetCompressPreview 按 token 读取暂存的试压图片字节及 Content-Type。
func (s *Service) GetCompressPreview(token string) ([]byte, string, error) {
	if s.previewCache == nil || strings.TrimSpace(token) == "" {
		return nil, "", media.ErrUploadFileNotFound
	}
	entry, ok := s.previewCache.Get(strings.TrimSpace(token))
	if !ok || entry == nil || entry.Encoded == nil {
		return nil, "", media.ErrUploadFileNotFound
	}
	ct := entry.Encoded.ContentType
	if ct == "" {
		ct = contentTypeForFormat(entry.Encoded.Format)
	}
	return entry.Encoded.Data, ct, nil
}

// Compress 压缩单张图片并原地替换（默认转换为 WebP 并批量替换数据库引用，同时重建缩略图）。
func (s *Service) Compress(ctx context.Context, id int64, targetSizeKB int64, convertToWebP bool) (*CompressResult, error) {
	return s.CompressWithToken(ctx, id, targetSizeKB, convertToWebP, "")
}

// CompressWithToken 压缩替换图片；若传入有效的 previewToken 且原文件未变更，直接复用试压字节避免二次编码。
func (s *Service) CompressWithToken(ctx context.Context, id int64, targetSizeKB int64, convertToWebP bool, previewToken string) (*CompressResult, error) {
	return s.compressWithOptions(ctx, id, targetSizeKB, convertToWebP, previewToken, true)
}

func (s *Service) compressForBatch(ctx context.Context, id int64, targetSizeKB int64, convertToWebP bool) (*CompressResult, error) {
	return s.compressWithOptions(ctx, id, targetSizeKB, convertToWebP, "", false)
}

func (s *Service) compressWithOptions(ctx context.Context, id int64, targetSizeKB int64, convertToWebP bool, previewToken string, computeQuality bool) (*CompressResult, error) {
	if strings.TrimSpace(previewToken) == "" && targetSizeKB <= 0 {
		return nil, media.ErrInvalidTargetSize
	}

	unlock := s.beginMutation()
	defer unlock()

	doneProcessing := s.markProcessing(id)
	defer doneProcessing()

	file, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if strings.ToLower(strings.TrimSpace(file.Type)) != "picture" {
		return nil, media.ErrNotImage
	}
	if isUnsupportedCompressExt(file.Path) {
		return nil, media.ErrUnsupportedImageFormat
	}

	oldStoredPath := file.Path
	oldPublicURL := "/uploads" + oldStoredPath
	oldDiskPath := s.diskPathFromStored(oldStoredPath)
	info, err := os.Stat(oldDiskPath)
	if err != nil {
		return nil, err
	}
	originalSize := info.Size()

	var encoded *encodedImageResult
	if trimmedToken := strings.TrimSpace(previewToken); trimmedToken != "" && s.previewCache != nil {
		if entry, ok := s.previewCache.Take(trimmedToken); ok && entry != nil && entry.FileID == file.ID && entry.OriginalHash == file.Hash && entry.Encoded != nil {
			encoded = entry.Encoded
		}
	}

	if encoded == nil {
		if targetSizeKB <= 0 {
			return nil, media.ErrInvalidTargetSize
		}
		releaseSlot, slotErr := s.acquireProcessSlot(ctx)
		if slotErr != nil {
			return nil, slotErr
		}
		encoded, err = compressImageFileCtx(ctx, oldDiskPath, CompressOptions{
			TargetSizeBytes:       targetSizeKB * 1024,
			ConvertToWebP:         convertToWebP,
			ComputeQualityMetrics: computeQuality,
		})
		releaseSlot()
		if err != nil {
			return nil, err
		}
	}

	if encoded.Skipped {
		thumbURL, _ := s.processImage(oldDiskPath, oldStoredPath, true, false)
		return &CompressResult{
			File:             *file,
			ThumbnailURL:     thumbURL,
			OriginalSize:     originalSize,
			CompressedSize:   originalSize,
			SavedBytes:       0,
			OriginalWidth:    encoded.OriginalWidth,
			OriginalHeight:   encoded.OriginalHeight,
			CompressedWidth:  encoded.Width,
			CompressedHeight: encoded.Height,
			Skipped:          true,
			SkipReason:       encoded.SkipReason,
			OldPublicURL:     oldPublicURL,
			NewPublicURL:     oldPublicURL,
		}, nil
	}

	sum := sha256.Sum256(encoded.Data)
	newHash := hex.EncodeToString(sum[:])

	// 若压缩结果与其他已存在记录哈希一致，复用该记录并同步迁移引用，避免命中 hash 唯一约束。
	if dup, err := s.repo.FindByHash(ctx, newHash); err == nil && dup != nil && dup.ID != file.ID {
		dupDisk := s.diskPathFromStored(dup.Path)
		if fileExists(dupDisk) {
			newPublicURL := "/uploads" + dup.Path
			var replacedRefs int64
			if oldPublicURL != newPublicURL && s.refReplacer != nil {
				repRes, repErr := s.refReplacer.ReplaceURLReferences(ctx, oldPublicURL, newPublicURL)
				if repErr != nil {
					return nil, fmt.Errorf("替换数据库引用失败: %w", repErr)
				}
				replacedRefs = repRes.TotalUpdated
				if s.onReferencesReplaced != nil && repRes.TotalUpdated > 0 {
					s.onReferencesReplaced(ctx, repRes)
				}
			}
			_ = removeFile(oldDiskPath)
			_ = s.removeThumbnail(oldStoredPath)
			_ = s.repo.DeleteByID(ctx, file.ID)
			thumbURL, _ := s.processImage(dupDisk, dup.Path, true, false)
			return &CompressResult{
				File:               *dup,
				ThumbnailURL:       thumbURL,
				OriginalSize:       originalSize,
				CompressedSize:     dup.Size,
				SavedBytes:         originalSize - dup.Size,
				OriginalWidth:      encoded.OriginalWidth,
				OriginalHeight:     encoded.OriginalHeight,
				CompressedWidth:    encoded.Width,
				CompressedHeight:   encoded.Height,
				Quality:            encoded.Quality,
				Lossless:           encoded.Lossless,
				ReachedTarget:      encoded.ReachedTarget,
				PSNR:               encoded.PSNR,
				SSIM:               encoded.SSIM,
				PathChanged:        oldStoredPath != dup.Path,
				OldPublicURL:       oldPublicURL,
				NewPublicURL:       newPublicURL,
				ReplacedReferences: replacedRefs,
			}, nil
		}
	}

	newStoredPath := oldStoredPath
	newName := file.Name
	if encoded.Format == "webp" && !strings.EqualFold(filepath.Ext(oldStoredPath), ".webp") {
		newStoredPath = s.buildUniqueWebPStoredPath(oldStoredPath)
		newName = replaceNameExt(file.Name, ".webp")
	}

	pathChanged := newStoredPath != oldStoredPath
	newPublicURL := "/uploads" + newStoredPath
	newDiskPath := s.diskPathFromStored(newStoredPath)

	var backupOriginal []byte
	if !pathChanged {
		backupOriginal, _ = os.ReadFile(oldDiskPath)
	}

	if err := writeFileAtomic(newDiskPath, encoded.Data); err != nil {
		return nil, fmt.Errorf("写入压缩文件失败: %w", err)
	}

	updated := *file
	updated.Name = newName
	updated.Path = newStoredPath
	updated.Size = int64(len(encoded.Data))
	updated.Hash = newHash

	if err := s.repo.Update(ctx, &updated); err != nil {
		if pathChanged {
			_ = removeFile(newDiskPath)
		} else if len(backupOriginal) > 0 {
			_ = writeFileAtomic(oldDiskPath, backupOriginal)
		}
		return nil, fmt.Errorf("更新文件记录失败: %w", err)
	}

	var replacedRefs int64
	if pathChanged && s.refReplacer != nil {
		repRes, repErr := s.refReplacer.ReplaceURLReferences(ctx, oldPublicURL, newPublicURL)
		if repErr != nil {
			// 回滚文件记录与磁盘新文件
			_ = s.repo.Update(ctx, file)
			_ = removeFile(newDiskPath)
			return nil, fmt.Errorf("批量替换数据库引用失败: %w", repErr)
		}
		replacedRefs = repRes.TotalUpdated
		if s.onReferencesReplaced != nil && repRes.TotalUpdated > 0 {
			s.onReferencesReplaced(ctx, repRes)
		}
	}

	if pathChanged {
		_ = removeFile(oldDiskPath)
		_ = s.removeThumbnail(oldStoredPath)
	}

	thumbURL, _ := s.processImage(newDiskPath, newStoredPath, true, true)
	savedBytes := originalSize - updated.Size

	_ = s.events.Publish(ctx, appEvent.Generic{
		EventName: "media.compressed",
		At:        time.Now(),
		Payload: map[string]any{
			"ID":                 updated.ID,
			"OldPath":            oldStoredPath,
			"NewPath":            newStoredPath,
			"OriginalSize":       originalSize,
			"CompressedSize":     updated.Size,
			"SavedBytes":         savedBytes,
			"Lossless":           encoded.Lossless,
			"ReplacedReferences": replacedRefs,
		},
	})

	return &CompressResult{
		File:               updated,
		ThumbnailURL:       thumbURL,
		OriginalSize:       originalSize,
		CompressedSize:     updated.Size,
		SavedBytes:         savedBytes,
		OriginalWidth:      encoded.OriginalWidth,
		OriginalHeight:     encoded.OriginalHeight,
		CompressedWidth:    encoded.Width,
		CompressedHeight:   encoded.Height,
		Quality:            encoded.Quality,
		Lossless:           encoded.Lossless,
		ReachedTarget:      encoded.ReachedTarget,
		PSNR:               encoded.PSNR,
		SSIM:               encoded.SSIM,
		PathChanged:        pathChanged,
		OldPublicURL:       oldPublicURL,
		NewPublicURL:       newPublicURL,
		ReplacedReferences: replacedRefs,
	}, nil
}

// SyncAndOptimizeStream 统一执行「同步磁盘索引 + 补全缺失缩略图」，逐条回调进度事件。
func (s *Service) SyncAndOptimizeStream(ctx context.Context, emit func(SyncStreamEvent) error) error {
	unlock := s.beginMutation()
	defer unlock()

	send := func(ev SyncStreamEvent) error {
		if emit == nil {
			return nil
		}
		return emit(ev)
	}

	if err := send(SyncStreamEvent{
		Phase:   "index",
		Action:  "scanning",
		Message: "正在扫描上传目录并校验文件哈希...",
	}); err != nil {
		return err
	}

	existing, err := s.repo.ListAll(ctx)
	if err != nil {
		return err
	}
	diskFiles, scanned, skippedDuplicates, err := s.scanUploadFiles()
	if err != nil {
		return err
	}

	indexResult := &SyncResult{
		Scanned:           scanned,
		Indexed:           len(diskFiles),
		SkippedDuplicates: skippedDuplicates,
	}

	existingByPath := make(map[string]*media.UploadFile, len(existing))
	existingByHash := make(map[string]*media.UploadFile, len(existing))
	for i := range existing {
		file := &existing[i]
		existingByPath[file.Path] = file
		if strings.TrimSpace(file.Hash) != "" {
			existingByHash[file.Hash] = file
		}
	}

	totalDisk := len(diskFiles)
	usedIDs := make(map[int64]struct{}, totalDisk)
	for i, diskFile := range diskFiles {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		pathRecord := existingByPath[diskFile.Path]
		hashRecord := existingByHash[diskFile.Hash]
		target := resolveSyncTarget(pathRecord, hashRecord)

		var action string
		var fileID int64
		if target == nil {
			record := &media.UploadFile{
				Name: diskFile.Name,
				Path: diskFile.Path,
				Type: diskFile.Type,
				Size: diskFile.Size,
				Hash: diskFile.Hash,
			}
			if err := s.repo.Create(ctx, record); err != nil {
				return err
			}
			indexResult.Created++
			usedIDs[record.ID] = struct{}{}
			existingByPath[record.Path] = record
			existingByHash[record.Hash] = record
			action = "created"
			fileID = record.ID
		} else {
			usedIDs[target.ID] = struct{}{}
			fileID = target.ID
			if !needsSyncUpdate(*target, diskFile) {
				action = "unchanged"
			} else {
				originalPath := target.Path
				originalHash := target.Hash
				target.Name = diskFile.Name
				target.Path = diskFile.Path
				target.Type = diskFile.Type
				target.Size = diskFile.Size
				target.Hash = diskFile.Hash
				if err := s.repo.Update(ctx, target); err != nil {
					return err
				}
				indexResult.Updated++
				if originalPath != target.Path {
					delete(existingByPath, originalPath)
				}
				existingByPath[target.Path] = target
				if strings.TrimSpace(originalHash) != "" && originalHash != target.Hash {
					delete(existingByHash, originalHash)
				}
				existingByHash[target.Hash] = target
				action = "updated"
			}
		}

		// 变更项每条都推送，未变更项节流推送以免万级文件刷屏
		if action != "unchanged" || i == 0 || i == totalDisk-1 || (i+1)%10 == 0 {
			if err := send(SyncStreamEvent{
				Phase:   "index",
				Action:  action,
				Current: i + 1,
				Total:   totalDisk,
				FileID:  fileID,
				Name:    diskFile.Name,
				Path:    diskFile.Path,
			}); err != nil {
				return err
			}
		}
	}

	for i := range existing {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		file := &existing[i]
		if _, ok := usedIDs[file.ID]; ok {
			continue
		}
		if err := s.repo.DeleteByID(ctx, file.ID); err != nil {
			return err
		}
		indexResult.Deleted++
		if err := send(SyncStreamEvent{
			Phase:   "index",
			Action:  "deleted",
			Current: totalDisk,
			Total:   totalDisk,
			FileID:  file.ID,
			Name:    file.Name,
			Path:    file.Path,
			Message: "磁盘已不存在，已清理索引",
		}); err != nil {
			return err
		}
	}

	// 阶段 2：为所有缺失缩略图的图片补全缩略图
	allAfterSync, err := s.repo.ListAll(ctx)
	if err != nil {
		return err
	}
	pictures := make([]media.UploadFile, 0, len(allAfterSync))
	for _, f := range allAfterSync {
		if strings.EqualFold(strings.TrimSpace(f.Type), "picture") {
			pictures = append(pictures, f)
		}
	}

	thumbResult := &BackfillThumbnailsResult{
		Total: len(pictures),
	}
	totalPics := len(pictures)

	for i, pic := range pictures {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !isDecodableImageExt(pic.Path) || s.ThumbnailURLFor("/uploads"+pic.Path) != "" {
			thumbResult.Skipped++
			if i == totalPics-1 || (i+1)%15 == 0 {
				if err := send(SyncStreamEvent{
					Phase:   "thumbnail",
					Action:  "skipped",
					Current: i + 1,
					Total:   totalPics,
					FileID:  pic.ID,
					Name:    pic.Name,
					Path:    pic.Path,
				}); err != nil {
					return err
				}
			}
			continue
		}

		donePic := s.markProcessing(pic.ID)
		_ = send(SyncStreamEvent{
			Phase:   "thumbnail",
			Action:  "processing",
			Current: i + 1,
			Total:   totalPics,
			FileID:  pic.ID,
			Name:    pic.Name,
			Path:    pic.Path,
			Message: "正在生成缩略图",
		})

		diskPath := s.diskPathFromStored(pic.Path)
		var action string
		var msg string
		var genElapsed time.Duration
		generated := false
		if !fileExists(diskPath) {
			thumbResult.Failed++
			action = "failed"
			msg = "磁盘原图缺失"
		} else {
			releaseSlot, slotErr := s.acquireProcessSlot(ctx)
			if slotErr != nil {
				donePic()
				return slotErr
			}
			started := time.Now()
			thumbURL, _ := s.processImage(diskPath, pic.Path, true, false)
			genElapsed = time.Since(started)
			releaseSlot()
			if thumbURL != "" {
				thumbResult.Generated++
				generated = true
				action = "generated"
				msg = "缩略图已生成"
			} else {
				thumbResult.Failed++
				action = "failed"
				msg = "解码或生成失败"
			}
		}
		donePic()

		if err := send(SyncStreamEvent{
			Phase:   "thumbnail",
			Action:  action,
			Current: i + 1,
			Total:   totalPics,
			FileID:  pic.ID,
			Name:    pic.Name,
			Path:    pic.Path,
			Message: msg,
		}); err != nil {
			return err
		}

		if generated {
			if err := s.paceAfterHeavyWork(ctx, genElapsed, thumbResult.Generated%3 == 0); err != nil {
				return err
			}
		}
	}

	return send(SyncStreamEvent{
		Phase:      "done",
		Action:     "done",
		Current:    totalPics,
		Total:      totalPics,
		Message:    "索引同步与缩略图补全已完成",
		Index:      indexResult,
		Thumbnails: thumbResult,
	})
}

// ScanOrphans 一次扫描全站引用路径并与 upload_file 做差集，返回未被引用的孤儿文件（按体积降序）。
func (s *Service) ScanOrphans(ctx context.Context) (*OrphanScanResult, error) {
	if s.orphanScanner == nil {
		return nil, errors.New("orphan scanner not configured")
	}

	allFiles, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	rawRefs, err := s.orphanScanner.CollectReferencedUploadPaths(ctx)
	if err != nil {
		return nil, err
	}

	referenced := make(map[string]struct{}, len(rawRefs)*2)
	for _, raw := range rawRefs {
		for _, candidate := range normalizeReferencedUploadPaths(raw) {
			referenced[candidate] = struct{}{}
		}
	}

	orphans := make([]media.UploadFile, 0)
	var totalBytes int64
	for _, file := range allFiles {
		if _, ok := referenced[file.Path]; ok {
			continue
		}
		orphans = append(orphans, file)
		totalBytes += file.Size
	}

	slices.SortFunc(orphans, func(a, b media.UploadFile) int {
		if a.Size > b.Size {
			return -1
		}
		if a.Size < b.Size {
			return 1
		}
		if a.ID > b.ID {
			return -1
		}
		if a.ID < b.ID {
			return 1
		}
		return 0
	})

	return &OrphanScanResult{
		TotalUploads: len(allFiles),
		OrphanCount:  len(orphans),
		TotalBytes:   totalBytes,
		Items:        orphans,
	}, nil
}

// BackfillContentExtInfoStream 流式遍历历史文章/手记/页面，为本站图片查漏补缺尺寸、主色调与缩略图路径，并触发 ISR。
func (s *Service) BackfillContentExtInfoStream(ctx context.Context, emit func(ExtInfoBackfillEvent) error) error {
	if s.extInfoStore == nil {
		return errors.New("content ext_info store not configured")
	}

	send := func(ev ExtInfoBackfillEvent) error {
		if emit == nil {
			return nil
		}
		return emit(ev)
	}

	if err := send(ExtInfoBackfillEvent{
		Phase:   "scanning",
		Message: "正在加载文章、手记与自定义页面列表...",
	}); err != nil {
		return err
	}

	records, err := s.extInfoStore.ListContentExtInfoRecords(ctx)
	if err != nil {
		return err
	}

	summary := &ExtInfoBackfillSummary{
		TotalContents: len(records),
	}
	affected := &media.ReferenceReplaceResult{}
	total := len(records)

	for i, rec := range records {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		releaseSlot, slotErr := s.acquireProcessSlot(ctx)
		if slotErr != nil {
			return slotErr
		}
		started := time.Now()
		nextExtInfo, changed, enriched := s.EnrichContentExtInfo(rec.Content, rec.ExtraImage, rec.ExtInfo, false)
		enrichElapsed := time.Since(started)
		releaseSlot()
		if !changed {
			summary.SkippedContents++
			if i == total-1 || (i+1)%10 == 0 {
				if err := send(ExtInfoBackfillEvent{
					Phase:   "processing",
					Action:  "skipped",
					Kind:    rec.Kind,
					ID:      rec.ID,
					Title:   rec.Title,
					Current: i + 1,
					Total:   total,
					Message: "图片优化信息已完整，跳过",
				}); err != nil {
					return err
				}
			}
			continue
		}

		if err := s.extInfoStore.UpdateContentExtInfo(ctx, rec.Kind, rec.ID, nextExtInfo); err != nil {
			summary.FailedContents++
			if err := send(ExtInfoBackfillEvent{
				Phase:   "processing",
				Action:  "failed",
				Kind:    rec.Kind,
				ID:      rec.ID,
				Title:   rec.Title,
				Current: i + 1,
				Total:   total,
				Message: "写入 ext_info 失败: " + err.Error(),
			}); err != nil {
				return err
			}
			continue
		}

		summary.UpdatedContents++
		summary.EnrichedImages += enriched
		switch rec.Kind {
		case "article":
			affected.Articles = append(affected.Articles, media.AffectedEntity{ID: rec.ID, ShortURL: rec.ShortURL})
		case "moment":
			affected.Moments = append(affected.Moments, media.AffectedEntity{ID: rec.ID, ShortURL: rec.ShortURL})
		case "page":
			affected.Pages = append(affected.Pages, media.AffectedEntity{ID: rec.ID, ShortURL: rec.ShortURL})
		}
		affected.TotalUpdated++

		if err := send(ExtInfoBackfillEvent{
			Phase:   "processing",
			Action:  "updated",
			Kind:    rec.Kind,
			ID:      rec.ID,
			Title:   rec.Title,
			Current: i + 1,
			Total:   total,
			Message: fmt.Sprintf("已补全 %d 张图片元信息", enriched),
		}); err != nil {
			return err
		}

		if err := s.paceAfterHeavyWork(ctx, enrichElapsed, summary.UpdatedContents%3 == 0); err != nil {
			return err
		}
	}

	if s.onReferencesReplaced != nil && affected.TotalUpdated > 0 {
		s.onReferencesReplaced(ctx, affected)
	}

	return send(ExtInfoBackfillEvent{
		Phase:   "done",
		Action:  "done",
		Current: total,
		Total:   total,
		Message: "历史内容图片优化信息补全完成",
		Summary: summary,
	})
}

// BackfillThumbnails 扫描所有图片记录，为磁盘缺少缩略图的历史图片补生成缩略图。
func (s *Service) BackfillThumbnails(ctx context.Context) (*BackfillThumbnailsResult, error) {
	unlock := s.beginMutation()
	defer unlock()

	files, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, err
	}

	res := &BackfillThumbnailsResult{}
	for _, file := range files {
		if strings.ToLower(strings.TrimSpace(file.Type)) != "picture" {
			continue
		}
		res.Total++

		if !isDecodableImageExt(file.Path) {
			res.Skipped++
			continue
		}
		if s.ThumbnailURLFor("/uploads"+file.Path) != "" {
			res.Skipped++
			continue
		}
		diskPath := s.diskPathFromStored(file.Path)
		if !fileExists(diskPath) {
			res.Failed++
			continue
		}
		thumbURL, _ := s.processImage(diskPath, file.Path, true, false)
		if thumbURL != "" {
			res.Generated++
		} else {
			res.Failed++
		}
	}
	return res, nil
}

func (s *Service) buildUniqueWebPStoredPath(oldStoredPath string) string {
	ext := filepath.Ext(oldStoredPath)
	base := strings.TrimSuffix(oldStoredPath, ext)
	candidate := base + ".webp"
	if !fileExists(s.diskPathFromStored(candidate)) {
		return candidate
	}
	for i := 0; i < 5; i++ {
		alt := base + "-" + randomHex(4) + ".webp"
		if !fileExists(s.diskPathFromStored(alt)) {
			return alt
		}
	}
	return base + "-" + randomHex(8) + ".webp"
}

func replaceNameExt(name string, newExt string) string {
	ext := filepath.Ext(name)
	if ext == "" {
		return name + newExt
	}
	return strings.TrimSuffix(name, ext) + newExt
}

func (s *Service) removeThumbnail(storedPath string) error {
	if strings.TrimSpace(storedPath) == "" {
		return nil
	}
	thumbStoredPath := "/" + thumbnailDir + storedPath
	thumbDiskPath := s.diskPathFromStored(thumbStoredPath)
	return removeFile(thumbDiskPath)
}

func writeFileAtomic(targetPath string, data []byte) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".upload-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, targetPath); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// processImage 为图片生成缩略图并提取元信息（尺寸 + 主色调）。
func (s *Service) processImage(diskPath string, storedPath string, isPicture bool, forceRebuild bool) (thumbURL string, meta *ImageMeta) {
	if !isPicture {
		return "", nil
	}

	src, _, err := decodeImageForProcessing(diskPath)
	if err != nil {
		log.Printf("[image] decode failed for %s: %v", diskPath, err)
		return "", nil
	}

	bounds := src.Bounds()
	meta = &ImageMeta{
		Width:         bounds.Dx(),
		Height:        bounds.Dy(),
		DominantColor: calcDominantColor(src),
	}

	// Generate thumbnail
	thumbStoredPath := "/" + thumbnailDir + storedPath
	thumbDiskPath := s.diskPathFromStored(thumbStoredPath)

	if forceRebuild || !fileExists(thumbDiskPath) {
		thumb := src
		if bounds.Dx() > thumbnailMaxWidth {
			thumb = imaging.Resize(src, thumbnailMaxWidth, 0, imaging.Lanczos)
		}
		thumbBytes, err := encodeJPEG(thumb, thumbnailQuality)
		if err != nil {
			log.Printf("[thumbnail] encode failed: %v", err)
			return "", meta
		}
		if err := writeFileAtomic(thumbDiskPath, thumbBytes); err != nil {
			log.Printf("[thumbnail] write failed: %v", err)
			return "", meta
		}
	}

	return "/uploads" + thumbStoredPath, meta
}

// calcDominantColor 采样缩小后取平均色。
func calcDominantColor(img image.Image) string {
	small := imaging.Resize(img, 32, 0, imaging.Box)
	bounds := small.Bounds()
	var r, g, b uint64
	var count uint64
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			cr, cg, cb, ca := small.At(x, y).RGBA()
			if ca < 0x1000 {
				continue
			}
			r += uint64(cr >> 8)
			g += uint64(cg >> 8)
			b += uint64(cb >> 8)
			count++
		}
	}
	if count == 0 {
		return ""
	}
	return fmt.Sprintf("#%02x%02x%02x", r/count, g/count, b/count)
}

// ThumbnailURLFor 根据原图公开 URL 返回对应缩略图的公开 URL。
// 如果缩略图不存在于磁盘，返回空字符串。
func (s *Service) ThumbnailURLFor(publicURL string) string {
	// publicURL = /uploads/pictures/2026-...
	const prefix = "/uploads"
	if !strings.HasPrefix(publicURL, prefix) {
		return ""
	}
	storedPath := strings.TrimPrefix(publicURL, prefix) // /pictures/2026-...
	thumbStoredPath := "/" + thumbnailDir + storedPath
	thumbDiskPath := s.diskPathFromStored(thumbStoredPath)
	if fileExists(thumbDiskPath) {
		return prefix + thumbStoredPath
	}
	return ""
}

// ExtractImageMetaFromURL 根据本站公开 URL 提取图片元信息（尺寸+主色调）并确保缩略图存在。
// 外链返回 nil。
func (s *Service) ExtractImageMetaFromURL(publicURL string) (thumbURL string, meta *ImageMeta) {
	thumbURL, meta, _ = s.ExtractPhotoMetadataFromURL(publicURL)
	return thumbURL, meta
}

// ExtractPhotoMetadataFromURL 根据本站公开 URL 提取图片元信息和 EXIF 摘要。
// 外链或不存在的本地文件返回空结果。
func (s *Service) ExtractPhotoMetadataFromURL(publicURL string) (thumbURL string, meta *ImageMeta, exifData map[string]any) {
	const prefix = "/uploads"
	if !strings.HasPrefix(publicURL, prefix) {
		return "", nil, nil
	}
	storedPath := strings.TrimPrefix(publicURL, prefix)
	diskPath := s.diskPathFromStored(storedPath)
	if !fileExists(diskPath) {
		return "", nil, nil
	}
	thumbURL, meta = s.processImage(diskPath, storedPath, true, false)
	exifData = extractExifSummary(diskPath)
	return thumbURL, meta, exifData
}

func resolveSyncTarget(pathRecord *media.UploadFile, hashRecord *media.UploadFile) *media.UploadFile {
	switch {
	case pathRecord != nil && hashRecord != nil:
		if pathRecord.ID == hashRecord.ID {
			return pathRecord
		}
		return hashRecord
	case pathRecord != nil:
		return pathRecord
	default:
		return hashRecord
	}
}

func needsSyncUpdate(record media.UploadFile, diskFile indexedDiskFile) bool {
	return record.Name != diskFile.Name ||
		record.Path != diskFile.Path ||
		record.Type != diskFile.Type ||
		record.Size != diskFile.Size ||
		record.Hash != diskFile.Hash
}

func (s *Service) scanUploadFiles() ([]indexedDiskFile, int, int, error) {
	root := filepath.Clean(s.uploadDir)
	candidatesByHash := make(map[string]indexedDiskFile)
	scanned := 0
	skippedDuplicates := 0

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if path == root {
				return nil
			}
			if s.shouldSkipSyncDir(path) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}

		scanned++
		hash, err := hashDiskPath(path)
		if err != nil {
			return err
		}
		if _, exists := candidatesByHash[hash]; exists {
			skippedDuplicates++
			return nil
		}

		relPath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}

		storedPath := "/" + filepath.ToSlash(relPath)
		candidatesByHash[hash] = indexedDiskFile{
			Name: filepath.Base(path),
			Path: storedPath,
			Type: detectIndexedFileType(storedPath),
			Size: info.Size(),
			Hash: hash,
		}
		return nil
	})
	if err != nil {
		return nil, 0, 0, err
	}

	candidates := make([]indexedDiskFile, 0, len(candidatesByHash))
	for _, file := range candidatesByHash {
		candidates = append(candidates, file)
	}
	slices.SortFunc(candidates, func(a, b indexedDiskFile) int {
		return strings.Compare(a.Path, b.Path)
	})
	return candidates, scanned, skippedDuplicates, nil
}

func (s *Service) shouldSkipSyncDir(path string) bool {
	root := filepath.Clean(s.uploadDir)
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	first := filepath.ToSlash(rel)
	if idx := strings.IndexByte(first, '/'); idx >= 0 {
		first = first[:idx]
	}
	return first == thumbnailDir
}

func detectIndexedFileType(storedPath string) string {
	clean := strings.ToLower(filepath.ToSlash(strings.TrimSpace(storedPath)))
	if strings.HasPrefix(clean, "/pictures/") {
		return "picture"
	}

	switch filepath.Ext(clean) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".svg", ".avif", ".heic", ".heif", ".tif", ".tiff":
		return "picture"
	default:
		return "file"
	}
}

func (s *Service) saveFile(file *multipart.FileHeader, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if fileExists(path) {
		return nil
	}
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

func (s *Service) diskPathFromStored(storedPath string) string {
	trimmed := strings.TrimSpace(storedPath)
	if trimmed == "" {
		return ""
	}
	clean := filepath.Clean(trimmed)
	clean = strings.TrimPrefix(clean, string(filepath.Separator))
	uploadDir := filepath.Clean(s.uploadDir)
	if strings.HasPrefix(clean, uploadDir+string(filepath.Separator)) || clean == uploadDir {
		return clean
	}
	return filepath.Join(uploadDir, clean)
}

func (s *Service) buildFilename(dir string, ext string) string {
	base := time.Now().Format("2006-01-02-15:04:05")
	ext = strings.TrimSpace(ext)
	if ext != "" && !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	for i := 0; i < 5; i++ {
		suffix := randomHex(2)
		filename := base + "-" + suffix + ext
		if !fileExists(filepath.Join(s.uploadDir, dir, filename)) {
			return filename
		}
	}
	suffix := randomHex(4)
	return base + "-" + suffix + ext
}

func randomHex(n int) string {
	if n <= 0 {
		return ""
	}
	byteLen := (n + 1) / 2
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err == nil {
		return hex.EncodeToString(buf)[:n]
	}
	fallback := hex.EncodeToString([]byte(time.Now().Format("150405.000")))
	if len(fallback) >= n {
		return fallback[:n]
	}
	return fallback
}

func dirForType(fileType string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(fileType)) {
	case "picture":
		return "pictures", nil
	case "file":
		return "files", nil
	default:
		return "", media.ErrInvalidUploadType
	}
}

func hashFile(file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, src); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func hashDiskPath(path string) (string, error) {
	src, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer src.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, src); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func extractExifSummary(diskPath string) map[string]any {
	file, err := os.Open(diskPath)
	if err != nil {
		return nil
	}
	defer file.Close()

	x, err := goexif.Decode(file)
	if err != nil {
		return nil
	}

	result := map[string]any{}
	if makeValue := exifString(x, goexif.Make); makeValue != "" {
		result["make"] = makeValue
	}
	if modelValue := exifString(x, goexif.Model); modelValue != "" {
		result["model"] = modelValue
	}
	if lensModel := exifString(x, goexif.LensModel); lensModel != "" {
		result["lensModel"] = lensModel
	}
	if focalLength := exifFocalLength(x); focalLength != "" {
		result["focalLength"] = focalLength
	}
	if fNumber := exifDecimal(x, goexif.FNumber, 2); fNumber != "" {
		result["fNumber"] = fNumber
	}
	if exposureTime := exifExposureTime(x); exposureTime != "" {
		result["exposureTime"] = exposureTime
	}
	if iso, ok := exifInt(x, goexif.ISOSpeedRatings); ok && iso > 0 {
		result["iso"] = iso
	}
	if dateTime, ok := exifDateTime(x); ok {
		result["dateTimeOriginal"] = dateTime
	}
	if lat, long, ok := exifLatLong(x); ok {
		result["gpsLatitude"] = lat
		result["gpsLongitude"] = long
	}
	if altitude, ok := exifAltitude(x); ok {
		result["gpsAltitude"] = altitude
	}
	if width, ok := exifInt(x, goexif.PixelXDimension); ok && width > 0 {
		result["imageWidth"] = width
	}
	if height, ok := exifInt(x, goexif.PixelYDimension); ok && height > 0 {
		result["imageHeight"] = height
	}
	if orientation, ok := exifInt(x, goexif.Orientation); ok && orientation > 0 {
		result["orientation"] = orientation
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func exifString(x *goexif.Exif, field goexif.FieldName) string {
	tag, err := x.Get(field)
	if err != nil {
		return ""
	}
	value, err := tag.StringVal()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(value)
}

func exifInt(x *goexif.Exif, field goexif.FieldName) (int, bool) {
	tag, err := x.Get(field)
	if err != nil {
		return 0, false
	}
	value, err := tag.Int(0)
	if err != nil {
		return 0, false
	}
	return value, true
}

func exifDecimal(x *goexif.Exif, field goexif.FieldName, precision int) string {
	tag, err := x.Get(field)
	if err != nil {
		return ""
	}
	value, ok := exifRat(tag)
	if !ok {
		return ""
	}
	return formatExifFloat(value, precision)
}

func exifFocalLength(x *goexif.Exif) string {
	tag, err := x.Get(goexif.FocalLength)
	if err != nil {
		return ""
	}
	value, ok := exifRat(tag)
	if !ok {
		return ""
	}
	return formatExifFloat(value, 2) + " mm"
}

func exifExposureTime(x *goexif.Exif) string {
	tag, err := x.Get(goexif.ExposureTime)
	if err != nil {
		return ""
	}
	num, den, err := tag.Rat2(0)
	if err != nil || den == 0 {
		return ""
	}
	if num > 0 && num < den {
		return fmt.Sprintf("%d/%d", num, den)
	}
	return formatExifFloat(float64(num)/float64(den), 4)
}

func exifDateTime(x *goexif.Exif) (string, bool) {
	tm, err := x.DateTime()
	if err != nil || tm.IsZero() {
		return "", false
	}
	return tm.Format("2006:01:02 15:04:05"), true
}

func exifLatLong(x *goexif.Exif) (float64, float64, bool) {
	lat, long, err := x.LatLong()
	if err != nil {
		return 0, 0, false
	}
	return lat, long, true
}

func exifAltitude(x *goexif.Exif) (float64, bool) {
	tag, err := x.Get(goexif.GPSAltitude)
	if err != nil {
		return 0, false
	}
	value, ok := exifRat(tag)
	if !ok {
		return 0, false
	}
	if ref, ok := exifInt(x, goexif.GPSAltitudeRef); ok && ref == 1 {
		value = -value
	}
	return value, true
}

func exifRat(tag interface {
	Rat2(i int) (num, den int64, err error)
}) (float64, bool) {
	num, den, err := tag.Rat2(0)
	if err != nil || den == 0 {
		return 0, false
	}
	return float64(num) / float64(den), true
}

func formatExifFloat(value float64, precision int) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return ""
	}
	if precision < 0 {
		precision = 0
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.*f", precision, value), "0"), ".")
}

func fileExists(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

func removeFile(path string) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

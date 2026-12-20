package contract

import (
	"time"

	"github.com/grtsinry43/grtblog-v2/server/internal/domain/media"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/response"
)

type UploadImageMeta struct {
	Width         int    `json:"width,omitempty"`
	Height        int    `json:"height,omitempty"`
	DominantColor string `json:"dominantColor,omitempty"`
}

type UploadFileResp struct {
	ID                 int64            `json:"id"`
	Name               string           `json:"name"`
	Path               string           `json:"path"`
	PublicURL          string           `json:"publicUrl"`
	ThumbnailURL       string           `json:"thumbnailUrl,omitempty"`
	ImageMeta          *UploadImageMeta `json:"imageMeta,omitempty"`
	Type               string           `json:"type"`
	Size               int64            `json:"size"`
	CreatedAt          time.Time        `json:"createdAt"`
	Duplicated         bool             `json:"duplicated"`
	DiskExists         bool             `json:"diskExists"`
	HasThumbnail       bool             `json:"hasThumbnail"`
	IsWebP             bool             `json:"isWebp"`
	Compressible       bool             `json:"compressible"`
	Processing         bool             `json:"processing"`
	OptimizationStatus string           `json:"optimizationStatus,omitempty"`
}

type UploadFileListResp struct {
	Items []UploadFileResp `json:"items"`
	Total int64            `json:"total"`
	Page  int              `json:"page"`
	Size  int              `json:"size"`
}

type UploadSyncResp struct {
	Scanned           int `json:"scanned"`
	Indexed           int `json:"indexed"`
	Created           int `json:"created"`
	Updated           int `json:"updated"`
	Deleted           int `json:"deleted"`
	SkippedDuplicates int `json:"skippedDuplicates"`
}

// UploadFileRespEnvelope 用于 swagger 展示。
type UploadFileRespEnvelope struct {
	Code   int            `json:"code"`
	BizErr string         `json:"bizErr"`
	Msg    string         `json:"msg"`
	Data   UploadFileResp `json:"data"`
	Meta   response.Meta  `json:"meta"`
}

// UploadFileListRespEnvelope 用于 swagger 展示。
type UploadFileListRespEnvelope struct {
	Code   int                `json:"code"`
	BizErr string             `json:"bizErr"`
	Msg    string             `json:"msg"`
	Data   UploadFileListResp `json:"data"`
	Meta   response.Meta      `json:"meta"`
}

type UploadSyncRespEnvelope struct {
	Code   int            `json:"code"`
	BizErr string         `json:"bizErr"`
	Msg    string         `json:"msg"`
	Data   UploadSyncResp `json:"data"`
	Meta   response.Meta  `json:"meta"`
}

type UploadRenameReq struct {
	Name string `json:"name"`
}

type UploadCompressReq struct {
	TargetSizeKB  int64  `json:"targetSizeKb"`
	ConvertToWebP *bool  `json:"convertToWebp,omitempty"`
	PreviewToken  string `json:"previewToken,omitempty"`
}

type UploadCompressResp struct {
	File               UploadFileResp `json:"file"`
	OriginalSize       int64          `json:"originalSize"`
	CompressedSize     int64          `json:"compressedSize"`
	SavedBytes         int64          `json:"savedBytes"`
	OriginalWidth      int            `json:"originalWidth,omitempty"`
	OriginalHeight     int            `json:"originalHeight,omitempty"`
	CompressedWidth    int            `json:"compressedWidth,omitempty"`
	CompressedHeight   int            `json:"compressedHeight,omitempty"`
	Quality            int            `json:"quality,omitempty"`
	Lossless           bool           `json:"lossless"`
	ReachedTarget      bool           `json:"reachedTarget"`
	PSNR               float64        `json:"psnr,omitempty"`
	SSIM               float64        `json:"ssim,omitempty"`
	Skipped            bool           `json:"skipped"`
	SkipReason         string         `json:"skipReason,omitempty"`
	PathChanged        bool           `json:"pathChanged"`
	OldPublicURL       string         `json:"oldPublicUrl"`
	NewPublicURL       string         `json:"newPublicUrl"`
	ReplacedReferences int64          `json:"replacedReferences"`
}

type UploadCompressPreviewResp struct {
	PreviewToken     string  `json:"previewToken,omitempty"`
	PreviewURL       string  `json:"previewUrl,omitempty"`
	OriginalURL      string  `json:"originalUrl"`
	OriginalSize     int64   `json:"originalSize"`
	CompressedSize   int64   `json:"compressedSize"`
	SavedBytes       int64   `json:"savedBytes"`
	OriginalWidth    int     `json:"originalWidth,omitempty"`
	OriginalHeight   int     `json:"originalHeight,omitempty"`
	CompressedWidth  int     `json:"compressedWidth,omitempty"`
	CompressedHeight int     `json:"compressedHeight,omitempty"`
	Quality          int     `json:"quality,omitempty"`
	Lossless         bool    `json:"lossless"`
	ReachedTarget    bool    `json:"reachedTarget"`
	PSNR             float64 `json:"psnr,omitempty"`
	SSIM             float64 `json:"ssim,omitempty"`
	Format           string  `json:"format,omitempty"`
	Skipped          bool    `json:"skipped"`
	SkipReason       string  `json:"skipReason,omitempty"`
}

type UploadCompressPreviewRespEnvelope struct {
	Code   int                       `json:"code"`
	BizErr string                    `json:"bizErr"`
	Msg    string                    `json:"msg"`
	Data   UploadCompressPreviewResp `json:"data"`
	Meta   response.Meta             `json:"meta"`
}

type UploadCompressRespEnvelope struct {
	Code   int                `json:"code"`
	BizErr string             `json:"bizErr"`
	Msg    string             `json:"msg"`
	Data   UploadCompressResp `json:"data"`
	Meta   response.Meta      `json:"meta"`
}

type UploadBackfillThumbnailsResp struct {
	Total     int `json:"total"`
	Generated int `json:"generated"`
	Skipped   int `json:"skipped"`
	Failed    int `json:"failed"`
}

type UploadBackfillThumbnailsRespEnvelope struct {
	Code   int                          `json:"code"`
	BizErr string                       `json:"bizErr"`
	Msg    string                       `json:"msg"`
	Data   UploadBackfillThumbnailsResp `json:"data"`
	Meta   response.Meta                `json:"meta"`
}

type UploadOrphanScanResp struct {
	TotalUploads int              `json:"totalUploads"`
	OrphanCount  int              `json:"orphanCount"`
	TotalBytes   int64            `json:"totalBytes"`
	Items        []UploadFileResp `json:"items"`
}

type UploadOrphanScanRespEnvelope struct {
	Code   int                  `json:"code"`
	BizErr string               `json:"bizErr"`
	Msg    string               `json:"msg"`
	Data   UploadOrphanScanResp `json:"data"`
	Meta   response.Meta        `json:"meta"`
}

type UploadCompressBatchJobReq struct {
	IDs           []int64 `json:"ids"`
	TargetSizeKB  int64   `json:"targetSizeKb"`
	ConvertToWebP *bool   `json:"convertToWebp,omitempty"`
}

type UploadJobRespEnvelope struct {
	Code   int           `json:"code"`
	BizErr string        `json:"bizErr"`
	Msg    string        `json:"msg"`
	Data   any           `json:"data"`
	Meta   response.Meta `json:"meta"`
}

type UploadJobListRespEnvelope struct {
	Code   int           `json:"code"`
	BizErr string        `json:"bizErr"`
	Msg    string        `json:"msg"`
	Data   []any         `json:"data"`
	Meta   response.Meta `json:"meta"`
}

func ToUploadFileResp(file media.UploadFile, duplicated bool, thumbnailURL string, imgMeta *UploadImageMeta) UploadFileResp {
	publicURL := ""
	if file.Path != "" {
		publicURL = "/uploads" + file.Path
	}
	return UploadFileResp{
		ID:           file.ID,
		Name:         file.Name,
		Path:         file.Path,
		PublicURL:    publicURL,
		ThumbnailURL: thumbnailURL,
		ImageMeta:    imgMeta,
		Type:         file.Type,
		Size:         file.Size,
		CreatedAt:    file.CreatedAt,
		Duplicated:   duplicated,
	}
}

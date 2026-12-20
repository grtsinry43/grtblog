package handler

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	mediaapp "github.com/grtsinry43/grtblog-v2/server/internal/app/media"
	"github.com/grtsinry43/grtblog-v2/server/internal/domain/media"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/contract"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/response"
)

type UploadHandler struct {
	svc *mediaapp.Service
}

func NewUploadHandler(svc *mediaapp.Service) *UploadHandler {
	return &UploadHandler{svc: svc}
}

// UploadFile godoc
// @Summary 上传文件
// @Tags Upload
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "文件"
// @Param type formData string true "上传类型: picture|file"
// @Success 200 {object} contract.UploadFileRespEnvelope
// @Security BearerAuth
// @Router /upload [post]
func (h *UploadHandler) UploadFile(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil || file == nil {
		return response.NewBizErrorWithMsg(response.ParamsError, "file 不能为空")
	}
	fileType := c.FormValue("type")
	if strings.TrimSpace(fileType) == "" {
		return response.NewBizErrorWithMsg(response.ParamsError, "type 不能为空")
	}

	result, err := h.svc.Upload(c.Context(), file, fileType)
	if err != nil {
		if errors.Is(err, media.ErrInvalidUploadType) {
			return response.NewBizErrorWithMsg(response.ParamsError, "type 仅支持 picture 或 file")
		}
		return response.NewBizErrorWithCause(response.ServerError, "文件上传失败", err)
	}

	var imgMeta *contract.UploadImageMeta
	if result.ImageMeta != nil {
		imgMeta = &contract.UploadImageMeta{
			Width:         result.ImageMeta.Width,
			Height:        result.ImageMeta.Height,
			DominantColor: result.ImageMeta.DominantColor,
		}
	}
	resp := contract.ToUploadFileResp(result.File, !result.Created, result.ThumbnailURL, imgMeta)
	msg := "上传成功"
	if !result.Created {
		msg = "文件已存在，返回已上传结果"
	}
	return response.SuccessWithMessage(c, resp, msg)
}

// ListUploads godoc
// @Summary 获取上传文件列表
// @Tags Upload
// @Produce json
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页数量" default(10)
// @Param type query string false "文件类型筛选: picture|file"
// @Param status query string false "资源状态筛选: all|ready|missing_thumbnail|missing_file"
// @Param minSize query int false "最小文件体积（字节）"
// @Param sortBy query string false "排序字段: created_at|size" default(created_at)
// @Param sortOrder query string false "排序方向: desc|asc" default(desc)
// @Success 200 {object} contract.UploadFileListRespEnvelope
// @Security BearerAuth
// @Router /uploads [get]
func (h *UploadHandler) ListUploads(c *fiber.Ctx) error {
	page := 1
	pageSize := 10
	if val, err := strconv.Atoi(c.Query("page", "1")); err == nil && val > 0 {
		page = val
	}
	if val, err := strconv.Atoi(c.Query("pageSize", "10")); err == nil && val > 0 && val <= 100 {
		pageSize = val
	}

	var minSize int64
	if rawMin := strings.TrimSpace(c.Query("minSize")); rawMin != "" {
		if parsed, err := strconv.ParseInt(rawMin, 10, 64); err == nil && parsed > 0 {
			minSize = parsed
		}
	}

	filter := media.ListFilter{
		Type:      strings.TrimSpace(c.Query("type")),
		Status:    strings.TrimSpace(c.Query("status")),
		MinSize:   minSize,
		SortBy:    strings.TrimSpace(c.Query("sortBy")),
		SortOrder: strings.TrimSpace(c.Query("sortOrder")),
	}

	result, err := h.svc.ListWithFilter(c.Context(), filter, page, pageSize)
	if err != nil {
		return response.NewBizErrorWithCause(response.ServerError, "获取文件列表失败", err)
	}

	items := make([]contract.UploadFileResp, len(result.Items))
	for i, file := range result.Items {
		items[i] = h.toUploadFileRespWithStatus(file, false, nil)
	}

	resp := contract.UploadFileListResp{
		Items: items,
		Total: result.Total,
		Page:  result.Page,
		Size:  result.Size,
	}
	return response.Success(c, resp)
}

func (h *UploadHandler) toUploadFileRespWithStatus(file media.UploadFile, duplicated bool, imgMeta *contract.UploadImageMeta) contract.UploadFileResp {
	st := h.svc.InspectFileStatus(file)
	item := contract.ToUploadFileResp(file, duplicated, st.ThumbnailURL, imgMeta)
	item.DiskExists = st.DiskExists
	item.HasThumbnail = st.HasThumbnail
	item.IsWebP = st.IsWebP
	item.Compressible = st.Compressible
	item.Processing = st.Processing
	item.OptimizationStatus = st.OptimizationStatus
	return item
}

// SyncUploads godoc
// @Summary 同步磁盘文件到上传索引
// @Tags Upload
// @Produce json
// @Success 200 {object} contract.UploadSyncRespEnvelope
// @Security BearerAuth
// @Router /uploads/sync [post]
func (h *UploadHandler) SyncUploads(c *fiber.Ctx) error {
	result, err := h.svc.SyncIndex(c.Context())
	if err != nil {
		return response.NewBizErrorWithCause(response.ServerError, "同步文件索引失败", err)
	}

	resp := contract.UploadSyncResp{
		Scanned:           result.Scanned,
		Indexed:           result.Indexed,
		Created:           result.Created,
		Updated:           result.Updated,
		Deleted:           result.Deleted,
		SkippedDuplicates: result.SkippedDuplicates,
	}
	return response.SuccessWithMessage(c, resp, "文件索引同步完成")
}

// RenameUpload godoc
// @Summary 修改上传文件名
// @Tags Upload
// @Accept json
// @Produce json
// @Param id path int true "文件ID"
// @Param request body contract.UploadRenameReq true "新文件名"
// @Success 200 {object} contract.UploadFileRespEnvelope
// @Security BearerAuth
// @Router /upload/{id} [put]
func (h *UploadHandler) RenameUpload(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return response.NewBizErrorWithMsg(response.ParamsError, "无效的文件ID")
	}

	var req contract.UploadRenameReq
	if err := c.BodyParser(&req); err != nil {
		return response.NewBizErrorWithCause(response.ParamsError, "请求体解析失败", err)
	}
	if strings.TrimSpace(req.Name) == "" {
		return response.NewBizErrorWithMsg(response.ParamsError, "文件名不能为空")
	}

	updated, err := h.svc.Rename(c.Context(), id, req.Name)
	if err != nil {
		if errors.Is(err, media.ErrUploadFileNotFound) {
			return response.NewBizErrorWithMsg(response.NotFound, "文件不存在")
		}
		return response.NewBizErrorWithCause(response.ParamsError, "文件重命名失败", err)
	}

	thumbURL := h.svc.ThumbnailURLFor("/uploads" + updated.Path)
	return response.SuccessWithMessage(c, contract.ToUploadFileResp(*updated, false, thumbURL, nil), "文件名已更新")
}

// DeleteUpload godoc
// @Summary 删除上传文件
// @Tags Upload
// @Produce json
// @Param id path int true "文件ID"
// @Success 200 {object} any
// @Security BearerAuth
// @Router /upload/{id} [delete]
func (h *UploadHandler) DeleteUpload(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return response.NewBizErrorWithMsg(response.ParamsError, "无效的文件ID")
	}

	_, err = h.svc.Delete(c.Context(), id)
	if err != nil {
		if errors.Is(err, media.ErrUploadFileNotFound) {
			return response.NewBizErrorWithMsg(response.NotFound, "文件不存在")
		}
		return response.NewBizErrorWithCause(response.ServerError, "删除文件失败", err)
	}

	return response.SuccessWithMessage[any](c, nil, "文件已删除")
}

// DownloadUpload godoc
// @Summary 下载上传文件
// @Tags Upload
// @Produce application/octet-stream
// @Param id path int true "文件ID"
// @Success 200 {file} any
// @Security BearerAuth
// @Router /upload/{id}/download [get]
func (h *UploadHandler) DownloadUpload(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return response.NewBizErrorWithMsg(response.ParamsError, "无效的文件ID")
	}

	file, err := h.svc.GetByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, media.ErrUploadFileNotFound) {
			return response.NewBizErrorWithMsg(response.NotFound, "文件不存在")
		}
		return response.NewBizErrorWithCause(response.ServerError, "获取文件失败", err)
	}

	diskPath, err := h.svc.ResolveDiskPath(file.Path)
	if err != nil {
		return response.NewBizErrorWithCause(response.ServerError, "文件路径解析失败", err)
	}
	if _, err := os.Stat(diskPath); err != nil {
		if os.IsNotExist(err) {
			return response.NewBizErrorWithMsg(response.NotFound, "文件不存在")
		}
		return response.NewBizErrorWithCause(response.ServerError, "读取文件失败", err)
	}

	return c.Download(diskPath, file.Name)
}

// CompressUpload godoc
// @Summary 压缩上传图片并替换原图
// @Tags Upload
// @Accept json
// @Produce json
// @Param id path int true "文件ID"
// @Param request body contract.UploadCompressReq true "压缩参数"
// @Success 200 {object} contract.UploadCompressRespEnvelope
// @Security BearerAuth
// @Router /upload/{id}/compress [post]
func (h *UploadHandler) CompressUpload(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return response.NewBizErrorWithMsg(response.ParamsError, "无效的文件ID")
	}

	var req contract.UploadCompressReq
	if err := c.BodyParser(&req); err != nil {
		return response.NewBizErrorWithCause(response.ParamsError, "请求体解析失败", err)
	}
	if req.TargetSizeKB <= 0 && strings.TrimSpace(req.PreviewToken) == "" {
		return response.NewBizErrorWithMsg(response.ParamsError, "目标大小（KB）必须大于 0")
	}
	convertToWebP := true
	if req.ConvertToWebP != nil {
		convertToWebP = *req.ConvertToWebP
	}

	result, err := h.svc.CompressWithToken(c.Context(), id, req.TargetSizeKB, convertToWebP, req.PreviewToken)
	if err != nil {
		switch {
		case errors.Is(err, media.ErrUploadFileNotFound):
			return response.NewBizErrorWithMsg(response.NotFound, "文件不存在")
		case errors.Is(err, media.ErrNotImage),
			errors.Is(err, media.ErrUnsupportedImageFormat),
			errors.Is(err, media.ErrInvalidTargetSize):
			return response.NewBizErrorWithMsg(response.ParamsError, err.Error())
		case os.IsNotExist(err):
			return response.NewBizErrorWithMsg(response.NotFound, "磁盘原文件不存在")
		default:
			return response.NewBizErrorWithCause(response.ServerError, "图片压缩失败", err)
		}
	}

	resp := contract.UploadCompressResp{
		File:               h.toUploadFileRespWithStatus(result.File, false, nil),
		OriginalSize:       result.OriginalSize,
		CompressedSize:     result.CompressedSize,
		SavedBytes:         result.SavedBytes,
		OriginalWidth:      result.OriginalWidth,
		OriginalHeight:     result.OriginalHeight,
		CompressedWidth:    result.CompressedWidth,
		CompressedHeight:   result.CompressedHeight,
		Quality:            result.Quality,
		Lossless:           result.Lossless,
		ReachedTarget:      result.ReachedTarget,
		PSNR:               result.PSNR,
		SSIM:               result.SSIM,
		Skipped:            result.Skipped,
		SkipReason:         result.SkipReason,
		PathChanged:        result.PathChanged,
		OldPublicURL:       result.OldPublicURL,
		NewPublicURL:       result.NewPublicURL,
		ReplacedReferences: result.ReplacedReferences,
	}
	msg := "图片压缩完成"
	if result.Skipped {
		msg = result.SkipReason
	}
	return response.SuccessWithMessage(c, resp, msg)
}

// PreviewCompressUpload godoc
// @Summary 试压预览图片（不替换原图，返回画质对比指标与预览 token）
// @Tags Upload
// @Accept json
// @Produce json
// @Param id path int true "文件ID"
// @Param request body contract.UploadCompressReq true "压缩参数"
// @Success 200 {object} contract.UploadCompressPreviewRespEnvelope
// @Security BearerAuth
// @Router /upload/{id}/compress/preview [post]
func (h *UploadHandler) PreviewCompressUpload(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return response.NewBizErrorWithMsg(response.ParamsError, "无效的文件ID")
	}

	var req contract.UploadCompressReq
	if err := c.BodyParser(&req); err != nil {
		return response.NewBizErrorWithCause(response.ParamsError, "请求体解析失败", err)
	}
	if req.TargetSizeKB <= 0 {
		return response.NewBizErrorWithMsg(response.ParamsError, "目标大小（KB）必须大于 0")
	}
	convertToWebP := true
	if req.ConvertToWebP != nil {
		convertToWebP = *req.ConvertToWebP
	}

	result, err := h.svc.PreviewCompress(c.Context(), id, req.TargetSizeKB, convertToWebP)
	if err != nil {
		switch {
		case errors.Is(err, media.ErrUploadFileNotFound):
			return response.NewBizErrorWithMsg(response.NotFound, "文件不存在")
		case errors.Is(err, media.ErrNotImage),
			errors.Is(err, media.ErrUnsupportedImageFormat),
			errors.Is(err, media.ErrInvalidTargetSize):
			return response.NewBizErrorWithMsg(response.ParamsError, err.Error())
		case os.IsNotExist(err):
			return response.NewBizErrorWithMsg(response.NotFound, "磁盘原文件不存在")
		default:
			return response.NewBizErrorWithCause(response.ServerError, "生成压缩预览失败", err)
		}
	}

	previewURL := ""
	if result.PreviewToken != "" {
		previewURL = "/upload/compress-preview/" + result.PreviewToken
	}
	resp := contract.UploadCompressPreviewResp{
		PreviewToken:     result.PreviewToken,
		PreviewURL:       previewURL,
		OriginalURL:      "/uploads" + result.File.Path,
		OriginalSize:     result.OriginalSize,
		CompressedSize:   result.CompressedSize,
		SavedBytes:       result.SavedBytes,
		OriginalWidth:    result.OriginalWidth,
		OriginalHeight:   result.OriginalHeight,
		CompressedWidth:  result.CompressedWidth,
		CompressedHeight: result.CompressedHeight,
		Quality:          result.Quality,
		Lossless:         result.Lossless,
		ReachedTarget:    result.ReachedTarget,
		PSNR:             result.PSNR,
		SSIM:             result.SSIM,
		Format:           result.Format,
		Skipped:          result.Skipped,
		SkipReason:       result.SkipReason,
	}
	msg := "试压预览已生成"
	if result.Skipped {
		msg = result.SkipReason
	}
	return response.SuccessWithMessage(c, resp, msg)
}

// GetCompressPreviewImage godoc
// @Summary 获取试压预览图片二进制内容
// @Tags Upload
// @Produce image/webp
// @Param token path string true "预览 Token"
// @Success 200 {file} any
// @Security BearerAuth
// @Router /upload/compress-preview/{token} [get]
func (h *UploadHandler) GetCompressPreviewImage(c *fiber.Ctx) error {
	token := strings.TrimSpace(c.Params("token"))
	data, contentType, err := h.svc.GetCompressPreview(token)
	if err != nil {
		return response.NewBizErrorWithMsg(response.NotFound, "预览图已过期或不存在，请重新试压")
	}
	c.Set("Content-Type", contentType)
	c.Set("Cache-Control", "no-store")
	return c.Send(data)
}

// StartCompressBatchJob godoc
// @Summary 提交批量图片后台低负载压缩任务
// @Tags Upload
// @Accept json
// @Produce json
// @Param request body contract.UploadCompressBatchJobReq true "批量压缩参数"
// @Success 200 {object} contract.UploadJobRespEnvelope
// @Security BearerAuth
// @Router /uploads/jobs/compress [post]
func (h *UploadHandler) StartCompressBatchJob(c *fiber.Ctx) error {
	var req contract.UploadCompressBatchJobReq
	if err := c.BodyParser(&req); err != nil {
		return response.NewBizErrorWithCause(response.ParamsError, "请求体解析失败", err)
	}
	if req.TargetSizeKB <= 0 {
		return response.NewBizErrorWithMsg(response.ParamsError, "目标大小（KB）必须大于 0")
	}
	if len(req.IDs) == 0 {
		return response.NewBizErrorWithMsg(response.ParamsError, "请至少选择一张待压缩图片")
	}
	convertToWebP := true
	if req.ConvertToWebP != nil {
		convertToWebP = *req.ConvertToWebP
	}

	job, err := h.svc.StartCompressBatchJob(c.Context(), req.IDs, req.TargetSizeKB, convertToWebP)
	if err != nil {
		return response.NewBizErrorWithCause(response.ParamsError, err.Error(), err)
	}
	return response.SuccessWithMessage(c, job, "批量压缩任务已加入后台队列")
}

// StartSyncJob godoc
// @Summary 提交后台同步磁盘索引与补全缩略图任务
// @Tags Upload
// @Produce json
// @Success 200 {object} contract.UploadJobRespEnvelope
// @Security BearerAuth
// @Router /uploads/jobs/sync [post]
func (h *UploadHandler) StartSyncJob(c *fiber.Ctx) error {
	job := h.svc.StartSyncJob()
	return response.SuccessWithMessage(c, job, "同步与缩略图补全任务已加入后台队列")
}

// StartExtInfoBackfillJob godoc
// @Summary 提交后台补全历史内容图片优化信息任务
// @Tags Upload
// @Produce json
// @Success 200 {object} contract.UploadJobRespEnvelope
// @Security BearerAuth
// @Router /uploads/jobs/ext-info-backfill [post]
func (h *UploadHandler) StartExtInfoBackfillJob(c *fiber.Ctx) error {
	job, err := h.svc.StartExtInfoBackfillJob()
	if err != nil {
		return response.NewBizErrorWithCause(response.ServerError, err.Error(), err)
	}
	return response.SuccessWithMessage(c, job, "历史图片优化信息补全任务已加入后台队列")
}

// ListUploadJobs godoc
// @Summary 获取当前活跃及近期资源管理后台任务列表
// @Tags Upload
// @Produce json
// @Success 200 {object} contract.UploadJobListRespEnvelope
// @Security BearerAuth
// @Router /uploads/jobs [get]
func (h *UploadHandler) ListUploadJobs(c *fiber.Ctx) error {
	return response.Success(c, h.svc.ListJobs())
}

// GetUploadJob godoc
// @Summary 轮询单个资源管理后台任务状态与明细
// @Tags Upload
// @Produce json
// @Param id path string true "任务 ID"
// @Success 200 {object} contract.UploadJobRespEnvelope
// @Security BearerAuth
// @Router /uploads/jobs/{id} [get]
func (h *UploadHandler) GetUploadJob(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	job, ok := h.svc.GetJob(id)
	if !ok {
		return response.NewBizErrorWithMsg(response.NotFound, "任务不存在或已过期")
	}
	return response.Success(c, job)
}

// CancelUploadJob godoc
// @Summary 取消正在排队或运行中的资源管理后台任务
// @Tags Upload
// @Produce json
// @Param id path string true "任务 ID"
// @Success 200 {object} contract.UploadJobRespEnvelope
// @Security BearerAuth
// @Router /uploads/jobs/{id}/cancel [post]
func (h *UploadHandler) CancelUploadJob(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	job, ok := h.svc.CancelJob(id)
	if !ok {
		return response.NewBizErrorWithMsg(response.NotFound, "任务不存在或已过期")
	}
	return response.SuccessWithMessage(c, job, "已发送取消指令")
}

// BackfillThumbnails godoc
// @Summary 为缺少缩略图的历史图片补生成缩略图
// @Tags Upload
// @Produce json
// @Success 200 {object} contract.UploadBackfillThumbnailsRespEnvelope
// @Security BearerAuth
// @Router /uploads/thumbnails/backfill [post]
func (h *UploadHandler) BackfillThumbnails(c *fiber.Ctx) error {
	result, err := h.svc.BackfillThumbnails(c.Context())
	if err != nil {
		return response.NewBizErrorWithCause(response.ServerError, "补全缩略图失败", err)
	}

	resp := contract.UploadBackfillThumbnailsResp{
		Total:     result.Total,
		Generated: result.Generated,
		Skipped:   result.Skipped,
		Failed:    result.Failed,
	}
	return response.SuccessWithMessage(c, resp, "缩略图补全完成")
}

// ScanOrphans godoc
// @Summary 扫描全站未被任何内容引用的孤儿上传文件
// @Tags Upload
// @Produce json
// @Success 200 {object} contract.UploadOrphanScanRespEnvelope
// @Security BearerAuth
// @Router /uploads/orphans/scan [post]
func (h *UploadHandler) ScanOrphans(c *fiber.Ctx) error {
	result, err := h.svc.ScanOrphans(c.Context())
	if err != nil {
		return response.NewBizErrorWithCause(response.ServerError, "扫描孤儿文件失败", err)
	}

	items := make([]contract.UploadFileResp, len(result.Items))
	for i, file := range result.Items {
		items[i] = h.toUploadFileRespWithStatus(file, false, nil)
	}

	resp := contract.UploadOrphanScanResp{
		TotalUploads: result.TotalUploads,
		OrphanCount:  result.OrphanCount,
		TotalBytes:   result.TotalBytes,
		Items:        items,
	}
	return response.SuccessWithMessage(c, resp, "孤儿文件扫描完成")
}

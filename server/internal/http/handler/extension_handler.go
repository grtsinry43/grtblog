package handler

import (
	"context"
	"errors"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	appext "github.com/grtsinry43/grtblog-v2/server/internal/app/extension"
	domainext "github.com/grtsinry43/grtblog-v2/server/internal/domain/extension"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/contract"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/response"
	infraext "github.com/grtsinry43/grtblog-v2/server/internal/infra/extension"
)

type ExtensionHandler struct {
	svc   *appext.Service
	store *infraext.AssetStore
}

func NewExtensionHandler(svc *appext.Service, store *infraext.AssetStore) *ExtensionHandler {
	return &ExtensionHandler{
		svc:   svc,
		store: store,
	}
}

// ListSources godoc
// @Summary 获取扩展 Git 源列表
// @Tags Extension
// @Produce json
// @Success 200 {object} []contract.ExtensionSourceResp
// @Security BearerAuth
// @Router /admin/extension-sources [get]
func (h *ExtensionHandler) ListSources(c *fiber.Ctx) error {
	items, err := h.svc.ListSources(c.Context())
	if err != nil {
		return err
	}
	resp := make([]contract.ExtensionSourceResp, 0, len(items))
	for _, item := range items {
		resp = append(resp, mapSourceResp(item))
	}
	return response.Success(c, resp)
}

// CreateSource godoc
// @Summary 添加扩展 Git 源
// @Tags Extension
// @Accept json
// @Produce json
// @Param request body contract.CreateExtensionSourceReq true "Git 源参数"
// @Success 200 {object} contract.ExtensionSourceResp
// @Security BearerAuth
// @Router /admin/extension-sources [post]
func (h *ExtensionHandler) CreateSource(c *fiber.Ctx) error {
	var req contract.CreateExtensionSourceReq
	if err := c.BodyParser(&req); err != nil {
		return response.NewBizErrorWithCause(response.ParamsError, "请求体解析失败", err)
	}
	item, err := h.svc.CreateSource(c.Context(), appext.CreateSourceInput{
		Name:      req.Name,
		GitURL:    req.GitURL,
		Ref:       req.Ref,
		AuthToken: req.AuthToken,
	})
	if err != nil {
		return mapExtensionErr(err)
	}
	return response.SuccessWithMessage(c, mapSourceResp(*item), "扩展源已创建")
}

// UpdateSource godoc
// @Summary 更新扩展 Git 源
// @Tags Extension
// @Accept json
// @Produce json
// @Param id path int true "源 ID"
// @Param request body contract.UpdateExtensionSourceReq true "更新参数"
// @Success 200 {object} contract.ExtensionSourceResp
// @Security BearerAuth
// @Router /admin/extension-sources/{id} [put]
func (h *ExtensionHandler) UpdateSource(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return response.NewBizErrorWithMsg(response.ParamsError, "无效的源 ID")
	}
	var req contract.UpdateExtensionSourceReq
	if err := c.BodyParser(&req); err != nil {
		return response.NewBizErrorWithCause(response.ParamsError, "请求体解析失败", err)
	}
	item, err := h.svc.UpdateSource(c.Context(), id, appext.UpdateSourceInput{
		Name:           req.Name,
		GitURL:         req.GitURL,
		Ref:            req.Ref,
		AuthToken:      req.AuthToken,
		ClearAuthToken: req.ClearAuthToken,
	})
	if err != nil {
		return mapExtensionErr(err)
	}
	return response.SuccessWithMessage(c, mapSourceResp(*item), "扩展源已更新")
}

// DeleteSource godoc
// @Summary 删除扩展 Git 源
// @Tags Extension
// @Produce json
// @Param id path int true "源 ID"
// @Success 200 {object} any
// @Security BearerAuth
// @Router /admin/extension-sources/{id} [delete]
func (h *ExtensionHandler) DeleteSource(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return response.NewBizErrorWithMsg(response.ParamsError, "无效的源 ID")
	}
	if err := h.svc.DeleteSource(c.Context(), id); err != nil {
		return mapExtensionErr(err)
	}
	return response.SuccessWithMessage[any](c, nil, "扩展源已删除")
}

// SyncSource godoc
// @Summary 同步并预览 Git 源中的扩展及变更对比
// @Tags Extension
// @Produce json
// @Param id path int true "源 ID"
// @Success 200 {object} contract.ExtensionSyncResp
// @Security BearerAuth
// @Router /admin/extension-sources/{id}/sync [post]
func (h *ExtensionHandler) SyncSource(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return response.NewBizErrorWithMsg(response.ParamsError, "无效的源 ID")
	}
	res, err := h.svc.SyncSource(c.Context(), id)
	if err != nil {
		return mapExtensionErr(err)
	}
	items := make([]contract.ExtensionSyncItemResp, 0, len(res.Extensions))
	for _, it := range res.Extensions {
		items = append(items, contract.ExtensionSyncItemResp{
			ExtID:                   it.ExtID,
			Name:                    it.Name,
			Path:                    it.Path,
			Valid:                   it.Valid,
			ValidationErrors:        it.ValidationErrors,
			Manifest:                it.Manifest,
			FilesDigest:             it.FilesDigest,
			Installed:               it.Installed,
			InstalledID:             it.InstalledID,
			InstalledVersion:        it.InstalledVersion,
			InstalledCommitSHA:      it.InstalledCommitSHA,
			InstalledDigest:         it.InstalledDigest,
			ConflictWithOtherSource: it.ConflictWithOtherSource,
			HasUpdate:               it.HasUpdate,
			AddedFiles:              it.AddedFiles,
			ChangedFiles:            it.ChangedFiles,
			RemovedFiles:            it.RemovedFiles,
		})
	}
	return response.Success(c, contract.ExtensionSyncResp{
		Source:     mapSourceResp(res.Source),
		CommitSHA:  res.CommitSHA,
		Namespace:  res.Namespace,
		Extensions: items,
	})
}

// ListCatalog godoc
// @Summary 读取所有扩展源的缓存目录并合并安装状态
// @Tags Extension
// @Produce json
// @Success 200 {object} contract.ExtensionCatalogResp
// @Security BearerAuth
// @Router /admin/extensions/catalog [get]
func (h *ExtensionHandler) ListCatalog(c *fiber.Ctx) error {
	res, err := h.svc.ListCatalog(c.Context())
	if err != nil {
		return err
	}
	return response.Success(c, mapCatalogResp(res))
}

// CheckUpdates godoc
// @Summary 按 TTL 或强制刷新检查所有扩展源更新
// @Tags Extension
// @Produce json
// @Param force query bool false "是否忽略 30 分钟缓存强制检查全部源"
// @Success 200 {object} contract.ExtensionCatalogResp
// @Security BearerAuth
// @Router /admin/extensions/check-updates [post]
func (h *ExtensionHandler) CheckUpdates(c *fiber.Ctx) error {
	force := c.QueryBool("force", false)
	res, err := h.svc.CheckUpdates(c.Context(), force)
	if err != nil {
		return err
	}
	return response.Success(c, mapCatalogResp(res))
}

// GetSettings godoc
// @Summary 获取扩展运行模式与设置
// @Tags Extension
// @Produce json
// @Success 200 {object} contract.ExtensionSettingsResp
// @Security BearerAuth
// @Router /admin/extensions/settings [get]
func (h *ExtensionHandler) GetSettings(c *fiber.Ctx) error {
	settings, err := h.svc.GetSettings(c.Context())
	if err != nil {
		return mapExtensionErr(err)
	}
	return response.Success(c, contract.ExtensionSettingsResp{
		Mode:                 settings.Mode,
		DisclaimerAccepted:   settings.DisclaimerAccepted,
		DisclaimerAcceptedAt: settings.DisclaimerAcceptedAt,
	})
}

// UpdateMode godoc
// @Summary 切换扩展运行模式
// @Tags Extension
// @Accept json
// @Produce json
// @Param request body contract.UpdateExtensionModeReq true "模式设置"
// @Success 200 {object} contract.UpdateExtensionModeResp
// @Security BearerAuth
// @Router /admin/extensions/settings [put]
func (h *ExtensionHandler) UpdateMode(c *fiber.Ctx) error {
	var req contract.UpdateExtensionModeReq
	if err := c.BodyParser(&req); err != nil {
		return response.NewBizErrorWithMsg(response.ParamsError, "请求参数解析失败")
	}
	res, err := h.svc.UpdateMode(c.Context(), req.Mode, req.AcceptDisclaimer)
	if err != nil {
		return mapExtensionErr(err)
	}
	return response.Success(c, contract.UpdateExtensionModeResp{
		Mode:                 res.Mode,
		DisclaimerAccepted:   res.DisclaimerAccepted,
		DisclaimerAcceptedAt: res.DisclaimerAcceptedAt,
		DisabledCount:        res.DisabledCount,
	})
}

// ListExtensions godoc
// @Summary 获取已安装扩展列表
// @Tags Extension
// @Produce json
// @Success 200 {object} []contract.ExtensionResp
// @Security BearerAuth
// @Router /admin/extensions [get]
func (h *ExtensionHandler) ListExtensions(c *fiber.Ctx) error {
	items, err := h.svc.ListExtensions(c.Context())
	if err != nil {
		return err
	}
	trustMap, _ := h.svc.SourceTrustMap(c.Context())
	resp := make([]contract.ExtensionResp, 0, len(items))
	for _, item := range items {
		mapped := mapExtensionResp(item)
		if t, ok := trustMap[item.SourceID]; ok {
			mapped.SourceTrust = t
		}
		resp = append(resp, mapped)
	}
	return response.Success(c, resp)
}

// Install godoc
// @Summary 从已同步的 Git 源安装扩展
// @Tags Extension
// @Accept json
// @Produce json
// @Param request body contract.InstallExtensionReq true "安装参数"
// @Success 200 {object} contract.ExtensionResp
// @Security BearerAuth
// @Router /admin/extensions/install [post]
func (h *ExtensionHandler) Install(c *fiber.Ctx) error {
	var req contract.InstallExtensionReq
	if err := c.BodyParser(&req); err != nil {
		return response.NewBizErrorWithCause(response.ParamsError, "请求体解析失败", err)
	}
	if req.SourceID <= 0 || strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.CommitSHA) == "" {
		return response.NewBizErrorWithMsg(response.ParamsError, "sourceId、name 和 commitSha 均不能为空")
	}
	ext, err := h.svc.Install(c.Context(), appext.InstallInput{
		SourceID:          req.SourceID,
		Name:              req.Name,
		ExpectedCommitSHA: req.CommitSHA,
	})
	if err != nil {
		return mapExtensionErr(err)
	}
	return response.SuccessWithMessage(c, mapExtensionResp(ext), "扩展安装成功")
}

// Upgrade godoc
// @Summary 手动升级已安装扩展到指定 Commit
// @Tags Extension
// @Accept json
// @Produce json
// @Param id path int true "扩展 ID"
// @Param request body contract.UpgradeExtensionReq true "升级参数"
// @Success 200 {object} contract.ExtensionResp
// @Security BearerAuth
// @Router /admin/extensions/{id}/upgrade [post]
func (h *ExtensionHandler) Upgrade(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return response.NewBizErrorWithMsg(response.ParamsError, "无效的扩展 ID")
	}
	var req contract.UpgradeExtensionReq
	if err := c.BodyParser(&req); err != nil {
		return response.NewBizErrorWithCause(response.ParamsError, "请求体解析失败", err)
	}
	if strings.TrimSpace(req.CommitSHA) == "" {
		return response.NewBizErrorWithMsg(response.ParamsError, "commitSha 不能为空")
	}
	ext, err := h.svc.Upgrade(c.Context(), id, req.CommitSHA)
	if err != nil {
		return mapExtensionErr(err)
	}
	return response.SuccessWithMessage(c, mapExtensionResp(ext), "扩展已升级")
}

// Rollback godoc
// @Summary 回滚扩展到上一版本
// @Tags Extension
// @Produce json
// @Param id path int true "扩展 ID"
// @Success 200 {object} contract.ExtensionResp
// @Security BearerAuth
// @Router /admin/extensions/{id}/rollback [post]
func (h *ExtensionHandler) Rollback(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return response.NewBizErrorWithMsg(response.ParamsError, "无效的扩展 ID")
	}
	ext, err := h.svc.Rollback(c.Context(), id)
	if err != nil {
		return mapExtensionErr(err)
	}
	return response.SuccessWithMessage(c, mapExtensionResp(ext), "扩展已回滚至上一版本")
}

// SetEnabled godoc
// @Summary 启用或停用扩展
// @Tags Extension
// @Accept json
// @Produce json
// @Param id path int true "扩展 ID"
// @Param request body contract.ToggleExtensionEnabledReq true "启停状态"
// @Success 200 {object} contract.ExtensionResp
// @Security BearerAuth
// @Router /admin/extensions/{id}/enabled [put]
func (h *ExtensionHandler) SetEnabled(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return response.NewBizErrorWithMsg(response.ParamsError, "无效的扩展 ID")
	}
	var req contract.ToggleExtensionEnabledReq
	if err := c.BodyParser(&req); err != nil {
		return response.NewBizErrorWithCause(response.ParamsError, "请求体解析失败", err)
	}
	ext, err := h.svc.SetEnabled(c.Context(), id, req.Enabled)
	if err != nil {
		return mapExtensionErr(err)
	}
	return response.Success(c, mapExtensionResp(ext))
}

// Uninstall godoc
// @Summary 卸载扩展并清理本地产物
// @Tags Extension
// @Produce json
// @Param id path int true "扩展 ID"
// @Success 200 {object} any
// @Security BearerAuth
// @Router /admin/extensions/{id} [delete]
func (h *ExtensionHandler) Uninstall(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return response.NewBizErrorWithMsg(response.ParamsError, "无效的扩展 ID")
	}
	if err := h.svc.Uninstall(c.Context(), id); err != nil {
		return mapExtensionErr(err)
	}
	return response.SuccessWithMessage[any](c, nil, "扩展已卸载")
}

// ResolvePublic godoc
// @Summary 批量解析公开可用扩展的不可变资源映射
// @Tags Extension
// @Produce json
// @Param ids query string true "逗号分隔的扩展 ID（如 ns/a,ns/b）"
// @Success 200 {object} []contract.ExtensionRefResp
// @Router /public/extensions/resolve [get]
func (h *ExtensionHandler) ResolvePublic(c *fiber.Ctx) error {
	if h.svc == nil {
		return response.Success(c, []contract.ExtensionRefResp{})
	}
	rawIDs := strings.Split(c.Query("ids"), ",")
	refs, err := h.svc.ResolveEnabledByIDs(c.Context(), rawIDs)
	if err != nil {
		return err
	}
	return response.Success(c, mapExtensionRefResps(refs))
}

// GetSiteEffects 获取全站效果规则配置
// @Summary 获取全站效果规则配置
// @Tags Extension
// @Produce json
// @Success 200 {object} contract.SiteEffectsConfigResp
// @Security BearerAuth
// @Router /admin/extensions/site-effects [get]
func (h *ExtensionHandler) GetSiteEffects(c *fiber.Ctx) error {
	cfg, err := h.svc.GetSiteEffects(c.Context())
	if err != nil {
		return mapExtensionErr(err)
	}
	return response.Success(c, mapSiteEffectsConfigResp(cfg))
}

// UpdateSiteEffects 更新全站效果规则配置
// @Summary 更新全站效果规则配置
// @Tags Extension
// @Accept json
// @Produce json
// @Param body body contract.UpdateSiteEffectsReq true "全站效果规则"
// @Success 200 {object} contract.SiteEffectsConfigResp
// @Security BearerAuth
// @Router /admin/extensions/site-effects [put]
func (h *ExtensionHandler) UpdateSiteEffects(c *fiber.Ctx) error {
	var req contract.UpdateSiteEffectsReq
	if err := c.BodyParser(&req); err != nil {
		return response.NewBizErrorWithCause(response.ParamsError, "请求体解析失败", err)
	}
	rules := make([]appext.SiteEffectRule, 0, len(req.Rules))
	for _, r := range req.Rules {
		var sched *appext.SiteEffectSchedule
		if r.Schedule != nil {
			sched = &appext.SiteEffectSchedule{
				Type:  r.Schedule.Type,
				Start: r.Schedule.Start,
				End:   r.Schedule.End,
			}
		}
		rules = append(rules, appext.SiteEffectRule{
			Use:      r.Use,
			Enabled:  r.Enabled,
			Params:   r.Params,
			Schedule: sched,
			Routes:   r.Routes,
		})
	}
	updated, err := h.svc.UpdateSiteEffects(c.Context(), appext.SiteEffectsConfig{
		Enabled: req.Enabled,
		Rules:   rules,
	})
	if err != nil {
		return mapExtensionErr(err)
	}
	return response.Success(c, mapSiteEffectsConfigResp(updated))
}

// GetPublicSiteEffects 获取公开的已启用全站效果规则与扩展引用
// @Summary 获取公开的全站效果规则与扩展引用
// @Tags Extension
// @Produce json
// @Success 200 {object} contract.PublicSiteEffectsResp
// @Router /public/extensions/site-effects [get]
func (h *ExtensionHandler) GetPublicSiteEffects(c *fiber.Ctx) error {
	res, err := h.svc.GetPublicSiteEffects(c.Context())
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "public, max-age=60")
	return response.Success(c, contract.PublicSiteEffectsResp{
		Enabled:    res.Enabled,
		Rules:      mapSiteEffectRuleResps(res.Rules),
		Extensions: mapExtensionRefResps(res.Extensions),
	})
}

func mapSiteEffectsConfigResp(cfg appext.SiteEffectsConfig) contract.SiteEffectsConfigResp {
	return contract.SiteEffectsConfigResp{
		Enabled: cfg.Enabled,
		Rules:   mapSiteEffectRuleResps(cfg.Rules),
	}
}

func mapSiteEffectRuleResps(rules []appext.SiteEffectRule) []contract.SiteEffectRuleResp {
	out := make([]contract.SiteEffectRuleResp, 0, len(rules))
	for _, r := range rules {
		var sched *contract.SiteEffectScheduleResp
		if r.Schedule != nil {
			sched = &contract.SiteEffectScheduleResp{
				Type:  r.Schedule.Type,
				Start: r.Schedule.Start,
				End:   r.Schedule.End,
			}
		}
		out = append(out, contract.SiteEffectRuleResp{
			Use:      r.Use,
			Enabled:  r.Enabled,
			Params:   r.Params,
			Schedule: sched,
			Routes:   r.Routes,
		})
	}
	return out
}

type contentExtensionResolver interface {
	ResolveForContent(ctx context.Context, markdown string, presentation []byte) ([]appext.ResolvedExtensionRef, error)
	ValidatePresentationForSave(ctx context.Context, raw []byte, existingRaw []byte) ([]byte, error)
}

func resolveContentExtensionRefs(ctx context.Context, resolver contentExtensionResolver, markdown string, presentation []byte) []contract.ExtensionRefResp {
	if resolver == nil {
		return nil
	}
	refs, err := resolver.ResolveForContent(ctx, markdown, presentation)
	if err != nil || len(refs) == 0 {
		return nil
	}
	return mapExtensionRefResps(refs)
}

func validateContentPresentation(ctx context.Context, resolver contentExtensionResolver, raw *contract.JSONRaw, existing []byte) ([]byte, error) {
	if raw == nil {
		return nil, nil
	}
	input := []byte(*raw)
	if resolver != nil {
		normalized, err := resolver.ValidatePresentationForSave(ctx, input, existing)
		if err != nil {
			return nil, mapExtensionErr(err)
		}
		return normalized, nil
	}
	_, normalized, err := appext.ParseAndValidatePresentation(input)
	if err != nil {
		return nil, mapExtensionErr(err)
	}
	return normalized, nil
}

func mapExtensionRefResps(refs []appext.ResolvedExtensionRef) []contract.ExtensionRefResp {
	out := make([]contract.ExtensionRefResp, 0, len(refs))
	for _, r := range refs {
		out = append(out, contract.ExtensionRefResp{
			ID:            r.ID,
			Version:       r.Version,
			Kind:          r.Kind,
			Isolation:     r.Isolation,
			Entry:         r.Entry,
			Style:         r.Style,
			AssetBase:     r.AssetBase,
			Digest:        r.Digest,
			ReserveHeight: r.ReserveHeight,
			FallbackText:  r.FallbackText,
		})
	}
	return out
}

// ServeAsset serves immutable extension artifacts under /ext/:namespace/:nameAndDigest/*.
func (h *ExtensionHandler) ServeAsset(c *fiber.Ctx) error {
	if h.store == nil {
		return c.SendStatus(fiber.StatusNotFound)
	}
	namespace := c.Params("namespace")
	nameAndDigest := c.Params("nameAndDigest")
	rawFile := c.Params("*")

	parts := strings.Split(nameAndDigest, "@")
	if len(parts) != 2 {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	name, digest := parts[0], parts[1]

	decodedFile, err := url.PathUnescape(rawFile)
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	// Accept either "/entry.js" or "/dist/entry.js" style callers cleanly? No: URL format is /ext/<ns>/<name>@<digest>/entry.js
	decodedFile = strings.TrimPrefix(decodedFile, "/")

	filePath, err := h.store.ResolveFile(namespace, name, digest, decodedFile)
	if err != nil {
		if errors.Is(err, infraext.ErrAssetNotFound) {
			return c.SendStatus(fiber.StatusNotFound)
		}
		return c.SendStatus(fiber.StatusBadRequest)
	}

	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Cache-Control", "public, max-age=31536000, immutable")
	if err := c.SendFile(filePath, false); err != nil {
		return err
	}
	if ct := extensionAssetMIME(decodedFile); ct != "" {
		c.Set("Content-Type", ct)
	}
	return nil
}

func extensionAssetMIME(relFile string) string {
	switch strings.ToLower(path.Ext(relFile)) {
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".avif":
		return "image/avif"
	case ".woff2":
		return "font/woff2"
	case ".wasm":
		return "application/wasm"
	default:
		return ""
	}
}

func mapSourceResp(s appext.SourceView) contract.ExtensionSourceResp {
	return contract.ExtensionSourceResp{
		ID:             s.ID,
		Name:           s.Name,
		GitURL:         s.GitURL,
		Ref:            s.Ref,
		Namespace:      s.Namespace,
		Trust:          s.Trust,
		HasAuthToken:   s.HasAuthToken,
		LastCommitSHA:  s.LastCommitSHA,
		LastSyncedAt:   s.LastSyncedAt,
		LastError:      s.LastError,
		CachedCount:    s.CachedCount,
		UpdatableCount: s.UpdatableCount,
		CreatedAt:      s.CreatedAt,
		UpdatedAt:      s.UpdatedAt,
	}
}

func mapCatalogResp(res *appext.CatalogResult) contract.ExtensionCatalogResp {
	sources := make([]contract.ExtensionSourceResp, 0, len(res.Sources))
	for _, s := range res.Sources {
		sources = append(sources, mapSourceResp(s))
	}
	items := make([]contract.ExtensionCatalogItemResp, 0, len(res.Items))
	for _, it := range res.Items {
		items = append(items, contract.ExtensionCatalogItemResp{
			SourceID:                it.SourceID,
			SourceName:              it.SourceName,
			SourceTrust:             it.SourceTrust,
			CommitSHA:               it.CommitSHA,
			Namespace:               it.Namespace,
			ExtID:                   it.ExtID,
			Name:                    it.Name,
			Path:                    it.Path,
			Valid:                   it.Valid,
			ValidationErrors:        it.ValidationErrors,
			Manifest:                it.Manifest,
			Lockfile:                it.Lockfile,
			FilesDigest:             it.FilesDigest,
			Installed:               it.Installed,
			InstalledID:             it.InstalledID,
			InstalledVersion:        it.InstalledVersion,
			InstalledCommitSHA:      it.InstalledCommitSHA,
			InstalledDigest:         it.InstalledDigest,
			ConflictWithOtherSource: it.ConflictWithOtherSource,
			HasUpdate:               it.HasUpdate,
			AddedFiles:              it.AddedFiles,
			ChangedFiles:            it.ChangedFiles,
			RemovedFiles:            it.RemovedFiles,
		})
	}
	return contract.ExtensionCatalogResp{
		Sources:        sources,
		Items:          items,
		UpdatableCount: res.UpdatableCount,
		CheckedSources: res.CheckedSources,
	}
}

func mapExtensionResp(e *domainext.Extension) contract.ExtensionResp {
	return contract.ExtensionResp{
		ID:                  e.ID,
		SourceID:            e.SourceID,
		SourceTrust:         domainext.TrustCommunity,
		ExtID:               e.ExtID,
		Namespace:           e.Namespace,
		Name:                e.Name,
		Kind:                e.Kind,
		Version:             e.Version,
		Isolation:           e.Isolation,
		CommitSHA:           e.CommitSHA,
		FilesDigest:         e.FilesDigest,
		Manifest:            contract.JSONRaw(e.Manifest),
		Lockfile:            contract.JSONRaw(e.Lockfile),
		Enabled:             e.Enabled,
		PreviousVersion:     e.PreviousVersion,
		PreviousCommitSHA:   e.PreviousCommitSHA,
		PreviousFilesDigest: e.PreviousFilesDigest,
		HasPreviousVersion:  e.PreviousFilesDigest != "",
		AssetBase:           "/ext/" + e.Namespace + "/" + e.Name + "@" + e.FilesDigest,
		InstalledAt:         e.InstalledAt,
		UpdatedAt:           e.UpdatedAt,
	}
}

func mapExtensionErr(err error) error {
	switch {
	case errors.Is(err, domainext.ErrSourceNotFound), errors.Is(err, domainext.ErrExtensionNotFound):
		return response.NewBizErrorWithMsg(response.NotFound, err.Error())
	case errors.Is(err, domainext.ErrOfficialSourceProtected),
		errors.Is(err, domainext.ErrModeRestricted):
		return response.NewBizErrorWithMsg(response.Unauthorized, err.Error())
	case errors.Is(err, domainext.ErrSourceURLConflict),
		errors.Is(err, domainext.ErrExtensionConflict),
		errors.Is(err, domainext.ErrSourceHasInstalledExtensions),
		errors.Is(err, domainext.ErrCommitMismatch),
		errors.Is(err, domainext.ErrNoPreviousVersion),
		errors.Is(err, domainext.ErrInvalidURL),
		errors.Is(err, domainext.ErrInvalidManifest),
		errors.Is(err, domainext.ErrIntegrityViolation),
		errors.Is(err, domainext.ErrSymlinkForbidden),
		errors.Is(err, domainext.ErrLimitExceeded),
		errors.Is(err, domainext.ErrDisclaimerRequired),
		errors.Is(err, domainext.ErrInvalidMode):
		return response.NewBizErrorWithMsg(response.ParamsError, err.Error())
	default:
		return err
	}
}

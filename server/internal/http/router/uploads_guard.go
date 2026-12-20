package router

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"html"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/grtsinry43/grtblog-v2/server/internal/app/sysconfig"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/response"
)

const (
	headerUploadChallenge      = "X-Upload-Challenge"
	headerUploadChallengeProbe = "X-Upload-Challenge-Probe"
	headerUploadChallengePath  = "X-Upload-Challenge-Path"
	headerTurnstileSiteKey     = "X-Turnstile-Site-Key"
	maxChallengeResetPaths     = 50
)

var guardedImageExtensions = map[string]struct{}{
	".png":  {},
	".jpg":  {},
	".jpeg": {},
	".webp": {},
	".gif":  {},
	".avif": {},
	".bmp":  {},
	".tif":  {},
	".tiff": {},
	".svg":  {},
	".ico":  {},
	".heic": {},
	".heif": {},
}

type uploadRateLimitGuard struct {
	deps  Dependencies
	store rateCounterStore
}

type uploadChallengeVerifyReq struct {
	Token string   `json:"token"`
	Path  string   `json:"path,omitempty"`
	Paths []string `json:"paths,omitempty"`
}

type uploadChallengeVerifyResp struct {
	Verified   bool     `json:"verified"`
	ResetPaths []string `json:"resetPaths"`
}

func newUploadRateLimitGuard(deps Dependencies) *uploadRateLimitGuard {
	return &uploadRateLimitGuard{
		deps:  deps,
		store: newRateCounterStore(deps),
	}
}

func isGuardedImagePath(normPath string) bool {
	ext := strings.ToLower(path.Ext(normPath))
	_, ok := guardedImageExtensions[ext]
	return ok
}

func isThumbnailUploadPath(normPath string) bool {
	return strings.HasPrefix(normPath, "/uploads/thumbnails/")
}

func normalizeUploadGuardPath(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}
	if strings.Contains(trimmed, "://") {
		if parsed, err := url.Parse(trimmed); err == nil {
			trimmed = parsed.Path
		}
	}
	if idx := strings.IndexAny(trimmed, "?#"); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	if decoded, err := url.PathUnescape(trimmed); err == nil {
		trimmed = decoded
	}
	if !strings.HasPrefix(trimmed, "/") {
		trimmed = "/" + trimmed
	}
	cleaned := path.Clean(trimmed)
	if !strings.HasPrefix(cleaned, "/uploads/") {
		return "", false
	}
	return cleaned, true
}

func hashUserAgent(ua string) string {
	normalized := strings.TrimSpace(ua)
	if normalized == "" {
		return "empty"
	}
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:8])
}

func uploadGuardKeys(normPath, ip, ua string) (imgIPKey, imgIPUAKey, totalIPKey string) {
	ip = strings.TrimSpace(ip)
	uaHash := hashUserAgent(ua)
	return "upload_rl:img_ip:" + normPath + ":" + ip,
		"upload_rl:img_ipua:" + normPath + ":" + ip + ":" + uaHash,
		"upload_rl:total_ip:" + ip
}

func (g *uploadRateLimitGuard) loadConfig(ctx context.Context) sysconfig.UploadRateLimitSettings {
	if g.deps.SysConfig == nil {
		return sysconfig.UploadRateLimitSettings{Enabled: false}
	}
	return g.deps.SysConfig.UploadRateLimit(ctx)
}

func (g *uploadRateLimitGuard) isProbeRequest(c *fiber.Ctx) bool {
	return c.Method() == fiber.MethodHead || strings.TrimSpace(c.Get(headerUploadChallengeProbe)) == "1"
}

func (g *uploadRateLimitGuard) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		method := c.Method()
		if method != fiber.MethodGet && method != fiber.MethodHead {
			return c.Next()
		}

		ctx := c.Context()
		cfg := g.loadConfig(ctx)
		if !cfg.Enabled {
			return c.Next()
		}

		normPath, ok := normalizeUploadGuardPath(c.Path())
		if !ok || !isGuardedImagePath(normPath) {
			return c.Next()
		}
		if cfg.ExcludeThumbnails && isThumbnailUploadPath(normPath) {
			return c.Next()
		}

		imgIPKey, imgIPUAKey, totalIPKey := uploadGuardKeys(normPath, c.IP(), c.Get("User-Agent"))
		window := cfg.Window
		if window <= 0 {
			window = 60 * time.Second
		}

		exceeded := false
		if g.isProbeRequest(c) {
			exceeded = g.checkExceededReadOnly(ctx, cfg, imgIPKey, imgIPUAKey, totalIPKey)
		} else {
			exceeded = g.incrementAndCheck(ctx, cfg, window, imgIPKey, imgIPUAKey, totalIPKey)
		}

		if !exceeded {
			return c.Next()
		}

		return g.respondChallenge(c, normPath)
	}
}

func (g *uploadRateLimitGuard) checkExceededReadOnly(
	ctx context.Context,
	cfg sysconfig.UploadRateLimitSettings,
	imgIPKey, imgIPUAKey, totalIPKey string,
) bool {
	if cfg.MaxPerImagePerIP > 0 {
		if count, err := g.store.Get(ctx, imgIPKey); err == nil && count > int64(cfg.MaxPerImagePerIP) {
			return true
		}
	}
	if cfg.MaxPerImagePerIPUA > 0 {
		if count, err := g.store.Get(ctx, imgIPUAKey); err == nil && count > int64(cfg.MaxPerImagePerIPUA) {
			return true
		}
	}
	if cfg.MaxTotalPerIP > 0 {
		if count, err := g.store.Get(ctx, totalIPKey); err == nil && count > int64(cfg.MaxTotalPerIP) {
			return true
		}
	}
	return false
}

func (g *uploadRateLimitGuard) incrementAndCheck(
	ctx context.Context,
	cfg sysconfig.UploadRateLimitSettings,
	window time.Duration,
	imgIPKey, imgIPUAKey, totalIPKey string,
) bool {
	exceeded := false
	if cfg.MaxPerImagePerIP > 0 {
		if count, err := g.store.Increment(ctx, imgIPKey, window); err == nil && count > int64(cfg.MaxPerImagePerIP) {
			exceeded = true
		}
	}
	if cfg.MaxPerImagePerIPUA > 0 {
		if count, err := g.store.Increment(ctx, imgIPUAKey, window); err == nil && count > int64(cfg.MaxPerImagePerIPUA) {
			exceeded = true
		}
	}
	if cfg.MaxTotalPerIP > 0 {
		if count, err := g.store.Increment(ctx, totalIPKey, window); err == nil && count > int64(cfg.MaxTotalPerIP) {
			exceeded = true
		}
	}
	return exceeded
}

func (g *uploadRateLimitGuard) respondChallenge(c *fiber.Ctx, normPath string) error {
	c.Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
	c.Set("Pragma", "no-cache")
	c.Set("Expires", "0")
	c.Set("Vary", "User-Agent")
	c.Set(headerUploadChallengePath, normPath)

	settings, turnstileEnabled := resolveTurnstileChallengeSettings(c.Context(), g.deps)
	if turnstileEnabled {
		siteKey := strings.TrimSpace(settings.SiteKey)
		c.Set(headerUploadChallenge, "turnstile")
		c.Set(headerTurnstileSiteKey, siteKey)
		if c.Method() == fiber.MethodHead {
			return c.SendStatus(fiber.StatusTooManyRequests)
		}
		c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
		return c.Status(fiber.StatusTooManyRequests).SendString(renderUploadChallengeHTML(siteKey, normPath))
	}

	c.Set(headerUploadChallenge, "rate_limit")
	if c.Method() == fiber.MethodHead {
		return c.SendStatus(fiber.StatusTooManyRequests)
	}
	c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	return c.Status(fiber.StatusTooManyRequests).SendString(renderUploadRateLimitHTML(normPath))
}

// VerifyHandler godoc
// @Summary 校验静态图片限流 Turnstile 质询并清零计数
// @Tags Upload
// @Accept json
// @Produce json
// @Param request body uploadChallengeVerifyReq true "Turnstile 校验请求"
// @Success 200 {object} uploadChallengeVerifyResp
// @Router /uploads/challenge/verify [post]
func (g *uploadRateLimitGuard) VerifyHandler(c *fiber.Ctx) error {
	var req uploadChallengeVerifyReq
	if err := c.BodyParser(&req); err != nil {
		return response.NewBizErrorWithCause(response.ParamsError, "请求体格式错误", err)
	}

	token := strings.TrimSpace(req.Token)
	if token == "" {
		token = strings.TrimSpace(c.Get(headerTurnstileToken))
	}
	if token == "" {
		return response.NewBizErrorWithMsg(response.ParamsError, "缺少人机验证 token")
	}

	ctx := c.Context()
	settings, enabled := resolveTurnstileChallengeSettings(ctx, g.deps)
	if !enabled {
		return response.NewBizErrorWithMsg(response.ParamsError, "人机验证未启用")
	}
	if err := g.deps.Turnstile.Verify(ctx, token, c.IP(), settings); err != nil {
		return response.ErrorWithData(c, response.TurnstileRequired, "验证未通过，请重新完成人机验证", turnstileChallengePayload{
			TurnstileRequired: true,
			SiteKey:           strings.TrimSpace(settings.SiteKey),
			Scope:             "uploads",
		})
	}

	rawPaths := make([]string, 0, len(req.Paths)+1)
	if strings.TrimSpace(req.Path) != "" {
		rawPaths = append(rawPaths, req.Path)
	}
	rawPaths = append(rawPaths, req.Paths...)

	seen := make(map[string]struct{}, len(rawPaths))
	resetPaths := make([]string, 0, len(rawPaths))
	keysToDelete := make([]string, 0, len(rawPaths)*2+1)

	ip := c.IP()
	ua := c.Get("User-Agent")
	_, _, totalIPKey := uploadGuardKeys("/uploads/", ip, ua)
	keysToDelete = append(keysToDelete, totalIPKey)

	for _, raw := range rawPaths {
		if len(resetPaths) >= maxChallengeResetPaths {
			break
		}
		normPath, ok := normalizeUploadGuardPath(raw)
		if !ok {
			continue
		}
		if _, dup := seen[normPath]; dup {
			continue
		}
		seen[normPath] = struct{}{}
		resetPaths = append(resetPaths, normPath)
		imgIPKey, imgIPUAKey, _ := uploadGuardKeys(normPath, ip, ua)
		keysToDelete = append(keysToDelete, imgIPKey, imgIPUAKey)
	}

	_ = g.store.Delete(ctx, keysToDelete...)

	return response.Success(c, uploadChallengeVerifyResp{
		Verified:   true,
		ResetPaths: resetPaths,
	})
}

func renderUploadChallengeHTML(siteKey, normPath string) string {
	escapedSiteKey := html.EscapeString(siteKey)
	fileName := html.EscapeString(path.Base(normPath))
	pathJSON, _ := json.Marshal(normPath)

	return `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex,nofollow">
<meta name="upload-challenge" content="turnstile">
<meta name="turnstile-site-key" content="` + escapedSiteKey + `">
<title>安全验证 · 操作太快了，休息一下吧。</title>
<style>
:root{color-scheme:light dark;--bg:#fafaf9;--card:#ffffff;--border:#e7e5e4;--text:#1c1917;--muted:#78716c;--accent:#0d9488;--err:#dc2626}
@media(prefers-color-scheme:dark){:root{--bg:#0c0a09;--card:#1c1917;--border:#292524;--text:#f5f5f4;--muted:#a8a29e;--accent:#2dd4bf;--err:#f87171}}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;padding:20px;background:var(--bg);color:var(--text);font-family:system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif}
.card{width:100%;max-width:420px;background:var(--card);border:1px solid var(--border);border-radius:10px;padding:24px;box-shadow:0 12px 32px rgba(0,0,0,.08)}
.title{margin:0 0 8px;font-size:17px;font-weight:600;line-height:1.4}
.desc{margin:0 0 14px;font-size:13px;line-height:1.6;color:var(--muted)}
.file{display:inline-block;max-width:100%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:12px;padding:3px 8px;border-radius:4px;border:1px solid var(--border);color:var(--muted);margin-bottom:16px}
.widget{min-height:74px;display:flex;align-items:center;justify-content:center;padding:10px;border-radius:8px;border:1px solid var(--border);background:rgba(128,128,128,.04)}
.status{margin-top:14px;font-size:12px;color:var(--muted);min-height:18px;display:flex;align-items:center;justify-content:space-between;gap:8px}
.status.err{color:var(--err)}
.status.ok{color:var(--accent)}
button{border:1px solid var(--border);background:transparent;color:var(--text);font-size:12px;padding:4px 10px;border-radius:6px;cursor:pointer}
button:hover{border-color:var(--accent);color:var(--accent)}
</style>
<script src="https://challenges.cloudflare.com/turnstile/v0/api.js" async defer></script>
</head>
<body>
<main class="card">
  <h1 class="title">操作太快了，休息一下吧。</h1>
  <p class="desc">当前图片资源访问过于频繁，请完成下方人机验证后继续查看。</p>
  <div class="file" title="` + fileName + `">` + fileName + `</div>
  <div class="widget">
    <div class="cf-turnstile" data-sitekey="` + escapedSiteKey + `" data-theme="auto" data-callback="onUploadChallengeSuccess" data-error-callback="onUploadChallengeError" data-expired-callback="onUploadChallengeExpired"></div>
  </div>
  <div id="status" class="status"><span id="status-text">等待完成人机验证…</span><button id="retry-btn" type="button" hidden onclick="retryChallenge()">重试</button></div>
</main>
<script>
(function(){
  var targetPath = ` + string(pathJSON) + `;
  var statusEl = document.getElementById('status');
  var textEl = document.getElementById('status-text');
  var retryBtn = document.getElementById('retry-btn');
  function setStatus(msg, cls, showRetry){
    textEl.textContent = msg;
    statusEl.className = 'status' + (cls ? ' ' + cls : '');
    retryBtn.hidden = !showRetry;
  }
  window.retryChallenge = function(){
    setStatus('正在重新加载验证…', '', false);
    if (window.turnstile) { window.turnstile.reset(); } else { window.location.reload(); }
  };
  window.onUploadChallengeError = function(){
    setStatus('人机验证加载失败，请重试。', 'err', true);
  };
  window.onUploadChallengeExpired = function(){
    setStatus('验证已过期，请重新完成验证。', 'err', true);
  };
  window.onUploadChallengeSuccess = function(token){
    setStatus('正在校验验证结果…', '', false);
    fetch('/api/v2/uploads/challenge/verify', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ token: token, paths: [window.location.pathname || targetPath] })
    }).then(function(res){
      return res.json().then(function(body){ return { ok: res.ok, body: body }; });
    }).then(function(result){
      if (result.ok && result.body && result.body.code === 0) {
        setStatus('验证通过，正在打开图片…', 'ok', false);
        window.location.reload();
        return;
      }
      var msg = (result.body && result.body.msg) || '校验失败，请重试。';
      setStatus(msg, 'err', true);
    }).catch(function(){
      setStatus('网络请求失败，请重试。', 'err', true);
    });
  };
})();
</script>
</body>
</html>`
}

func renderUploadRateLimitHTML(normPath string) string {
	fileName := html.EscapeString(path.Base(normPath))
	return `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex,nofollow">
<title>请求过于频繁</title>
<style>
:root{color-scheme:light dark;--bg:#fafaf9;--card:#ffffff;--border:#e7e5e4;--text:#1c1917;--muted:#78716c}
@media(prefers-color-scheme:dark){:root{--bg:#0c0a09;--card:#1c1917;--border:#292524;--text:#f5f5f4;--muted:#a8a29e}}
body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;padding:20px;background:var(--bg);color:var(--text);font-family:system-ui,-apple-system,sans-serif}
.card{width:100%;max-width:400px;background:var(--card);border:1px solid var(--border);border-radius:10px;padding:24px}
h1{margin:0 0 8px;font-size:17px}
p{margin:0;font-size:13px;line-height:1.6;color:var(--muted)}
</style>
</head>
<body>
<main class="card">
  <h1>操作太快了，休息一下吧。</h1>
  <p>图片 ` + fileName + ` 访问过于频繁，请稍后再试。</p>
</main>
</body>
</html>`
}

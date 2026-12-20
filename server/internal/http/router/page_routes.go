package router

import (
	"github.com/gofiber/fiber/v2"

	mediaapp "github.com/grtsinry43/grtblog-v2/server/internal/app/media"
	"github.com/grtsinry43/grtblog-v2/server/internal/app/page"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/handler"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/middleware"
	"github.com/grtsinry43/grtblog-v2/server/internal/infra/persistence"
)

func registerPagePublicRoutes(v2 fiber.Router, deps Dependencies) {
	pageHandler := newPageHandler(deps)

	publicGroup := v2.Group("/pages")
	publicGroup.Get("/", pageHandler.ListPages)                        // GET /api/v2/pages
	publicGroup.Get("/:id", pageHandler.GetPage)                       // GET /api/v2/pages/123
	publicGroup.Get("/short/:shortUrl", pageHandler.GetPageByShortURL) // GET /api/v2/pages/short/abc123
	publicGroup.Post("/:id/latest", pageHandler.CheckPageLatest)       // POST /api/v2/pages/123/latest
	publicGroup.Get("/:id/metrics", pageHandler.GetPageMetrics)        // GET /api/v2/pages/123/metrics
}

func registerPageAuthRoutes(v2 fiber.Router, deps Dependencies) {
	pageHandler := newPageHandler(deps)
	identityRepo := persistence.NewIdentityRepository(deps.DB)
	adminTokenRepo := persistence.NewAdminTokenRepository(deps.DB)

	authGroup := v2.Group("/pages", middleware.RequireAuth(deps.JWTManager, identityRepo, adminTokenRepo), middleware.RequireAdmin(identityRepo))
	authGroup.Post("/", pageHandler.CreatePage)      // POST /api/v2/pages
	authGroup.Put("/:id", pageHandler.UpdatePage)    // PUT /api/v2/pages/123
	authGroup.Delete("/:id", pageHandler.DeletePage) // DELETE /api/v2/pages/123

	adminGroup := v2.Group("/admin", middleware.RequireAuth(deps.JWTManager, identityRepo, adminTokenRepo), middleware.RequireAdmin(identityRepo))
	adminGroup.Get("/pages/:id", pageHandler.GetPageAdmin)
	adminGroup.Put("/pages/enabled", pageHandler.BatchSetPageEnabled)    // PUT /api/v2/admin/pages/enabled
	adminGroup.Post("/pages/batch-delete", pageHandler.BatchDeletePages) // POST /api/v2/admin/pages/batch-delete
}

func newPageHandler(deps Dependencies) *handler.PageHandler {
	contentRepo := persistence.NewContentRepository(deps.DB)
	commentRepo := persistence.NewCommentRepository(deps.DB)
	pageSvc := page.NewService(contentRepo, commentRepo, deps.EventBus)
	h := handler.NewPageHandler(pageSvc, commentRepo)
	if deps.Extension != nil {
		h.SetExtensionResolver(deps.Extension)
	}
	uploadRepo := persistence.NewUploadFileRepository(deps.DB)
	h.SetMediaService(mediaapp.NewService(uploadRepo, deps.Config.Backup.UploadDir, deps.EventBus, deps.MediaGate))
	return h
}

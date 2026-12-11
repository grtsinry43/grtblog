package router

import (
	"log"

	"github.com/gofiber/fiber/v2"

	appEvent "github.com/grtsinry43/grtblog-v2/server/internal/app/event"
	appext "github.com/grtsinry43/grtblog-v2/server/internal/app/extension"
	"github.com/grtsinry43/grtblog-v2/server/internal/app/isr"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/handler"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/middleware"
	infraext "github.com/grtsinry43/grtblog-v2/server/internal/infra/extension"
	"github.com/grtsinry43/grtblog-v2/server/internal/infra/persistence"
	"github.com/grtsinry43/grtblog-v2/server/internal/security/secretbox"
)

func registerExtensionRoutes(app *fiber.App, v2 fiber.Router, deps Dependencies, eventBus appEvent.Bus, isrSvc *isr.Service) *appext.Service {
	store := infraext.NewAssetStore(deps.Config.Extension.RootDir)
	fetcher := infraext.NewGoGitFetcher(deps.Config.Extension.CloneTimeout, deps.Config.Extension.MaxRepoBytes)

	box, err := secretbox.NewFromSecret(deps.Config.Extension.SecretKey, "grtblog:extension-token:v1")
	if err != nil {
		log.Printf("[extension] secretbox disabled: %v", err)
	}

	repo := persistence.NewExtensionRepository(deps.DB)
	cfgRepo := persistence.NewSysConfigRepository(deps.DB)
	svc := appext.NewService(repo, fetcher, store, box, eventBus)
	svc.SetConfigRepository(cfgRepo)
	extHandler := handler.NewExtensionHandler(svc, store)

	// Public content-addressed immutable asset endpoint
	app.Get("/ext/:namespace/:nameAndDigest/*", extHandler.ServeAsset)

	// Public extension ID resolver for draft previews and WebSocket hot-updates
	v2.Get("/public/extensions/resolve", extHandler.ResolvePublic)
	// Public site-wide effects (client-only idle fetch, decoupled from SSR/ISR)
	v2.Get("/public/extensions/site-effects", extHandler.GetPublicSiteEffects)

	// Admin management endpoints
	identityRepo := persistence.NewIdentityRepository(deps.DB)
	adminTokenRepo := persistence.NewAdminTokenRepository(deps.DB)
	adminGroup := v2.Group("/admin", middleware.RequireAuth(deps.JWTManager, identityRepo, adminTokenRepo), middleware.RequireAdmin(identityRepo))

	adminGroup.Get("/extension-sources", extHandler.ListSources)
	adminGroup.Post("/extension-sources", extHandler.CreateSource)
	adminGroup.Put("/extension-sources/:id", extHandler.UpdateSource)
	adminGroup.Delete("/extension-sources/:id", extHandler.DeleteSource)
	adminGroup.Post("/extension-sources/:id/sync", extHandler.SyncSource)

	adminGroup.Get("/extensions/settings", extHandler.GetSettings)
	adminGroup.Put("/extensions/settings", extHandler.UpdateMode)
	adminGroup.Get("/extensions/site-effects", extHandler.GetSiteEffects)
	adminGroup.Put("/extensions/site-effects", extHandler.UpdateSiteEffects)
	adminGroup.Get("/extensions", extHandler.ListExtensions)
	adminGroup.Get("/extensions/catalog", extHandler.ListCatalog)
	adminGroup.Post("/extensions/check-updates", extHandler.CheckUpdates)
	adminGroup.Post("/extensions/install", extHandler.Install)
	adminGroup.Post("/extensions/:id/upgrade", extHandler.Upgrade)
	adminGroup.Post("/extensions/:id/rollback", extHandler.Rollback)
	adminGroup.Put("/extensions/:id/enabled", extHandler.SetEnabled)
	adminGroup.Delete("/extensions/:id", extHandler.Uninstall)

	isr.RegisterExtensionSubscribers(eventBus, isrSvc)
	return svc
}

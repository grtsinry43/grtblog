package router

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/grtsinry43/grtblog-v2/server/internal/app/adminnotification"
	"github.com/grtsinry43/grtblog-v2/server/internal/app/auth"
	"github.com/grtsinry43/grtblog-v2/server/internal/app/friendlink"
	mediaapp "github.com/grtsinry43/grtblog-v2/server/internal/app/media"
	domainmedia "github.com/grtsinry43/grtblog-v2/server/internal/domain/media"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/handler"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/middleware"
	"github.com/grtsinry43/grtblog-v2/server/internal/infra/persistence"
)

func registerUserRoutes(v2 fiber.Router, deps Dependencies, websiteInfoHandler *handler.WebsiteInfoHandler) {
	identityRepo := persistence.NewIdentityRepository(deps.DB)
	adminTokenRepo := persistence.NewAdminTokenRepository(deps.DB)
	authMiddleware := middleware.RequireAuth(deps.JWTManager, identityRepo, adminTokenRepo)
	adminMiddleware := middleware.RequireAdmin(identityRepo)

	oauthRepo := persistence.NewOAuthProviderRepository(deps.DB)
	var stateStore auth.StateStore
	if deps.Redis != nil {
		stateStore = auth.NewRedisStateStore(deps.Redis, deps.Config.Redis.Prefix)
	}
	authSvc := auth.NewService(identityRepo, oauthRepo, deps.JWTManager, stateStore, deps.Config.Auth)
	authHandler := handler.NewAuthHandler(authSvc, nil, nil, nil)
	authenticatedAuth := v2.Group("/auth", authMiddleware)
	authenticatedAuth.Get("/access-info", authHandler.AccessInfo)
	authenticatedAuth.Get("/profile", authHandler.Profile)
	authenticatedAuth.Put("/profile", authHandler.UpdateProfile)
	authenticatedAuth.Put("/password", authHandler.ChangePassword)
	authenticatedAuth.Get("/oauth-bindings", authHandler.ListOAuthBindings)
	authenticatedAuth.Post("/oauth-bindings/:provider/callback", authHandler.BindOAuth)
	authenticatedAuth.Delete("/oauth-bindings/:provider", authHandler.UnbindOAuth)

	friendLinkRepo := persistence.NewFriendLinkApplicationRepository(deps.DB)
	friendLinkSvc := friendlink.NewService(friendLinkRepo, deps.EventBus)
	friendLinkHandler := handler.NewFriendLinkHandler(friendLinkSvc, deps.SysConfig)
	friendLinks := v2.Group("/friend-links", authMiddleware)
	friendLinks.Post("/applications", friendLinkHandler.SubmitApplication)

	uploadRepo := persistence.NewUploadFileRepository(deps.DB)
	uploadSvc := mediaapp.NewService(uploadRepo, deps.Config.Backup.UploadDir, deps.EventBus, deps.MediaGate)
	uploadSvc.SetRedis(deps.Redis, deps.Config.Redis.Prefix)
	uploadSvc.SetReferenceReplacer(uploadRepo)
	uploadSvc.SetOrphanScanner(uploadRepo)
	uploadSvc.SetContentExtInfoStore(uploadRepo)
	if deps.ISR != nil {
		isrSvc := deps.ISR
		uploadSvc.SetReferencesReplacedHook(func(ctx context.Context, res *domainmedia.ReferenceReplaceResult) {
			if res == nil || res.TotalUpdated == 0 {
				return
			}
			var depKeys []string
			var urls []string
			if len(res.Articles) > 0 {
				depKeys = append(depKeys, "home:recent-posts", "post:list:page:*")
				urls = append(urls, "/", "/posts", "/posts/page/1")
				for _, a := range res.Articles {
					depKeys = append(depKeys, fmt.Sprintf("post:detail:%d", a.ID))
					if s := strings.TrimSpace(a.ShortURL); s != "" {
						urls = append(urls, "/posts/"+s)
					}
				}
			}
			if len(res.Moments) > 0 {
				depKeys = append(depKeys, "home:recent-moments", "moment:list:page:*")
				urls = append(urls, "/", "/moments")
				for _, m := range res.Moments {
					depKeys = append(depKeys, fmt.Sprintf("moment:detail:%d", m.ID))
					if detailURL, ok := isrSvc.MomentDetailURL(ctx, m.ShortURL); ok {
						urls = append(urls, detailURL)
					}
				}
			}
			if len(res.Pages) > 0 {
				for _, p := range res.Pages {
					depKeys = append(depKeys, fmt.Sprintf("page:detail:%d", p.ID))
					if s := strings.TrimPrefix(strings.TrimSpace(p.ShortURL), "/"); s != "" {
						urls = append(urls, "/"+s)
					}
				}
			}
			if len(res.Albums) > 0 {
				depKeys = append(depKeys, "album:list:page:*")
				urls = append(urls, "/albums")
				for _, al := range res.Albums {
					depKeys = append(depKeys, fmt.Sprintf("album:detail:%d", al.ID))
					urls = append(urls, isrSvc.AlbumURLs(ctx, al.ShortURL)...)
				}
			}
			if res.ThinkingCount > 0 {
				depKeys = append(depKeys, "thinking:list:page:*")
				urls = append(urls, "/", "/thinkings")
			}
			if res.FriendLinkCount > 0 {
				depKeys = append(depKeys, "friend:list")
				urls = append(urls, "/friends")
			}
			if res.SysConfigCount > 0 || res.UserCount > 0 {
				depKeys = append(depKeys, "layout:website-info")
			}
			if len(depKeys) > 0 || len(urls) > 0 {
				if err := isrSvc.Invalidate(ctx, depKeys, urls); err != nil {
					log.Printf("[media] ISR invalidate after URL replace failed: %v", err)
				}
			}
		})
	}
	uploadHandler := handler.NewUploadHandler(uploadSvc)
	v2.Post("/upload", authMiddleware, adminMiddleware, uploadHandler.UploadFile)
	v2.Get("/uploads", authMiddleware, adminMiddleware, uploadHandler.ListUploads)
	v2.Post("/uploads/sync", authMiddleware, adminMiddleware, uploadHandler.SyncUploads)
	v2.Post("/uploads/orphans/scan", authMiddleware, adminMiddleware, uploadHandler.ScanOrphans)
	v2.Post("/uploads/thumbnails/backfill", authMiddleware, adminMiddleware, uploadHandler.BackfillThumbnails)
	v2.Get("/uploads/jobs", authMiddleware, adminMiddleware, uploadHandler.ListUploadJobs)
	v2.Get("/uploads/jobs/:id", authMiddleware, adminMiddleware, uploadHandler.GetUploadJob)
	v2.Post("/uploads/jobs/:id/cancel", authMiddleware, adminMiddleware, uploadHandler.CancelUploadJob)
	v2.Post("/uploads/jobs/compress", authMiddleware, adminMiddleware, uploadHandler.StartCompressBatchJob)
	v2.Post("/uploads/jobs/sync", authMiddleware, adminMiddleware, uploadHandler.StartSyncJob)
	v2.Post("/uploads/jobs/ext-info-backfill", authMiddleware, adminMiddleware, uploadHandler.StartExtInfoBackfillJob)
	v2.Get("/upload/compress-preview/:token", authMiddleware, adminMiddleware, uploadHandler.GetCompressPreviewImage)
	v2.Put("/upload/:id", authMiddleware, adminMiddleware, uploadHandler.RenameUpload)
	v2.Post("/upload/:id/compress/preview", authMiddleware, adminMiddleware, uploadHandler.PreviewCompressUpload)
	v2.Post("/upload/:id/compress", authMiddleware, adminMiddleware, uploadHandler.CompressUpload)
	v2.Delete("/upload/:id", authMiddleware, adminMiddleware, uploadHandler.DeleteUpload)
	v2.Get("/upload/:id/download", authMiddleware, adminMiddleware, uploadHandler.DownloadUpload)

	adminNotificationRepo := persistence.NewAdminNotificationRepository(deps.DB)
	adminNotificationSvc := adminnotification.NewService(adminNotificationRepo, deps.EventBus)
	adminNotificationHandler := handler.NewAdminNotificationHandler(adminNotificationSvc)
	authenticatedNotifications := v2.Group("/notifications", authMiddleware)
	authenticatedNotifications.Get("", adminNotificationHandler.ListMine)
	authenticatedNotifications.Post("/:id/read", adminNotificationHandler.MarkRead)
	authenticatedNotifications.Post("/read-all", adminNotificationHandler.MarkAllRead)
}

package router

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/grtsinry43/grtblog-v2/server/internal/app/email"
	"github.com/grtsinry43/grtblog-v2/server/internal/app/sysconfig"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/handler"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/response"
	"github.com/grtsinry43/grtblog-v2/server/internal/infra/persistence"
)

func registerEmailPublicRoutes(v2 fiber.Router, deps Dependencies, sysCfgSvc *sysconfig.Service) {
	if sysCfgSvc == nil {
		return
	}
	emailRepo := persistence.NewEmailRepository(deps.DB)
	emailSender := email.NewSender(sysCfgSvc)
	emailSvc := email.NewService(emailRepo, emailSender, sysCfgSvc)
	emailHandler := handler.NewEmailTemplateHandler(emailSvc)

	public := v2.Group("/public/email")
	public.Get("/events", emailHandler.ListPublicEmailEvents)

	guarded := public.Group("", newSoftRateLimiter(deps, softLimiterConfig{
		Scope:      "email:subscription",
		Max:        20,
		Expiration: time.Minute,
		OnLimitReached: func(c *fiber.Ctx) {
			handler.Audit(c, "email.subscription.rate_limited", map[string]any{"ip": c.IP()})
		},
	}))
	guarded.Use(func(c *fiber.Ctx) error {
		blocked, err := sysCfgSvc.EmailSubscriptionBlockedIPs(c.Context())
		if err != nil {
			return err
		}
		ip := strings.TrimSpace(c.IP())
		for _, item := range blocked {
			if ip == strings.TrimSpace(item) {
				handler.Audit(c, "email.subscription.blocked_ip", map[string]any{"ip": ip})
				return response.NewBizErrorWithMsg(response.Unauthorized, "IP 已被限制访问")
			}
		}
		return c.Next()
	})
	guarded.Post("/subscriptions", emailHandler.SubscribeEmail)
	guarded.Post("/subscriptions/unsubscribe", emailHandler.UnsubscribeEmail)
}

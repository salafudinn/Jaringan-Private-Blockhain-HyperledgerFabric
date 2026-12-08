package server

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"supplychain-webapp/internal/config"
	"supplychain-webapp/internal/handler"
	"supplychain-webapp/internal/service"
	"supplychain-webapp/internal/web"
)

// New builds and configures the Fiber application with security middleware, API routes, and embedded SPA assets.
func New(cfg config.Config, svc *service.SupplyChainService, logger *slog.Logger) *fiber.App {
	fiberCfg := fiber.Config{
		AppName:               "SupplyChain Ledger (Go Fiber)",
		BodyLimit:             int(cfg.MaxUploadBytes) + 1024*1024,
		ReadTimeout:           30 * time.Second,
		WriteTimeout:          30 * time.Second,
		IdleTimeout:           60 * time.Second,
		DisableStartupMessage: true,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			msg := "internal server error"
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
				if code < 500 {
					msg = e.Message
				}
			}
			if code >= 500 {
				logger.Error("unhandled fiber error", "path", c.Path(), "status", code, "error", err)
			}
			return c.Status(code).JSON(fiber.Map{
				"error": msg,
				"code":  "HTTP_ERROR",
			})
		},
	}

	if cfg.TrustedProxyHeaders {
		fiberCfg.EnableTrustedProxyCheck = true
		fiberCfg.ProxyHeader = fiber.HeaderXForwardedFor
	}

	app := fiber.New(fiberCfg)

	app.Use(recover.New())
	app.Use(handler.SecurityHeaders())
	app.Use(handler.CORS(cfg.CORSAllowOrigins))

	apiHandler := handler.NewAPIHandler(cfg, svc, logger)
	writeGuard := handler.OptionalWriteAPIKey(cfg.WriteAPIKey)

	api := app.Group("/api", handler.RateLimiter(cfg))
	api.Get("/health", apiHandler.Health)
	api.Get("/meta", apiHandler.Meta)
	api.Get("/items", apiHandler.ListItems)
	api.Get("/items/:id", apiHandler.GetItem)
	api.Get("/items/:id/history", apiHandler.GetItemHistory)
	api.Post("/items", writeGuard, apiHandler.CreateItem)
	api.Post("/items/:id/transfer", writeGuard, apiHandler.TransferItem)
	api.Post("/items/:id/status", writeGuard, apiHandler.UpdateStatus)
	api.Post("/items/:id/verify", apiHandler.VerifyItem)
	api.Get("/ipfs/:cid", apiHandler.GetIPFSObject)

	// Return structured JSON 404 for unknown /api/* routes instead of serving SPA HTML.
	api.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "API endpoint not found",
			"code":  "NOT_FOUND",
		})
	})

	app.Use("/", filesystem.New(filesystem.Config{
		Next: func(c *fiber.Ctx) bool {
			return strings.HasPrefix(c.Path(), "/api")
		},
		Root:         http.FS(web.DistFS),
		PathPrefix:   "dist",
		Browse:       false,
		Index:        "index.html",
		NotFoundFile: "index.html",
	}))

	return app
}

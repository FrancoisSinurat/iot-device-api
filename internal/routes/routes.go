package routes

import (
	"iot-device-api/internal/domain"
	"iot-device-api/internal/handler"
	"iot-device-api/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

// Handlers bundles all HTTP handlers for dependency injection.
type Handlers struct {
	Auth     *handler.AuthHandler
	User     *handler.UserHandler
	Device   *handler.DeviceHandler
	Location *handler.LocationHandler
}

// Register wires all routes onto the given Fiber app.
func Register(app *fiber.App, h Handlers, jwtSecret string, log *zap.Logger) {
	// global middleware
	app.Use(middleware.RequestLogger(log))
	app.Use(middleware.Metrics())

	// ── System endpoints ────────────────────────────────────────────────────────

	// Prometheus metrics
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// OpenAPI 3 spec (Postman: Import → OpenAPI from URL; Swagger Editor: File → Import URL)
	app.Get("/openapi.yaml", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "application/yaml; charset=utf-8")
		return c.SendFile("./docs/swagger.yaml")
	})

	api := app.Group("/api/v1")

	// ── Auth (public) ──────────────────────────────────────────────────────────
	auth := api.Group("/auth")
	auth.Post("/login", h.Auth.Login)

	// ── Protected routes ───────────────────────────────────────────────────────
	protected := api.Group("", middleware.JWT(jwtSecret))

	// current user profile
	protected.Get("/auth/me", h.Auth.Me)

	// ── Users (admin only) ─────────────────────────────────────────────────────
	users := protected.Group("/users", middleware.RequireRole(domain.RoleAdmin))
	users.Get("/", h.User.List)
	users.Get("/:id", h.User.Get)
	users.Post("/", h.User.Create)
	users.Put("/:id", h.User.Update)
	users.Delete("/:id", h.User.Delete)

	// ── Devices (all authenticated users, location-isolated) ───────────────────
	devices := protected.Group("/devices")
	devices.Get("/", h.Device.List)
	devices.Get("/:id", h.Device.Get)
	devices.Post("/", h.Device.Create)
	devices.Put("/:id", h.Device.Update)
	devices.Delete("/:id", h.Device.Delete)

	// ── Locations (admin write, all authenticated read) ────────────────────────
	locations := protected.Group("/locations")
	locations.Get("/", h.Location.List)
	locations.Get("/:id", h.Location.Get)
	locations.Post("/", middleware.RequireRole(domain.RoleAdmin), h.Location.Create)
	locations.Put("/:id", middleware.RequireRole(domain.RoleAdmin), h.Location.Update)
	locations.Delete("/:id", middleware.RequireRole(domain.RoleAdmin), h.Location.Delete)
}

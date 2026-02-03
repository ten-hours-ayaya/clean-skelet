package restapi

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/swagger/v2"
	"github.com/ten-hours-ayaya/clean-skelet/config"
	_ "github.com/ten-hours-ayaya/clean-skelet/docs"
	"github.com/ten-hours-ayaya/clean-skelet/pkg/logger"
)

// Swagger spec:
//
//	@title			Fiber Swaggo Example API
//	@version		1.0
//	@description	This is a sample swagger for Fiber
//	@host			localhost:8080
//	@BasePath		/api/v1
func NewRouter(app *fiber.App, cfg *config.Config, l logger.Interface) {
	// TODO: Register global middlewares

	if cfg.Swagger.Enabled {
		app.Get("/swagger/*", swagger.HandlerDefault)
	}

	// Health Check
	app.Get("/healthz", func(ctx fiber.Ctx) error {
		return ctx.SendStatus(http.StatusOK)
	})

	// apiV1Group := app.Group("/api/v1")
	// {
	// 	v1.New(apiV1Group, l)
	// }
}

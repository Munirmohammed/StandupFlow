package http

import (
    "standupflow/internal/auth"
    "standupflow/internal/config"
    "standupflow/internal/draft"
    "standupflow/internal/output"
    "standupflow/internal/team"
    "standupflow/internal/models"
    "standupflow/internal/services"
    "standupflow/internal/storage"
    "standupflow/internal/middleware"

    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/cors"
    "github.com/gofiber/fiber/v2/middleware/session"
    "github.com/gofiber/fiber/v2/middleware/logger"
    "github.com/gofiber/fiber/v2/middleware/recover"
)

func NewRouter(cfg config.Config) (*fiber.App, error) {
    app := fiber.New()
    app.Use(recover.New())
    app.Use(logger.New())
    app.Use(cors.New(cors.Config{AllowOrigins: cfg.FrontendOrigin, AllowCredentials: true}))
    store := session.New()
    app.Use(middleware.WithSession(store))

    db := storage.DB()
    if err := db.AutoMigrate(&models.User{}, &models.IntegrationToken{}, &models.Draft{}); err != nil {
        return nil, err
    }

    app.Get("/api/health", func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{"status": "ok"})
    })

    auth.RegisterGitHubRoutes(app, store, cfg)
    services.RegisterIntegrationRoutes(app, cfg)
    draft.RegisterDraftRoutes(app, cfg)
    output.RegisterOutputRoutes(app, cfg)
    team.RegisterTeamRoutes(app, cfg)

    return app, nil
}
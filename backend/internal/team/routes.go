package team

import (
    "standupflow/internal/config"
    "standupflow/internal/models"
    "standupflow/internal/storage"

    "github.com/gofiber/fiber/v2"
)

func RegisterTeamRoutes(app *fiber.App, cfg config.Config) {
    app.Post("/api/user/settings", func(c *fiber.Ctx) error {
        var body struct{ ShareAggregates bool }
        if err := c.BodyParser(&body); err != nil { return c.Status(400).JSON(fiber.Map{"error":"bad body"}) }
        var uid uint
        if v := c.Locals("uid"); v != nil { if u64, ok := v.(uint); ok { uid = u64 } }
        var u models.User
        _ = storage.DB().First(&u, uid).Error
        u.ShareAggregates = body.ShareAggregates
        _ = storage.DB().Save(&u).Error
        return c.JSON(fiber.Map{"status":"ok"})
    })

    app.Get("/api/team/summary", func(c *fiber.Ctx) error {
        type Row struct{ Day string; Count int }
        rows := []Row{}
        storage.DB().Raw("SELECT date(drafts.created_at) as day, count(*) as count FROM drafts JOIN users ON drafts.user_id = users.id WHERE users.share_aggregates = 1 GROUP BY day ORDER BY day DESC LIMIT 30").Scan(&rows)
        return c.JSON(rows)
    })
}
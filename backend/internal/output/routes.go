package output

import (
    "standupflow/internal/config"
    "standupflow/internal/models"
    "standupflow/internal/storage"
    "standupflow/internal/crypto"

    "github.com/gofiber/fiber/v2"
)

func RegisterOutputRoutes(app *fiber.App, cfg config.Config) {
    app.Post("/api/output/slack", func(c *fiber.Ctx) error {
        var body struct{ DraftID uint; Content string; Webhook string; DeleteAfter bool }
        if err := c.BodyParser(&body); err != nil { return c.Status(400).JSON(fiber.Map{"error":"bad body"}) }
        content := body.Content
        if content == "" {
            var d models.Draft
            _ = storage.DB().First(&d, body.DraftID).Error
            content = d.Content
        }
        webhook := body.Webhook
        if webhook == "" {
            var uid uint
            if v := c.Locals("uid"); v != nil { if u64, ok := v.(uint); ok { uid = u64 } }
            var tok models.IntegrationToken
            if err := storage.DB().Where("user_id = ? AND provider = ?", uid, "slack").First(&tok).Error; err == nil {
                aead, err := crypto.AEADFromConfig(cfg)
                if err == nil {
                    pt, err := crypto.Decrypt(aead, tok.EncToken)
                    if err == nil { webhook = string(pt) }
                }
            }
        }
        _ = PostSlack(cfg, webhook, content)
        if body.DeleteAfter && body.DraftID != 0 {
            _ = storage.DB().Delete(&models.Draft{}, body.DraftID).Error
        }
        return c.JSON(fiber.Map{"status":"ok"})
    })
}
package services

import (
    "time"

    "standupflow/internal/config"
    "standupflow/internal/crypto"
    "standupflow/internal/models"
    "standupflow/internal/storage"

    "github.com/gofiber/fiber/v2"
)

func RegisterIntegrationRoutes(app *fiber.App, cfg config.Config) {
    app.Post("/api/integrations/jira", func(c *fiber.Ctx) error {
        var body struct{ BaseURL, Email, Token string }
        if err := c.BodyParser(&body); err != nil { return c.Status(400).JSON(fiber.Map{"error":"bad body"}) }
        aead, err := crypto.AEADFromConfig(cfg)
        if err != nil { return c.Status(500).JSON(fiber.Map{"error":"crypto"}) }
        token := body.BaseURL + "|" + body.Email + "|" + body.Token
        enc, err := crypto.Encrypt(aead, []byte(token))
        if err != nil { return c.Status(500).JSON(fiber.Map{"error":"encrypt"}) }
        var uid uint
        uidv := c.Locals("uid")
        if u64, ok := uidv.(uint); ok { uid = u64 }
        it := models.IntegrationToken{UserID: uid, Provider: "jira", EncToken: enc}
        db := storage.DB()
        _ = db.Where("user_id = ? AND provider = ?", uid, "jira").Delete(&models.IntegrationToken{})
        _ = db.Create(&it).Error
        return c.JSON(fiber.Map{"status":"ok"})
    })

    app.Post("/api/integrations/linear", func(c *fiber.Ctx) error {
        var body struct{ Token string }
        if err := c.BodyParser(&body); err != nil { return c.Status(400).JSON(fiber.Map{"error":"bad body"}) }
        aead, err := crypto.AEADFromConfig(cfg)
        if err != nil { return c.Status(500).JSON(fiber.Map{"error":"crypto"}) }
        enc, err := crypto.Encrypt(aead, []byte(body.Token))
        if err != nil { return c.Status(500).JSON(fiber.Map{"error":"encrypt"}) }
        var uid uint
        uidv := c.Locals("uid")
        if u64, ok := uidv.(uint); ok { uid = u64 }
        it := models.IntegrationToken{UserID: uid, Provider: "linear", EncToken: enc}
        db := storage.DB()
        _ = db.Where("user_id = ? AND provider = ?", uid, "linear").Delete(&models.IntegrationToken{})
        _ = db.Create(&it).Error
        return c.JSON(fiber.Map{"status":"ok"})
    })

    app.Post("/api/integrations/github/activity", func(c *fiber.Ctx) error {
        var body struct{ Login string }
        if err := c.BodyParser(&body); err != nil { return c.Status(400).JSON(fiber.Map{"error":"bad body"}) }
        db := storage.DB()
        var uid uint
        if v := c.Locals("uid"); v != nil {
            if u64, ok := v.(uint); ok { uid = u64 }
        }
        var tok models.IntegrationToken
        if err := db.Where("provider = ? AND user_id = ?", "github", uid).First(&tok).Error; err != nil { return c.Status(404).JSON(fiber.Map{"error":"token"}) }
        aead, err := crypto.AEADFromConfig(cfg)
        if err != nil { return c.Status(500).JSON(fiber.Map{"error":"crypto"}) }
        pt, err := crypto.Decrypt(aead, tok.EncToken)
        if err != nil { return c.Status(500).JSON(fiber.Map{"error":"decrypt"}) }
        gh := GitHubClient{Token: string(pt)}
        items, _ := gh.Aggregate(body.Login, time.Now().Add(-24*time.Hour))
        return c.JSON(items)
    })

    app.Post("/api/integrations/slack", func(c *fiber.Ctx) error {
        var body struct{ Webhook string }
        if err := c.BodyParser(&body); err != nil { return c.Status(400).JSON(fiber.Map{"error":"bad body"}) }
        aead, err := crypto.AEADFromConfig(cfg)
        if err != nil { return c.Status(500).JSON(fiber.Map{"error":"crypto"}) }
        enc, err := crypto.Encrypt(aead, []byte(body.Webhook))
        if err != nil { return c.Status(500).JSON(fiber.Map{"error":"encrypt"}) }
        var uid uint
        uidv := c.Locals("uid")
        if u64, ok := uidv.(uint); ok { uid = u64 }
        it := models.IntegrationToken{UserID: uid, Provider: "slack", EncToken: enc}
        db := storage.DB()
        _ = db.Where("user_id = ? AND provider = ?", uid, "slack").Delete(&models.IntegrationToken{})
        _ = db.Create(&it).Error
        return c.JSON(fiber.Map{"status":"ok"})
    })
}
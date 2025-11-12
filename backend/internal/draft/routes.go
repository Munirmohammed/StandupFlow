package draft

import (
    "encoding/json"
    "net/http"
    "time"

    "standupflow/internal/config"
    "standupflow/internal/crypto"
    "standupflow/internal/models"
    "standupflow/internal/services"
    "standupflow/internal/storage"

    "github.com/gofiber/fiber/v2"
)

func RegisterDraftRoutes(app *fiber.App, cfg config.Config) {
    app.Get("/api/drafts", func(c *fiber.Ctx) error {
        var uid uint
        if v := c.Locals("uid"); v != nil {
            if u64, ok := v.(uint); ok { uid = u64 }
        }
        var ds []models.Draft
        db := storage.DB()
        _ = db.Where("user_id = ?", uid).Order("created_at desc").Find(&ds).Error
        return c.JSON(ds)
    })

    app.Post("/api/drafts/generate", func(c *fiber.Ctx) error {
        db := storage.DB()
        var uid uint
        if v := c.Locals("uid"); v != nil {
            if u64, ok := v.(uint); ok { uid = u64 }
        }
        var tok models.IntegrationToken
        if err := db.Where("provider = ? AND user_id = ?", "github", uid).First(&tok).Error; err != nil { return c.Status(400).JSON(fiber.Map{"error":"missing github token"}) }
        aead, err := crypto.AEADFromConfig(cfg)
        if err != nil { return c.Status(500).JSON(fiber.Map{"error":"crypto"}) }
        pt, err := crypto.Decrypt(aead, tok.EncToken)
        if err != nil { return c.Status(500).JSON(fiber.Map{"error":"decrypt"}) }
        var user struct{ Login string }
        cl := &http.Client{Timeout: 10 * time.Second}
        req, _ := http.NewRequest("GET", "https://api.github.com/user", nil)
        req.Header.Set("Authorization", "Bearer "+string(pt))
        req.Header.Set("Accept", "application/vnd.github+json")
        resp, err := cl.Do(req)
        if err != nil { return c.Status(500).JSON(fiber.Map{"error":"user"}) }
        defer resp.Body.Close()
        if err := json.NewDecoder(resp.Body).Decode(&user); err != nil { user.Login = "" }
        gh := services.GitHubClient{Token: string(pt)}
        items, _ := gh.Aggregate(user.Login, time.Now().Add(-24*time.Hour))

        var jiraTok models.IntegrationToken
        var jiraItems []services.ActivityItem
        if err := db.Where("provider = ? AND user_id = ?", "jira", uid).First(&jiraTok).Error; err == nil {
            jt, err := crypto.Decrypt(aead, jiraTok.EncToken)
            if err == nil {
                parts := string(jt)
                var baseURL, email, token string
                for i, p := range split3(parts) {
                    if i == 0 { baseURL = p } else if i == 1 { email = p } else { token = p }
                }
                jc := services.JiraClient{BaseURL: baseURL, Email: email, Token: token}
                jiraItems, _ = jc.UpdatedSince(time.Now().Add(-24*time.Hour))
            }
        }

        var linearTok models.IntegrationToken
        var linearItems []services.ActivityItem
        if err := db.Where("provider = ? AND user_id = ?", "linear", uid).First(&linearTok).Error; err == nil {
            lt, err := crypto.Decrypt(aead, linearTok.EncToken)
            if err == nil {
                lc := services.LinearClient{Token: string(lt)}
                linearItems, _ = lc.UpdatedSince(time.Now().Add(-24*time.Hour))
            }
        }

        items = append(items, jiraItems...)
        items = append(items, linearItems...)
        content := Generate(items)
        d := models.Draft{UserID: uid, Content: content}
        _ = db.Create(&d).Error
        return c.JSON(d)
    })

    app.Put("/api/drafts/:id", func(c *fiber.Ctx) error {
        id := c.Params("id")
        var body struct{ Content string }
        if err := c.BodyParser(&body); err != nil { return c.Status(400).JSON(fiber.Map{"error":"bad body"}) }
        db := storage.DB()
        var d models.Draft
        _ = db.First(&d, id).Error
        d.Content = body.Content
        _ = db.Save(&d).Error
        return c.JSON(d)
    })

    app.Delete("/api/drafts/:id", func(c *fiber.Ctx) error {
        id := c.Params("id")
        db := storage.DB()
        _ = db.Delete(&models.Draft{}, id).Error
        return c.JSON(fiber.Map{"status":"ok"})
    })
}

func split3(s string) []string {
    out := make([]string, 0, 3)
    cur := ""
    for i := 0; i < len(s); i++ {
        if s[i] == '|' { out = append(out, cur); cur = "" } else { cur += string(s[i]) }
    }
    out = append(out, cur)
    return out
}
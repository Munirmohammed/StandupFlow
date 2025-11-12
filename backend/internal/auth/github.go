package auth

import (
    "context"
    "crypto/rand"
    "encoding/hex"
    "fmt"
    "encoding/json"
    "net/http"
    "time"

    "standupflow/internal/config"
    "standupflow/internal/crypto"
    "standupflow/internal/models"
    "standupflow/internal/storage"

    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/session"
    "golang.org/x/oauth2"
    "golang.org/x/oauth2/github"
    "gorm.io/gorm"
)

func oauth(cfg config.Config) *oauth2.Config {
    return &oauth2.Config{
        ClientID:     cfg.GitHubClientID,
        ClientSecret: cfg.GitHubClientSecret,
        RedirectURL:  cfg.GitHubCallbackURL,
        Scopes:       []string{"read:user", "repo"},
        Endpoint:     github.Endpoint,
    }
}

func RegisterGitHubRoutes(app *fiber.App, store *session.Store, cfg config.Config) {
    app.Get("/api/auth/github/login", func(c *fiber.Ctx) error {
        sb := make([]byte, 16)
        _, _ = rand.Read(sb)
        state := hex.EncodeToString(sb)
        sess, _ := store.Get(c)
        sess.Set("oauth_state", state)
        _ = sess.Save()
        url := oauth(cfg).AuthCodeURL(state, oauth2.AccessTypeOnline)
        return c.Redirect(url, http.StatusFound)
    })

    app.Get("/api/auth/github/callback", func(c *fiber.Ctx) error {
        sess, _ := store.Get(c)
        expected := sess.Get("oauth_state")
        if expectedStr, ok := expected.(string); ok {
            if c.Query("state") != expectedStr {
                return c.Status(400).JSON(fiber.Map{"error": "invalid state"})
            }
        }
        code := c.Query("code")
        if code == "" {
            return c.Status(400).JSON(fiber.Map{"error": "missing code"})
        }
        ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
        defer cancel()
        token, err := oauth(cfg).Exchange(ctx, code)
        if err != nil {
            return c.Status(500).JSON(fiber.Map{"error": "exchange failed"})
        }
        cl := oauth(cfg).Client(ctx, token)
        req, _ := http.NewRequest("GET", "https://api.github.com/user", nil)
        resp, err := cl.Do(req)
        if err != nil {
            return c.Status(500).JSON(fiber.Map{"error": "user fetch failed"})
        }
        defer resp.Body.Close()
        var ghUser struct {
            ID        int64  `json:"id"`
            Login     string `json:"login"`
            Name      string `json:"name"`
            AvatarURL string `json:"avatar_url"`
        }
        if err := json.NewDecoder(resp.Body).Decode(&ghUser); err != nil {
            return c.Status(500).JSON(fiber.Map{"error": "decode failed"})
        }

        db := storage.DB()
        u := models.User{GitHubID: fmt.Sprintf("%d", ghUser.ID), Name: ghUser.Name, AvatarURL: ghUser.AvatarURL}
        var existing models.User
        tx := db.Where("git_hub_id = ?", u.GitHubID).First(&existing)
        if tx.Error != nil {
            if tx.Error == gorm.ErrRecordNotFound {
                if err := db.Create(&u).Error; err != nil {
                    return c.Status(500).JSON(fiber.Map{"error": "user save failed"})
                }
            } else {
                return c.Status(500).JSON(fiber.Map{"error": "db error"})
            }
        } else {
            u = existing
            u.Name = ghUser.Name
            u.AvatarURL = ghUser.AvatarURL
            _ = db.Save(&u).Error
        }

        aead, err := crypto.AEADFromConfig(cfg)
        if err != nil {
            return c.Status(500).JSON(fiber.Map{"error": "crypto init failed"})
        }
        enc, err := crypto.Encrypt(aead, []byte(token.AccessToken))
        if err != nil {
            return c.Status(500).JSON(fiber.Map{"error": "encrypt failed"})
        }
        it := models.IntegrationToken{UserID: u.ID, Provider: "github", EncToken: enc}
        var existingTok models.IntegrationToken
        tx = db.Where("user_id = ? AND provider = ?", u.ID, "github").First(&existingTok)
        if tx.Error != nil {
            _ = db.Create(&it).Error
        } else {
            existingTok.EncToken = enc
            existingTok.UpdatedAt = time.Now()
            _ = db.Save(&existingTok).Error
        }

        sess, _ := store.Get(c)
        sess.Set("uid", u.ID)
        _ = sess.Save()
        return c.Redirect("/", http.StatusFound)
    })
}
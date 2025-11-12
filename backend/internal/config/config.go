package config

import (
    "os"
)

type Config struct {
    Port               string
    EncryptionKey      string
    GitHubClientID     string
    GitHubClientSecret string
    GitHubCallbackURL  string
    SlackWebhookURL    string
    FrontendOrigin     string
}

func Load() Config {
    return Config{
        Port:               get("PORT", "8080"),
        EncryptionKey:      get("ENCRYPTION_KEY", ""),
        GitHubClientID:     get("GITHUB_CLIENT_ID", ""),
        GitHubClientSecret: get("GITHUB_CLIENT_SECRET", ""),
        GitHubCallbackURL:  get("GITHUB_OAUTH_CALLBACK_URL", ""),
        SlackWebhookURL:    get("SLACK_WEBHOOK_URL", ""),
        FrontendOrigin:     get("FRONTEND_ORIGIN", "http://localhost:3000"),
    }
}

func get(k, def string) string {
    v := os.Getenv(k)
    if v == "" {
        return def
    }
    return v
}
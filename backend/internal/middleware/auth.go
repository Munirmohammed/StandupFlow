package middleware

import (
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/session"
)

func WithSession(store *session.Store) fiber.Handler {
    return func(c *fiber.Ctx) error {
        sess, err := store.Get(c)
        if err == nil {
            if v := sess.Get("uid"); v != nil {
                c.Locals("uid", v)
            }
        }
        return c.Next()
    }
}
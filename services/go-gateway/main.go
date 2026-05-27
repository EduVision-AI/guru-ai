package main

import (
    "github.com/gofiber/fiber/v2"
)

func main() {
    app := fiber.New()

    // Simple route
    app.Get("/", func(c *fiber.Ctx) error {
        return c.SendString("Guru AI Gateway is running 🚀")
    })

    // Start server
    app.Listen(":8000")
}

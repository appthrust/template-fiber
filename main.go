package main

import (
	"os"

	"github.com/gofiber/fiber/v2"
)

func status(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"service": "fiber", "databaseConfigured": os.Getenv("DATABASE_URL") != ""})
}

func main() {
	app := fiber.New()
	app.Get("/", status)
	app.Get("/healthz", status)
	if err := app.Listen(":8080"); err != nil {
		panic(err)
	}
}

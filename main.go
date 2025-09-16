package main

import (
	"log"

	"fiber-pg/db/migrations"
	"fiber-pg/lib"
	"fiber-pg/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	PORT := lib.GetEnvPort()
	migrations.MigrateDB()
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(&lib.JSONResponse{
			Error:   false,
			Data:    nil,
			Message: "OK",
		})
	})
	routes.Authentification(app)
	log.Fatal(app.Listen(":" + PORT))
}

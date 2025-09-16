package routes

import (
	"fiber-pg/controller"

	"github.com/gofiber/fiber/v2"
)

func Authentification(route *fiber.App) {
	route.Post("/api/v1/auth/register", controller.RegisterUser)
	route.Post("/api/v1/auth/login", controller.LoginUser)
	route.Get("/api/v1/auth/current-user", controller.GetCurrentUser)
}

package routes

import (
    "github.com/gofiber/fiber/v2"
    "belajar-fiber-api/controllers"
)

func SetupRoutes(app *fiber.App) {
    app.Get("/users", controllers.GetUsers)
    app.Post("/users", controllers.CreateUser)
}

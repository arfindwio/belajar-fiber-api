package routes

import (
    "belajar-fiber-api/controllers"

    "github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
    api := app.Group("/api")

    users := api.Group("/users")
    users.Post("/", controllers.CreateUser)
    users.Get("/", controllers.GetUsers)
    users.Get("/:id", controllers.GetUser)
    users.Put("/:id", controllers.UpdateUser)
    users.Delete("/:id", controllers.DeleteUser)
}

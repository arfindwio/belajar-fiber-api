package main

import (
    "belajar-fiber-api/config"
    "belajar-fiber-api/models"
    "belajar-fiber-api/routes"

    "github.com/gofiber/fiber/v2"
)

func main() {
    app := fiber.New()

    config.ConnectDB()
    models.MigrateUsers()

    routes.SetupRoutes(app)

    app.Listen(":8000")
}

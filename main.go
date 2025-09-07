package main

import (
    "github.com/gofiber/fiber/v2"
    "belajar-fiber-api/config"
    "belajar-fiber-api/routes"
    "belajar-fiber-api/models"
)

func main() {
    app := fiber.New()

    config.ConnectDB()
    models.MigrateUsers()

    routes.SetupRoutes(app)

    app.Listen(":3000")
}

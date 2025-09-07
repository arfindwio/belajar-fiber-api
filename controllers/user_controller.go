package controllers

import (
    "github.com/gofiber/fiber/v2"
    "belajar-fiber-api/models"
)

func GetUsers(c *fiber.Ctx) error {
    users, err := models.GetAllUsers()
    if err != nil {
        return c.Status(500).JSON(fiber.Map{
            "error": "Failed to get users",
        })
    }
    return c.JSON(users)
}

func CreateUser(c *fiber.Ctx) error {
    user := new(models.User)
    if err := c.BodyParser(user); err != nil {
        return c.Status(400).JSON(fiber.Map{
            "error": "Cannot parse JSON",
        })
    }

    if err := models.CreateUser(user); err != nil {
        return c.Status(500).JSON(fiber.Map{
            "error": "Failed to create user",
        })
    }

    return c.JSON(user)
}

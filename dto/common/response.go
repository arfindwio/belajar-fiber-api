package common

import "github.com/gofiber/fiber/v2"

type Response[T any] struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

func Success[T any](c *fiber.Ctx, statusCode int, message string, data T) error {
	return c.Status(statusCode).JSON(Response[T]{
		Status:  true,
		Message: message,
		Data:    data,
	})
}

func Error(c *fiber.Ctx, statusCode int, message string) error {
	return c.Status(statusCode).JSON(fiber.Map{
		"status":  false,
		"message": message,
		"data":    nil,
	})
}

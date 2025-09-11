package controllers

import (
	"belajar-fiber-api/config"
	"belajar-fiber-api/dto/common"
	dto "belajar-fiber-api/dto/user"
	"belajar-fiber-api/models"

	"github.com/gofiber/fiber/v2"
    "gorm.io/gorm"
)

func GetUsers(c *fiber.Ctx) error {
	var users []models.User
	if err := config.DB.Find(&users).Error; err != nil {
		return common.Error(c, fiber.StatusInternalServerError, "Failed to get users")
	}

	responses := make([]dto.UserResponse, len(users))
	for i, u := range users {
		responses[i] = dto.FromModel(u)
	}

	return common.Success[[]dto.UserResponse](c, fiber.StatusOK, "success", responses)
}

func GetUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User

	if err := config.DB.First(&user, id).Error; err != nil {
		return common.Error(c, fiber.StatusNotFound, "User not found")
	}

	return common.Success[dto.UserResponse](c, fiber.StatusOK, "success", dto.FromModel(user))
}

func CreateUser(c *fiber.Ctx) error {
    var input dto.CreateUserRequest
    if err := c.BodyParser(&input); err != nil {
        return common.Error(c, fiber.StatusBadRequest, "Invalid request")
    }

    var userWithEmail models.User
    err := config.DB.Unscoped().Where("email = ?", input.Email).First(&userWithEmail).Error
    if err == nil {
        return common.Error(c, fiber.StatusBadRequest, "Email is already registered")
    } else if err != gorm.ErrRecordNotFound {
        return common.Error(c, fiber.StatusInternalServerError, "Database error")
    }

    user := models.User{
        Name:     input.Name,
        Email:    input.Email,
        Password: input.Password,
        Address:  input.Address,
    }

    if err := config.DB.Create(&user).Error; err != nil {
        return common.Error(c, fiber.StatusInternalServerError, "Failed to create user")
    }

    return common.Success[dto.UserResponse](c, fiber.StatusCreated, "success", dto.FromModel(user))
}


func UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User

	if err := config.DB.First(&user, id).Error; err != nil {
		return common.Error(c, fiber.StatusNotFound, "User not found")
	}

	var input dto.UpdateUserRequest
	if err := c.BodyParser(&input); err != nil {
		return common.Error(c, fiber.StatusBadRequest, "Invalid request")
	}

	user.Name = input.Name
	user.Email = input.Email
	user.Address = input.Address

	if err := config.DB.Save(&user).Error; err != nil {
		return common.Error(c, fiber.StatusInternalServerError, "Failed to update user")
	}

	return common.Success[dto.UserResponse](c, fiber.StatusOK, "success", dto.FromModel(user))
}

func DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User

	if err := config.DB.First(&user, id).Error; err != nil {
		return common.Error(c, fiber.StatusNotFound, "User not found")
	}

	if err := config.DB.Delete(&user).Error; err != nil {
		return common.Error(c, fiber.StatusInternalServerError, "Failed to delete user")
	}

    return common.Success[interface{}](c, fiber.StatusOK, "User deleted successfully", nil)

}

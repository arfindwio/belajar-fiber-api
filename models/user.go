package models

import "gorm.io/gorm"

type User struct {
    gorm.Model
    Name string `json:"name"`
}

func MigrateUsers() {
    config.DB.AutoMigrate(&User{})
}

func CreateUser(user *User) error {
    result := config.DB.Create(user)
    return result.Error
}

func GetAllUsers() ([]User, error) {
    var users []User
    result := config.DB.Find(&users)
    return users, result.Error
}

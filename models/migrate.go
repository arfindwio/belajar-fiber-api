package models

import "belajar-fiber-api/config"

func MigrateUsers() {
	config.DB.AutoMigrate(&User{})
}

package database

import (
	"log"

	"go_auth/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := "root:admin@tcp(127.0.0.1:3306)/go_auth?charset=utf8mb4&parseTime=True&loc=Local"

	connection, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Could not connect to the database ❌", err)
	}

	DB = connection
	log.Println("Database connected ✅")

	// Auto migrate
	if err := DB.AutoMigrate(&models.User{}); err != nil {
		log.Fatal("Auto migration failed ❌", err)
	}
}

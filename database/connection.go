package database

import (
	"fmt"
	"github-webhook/models"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_SSLMODE"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Database connection failed:", err)
	}

	// Verify the actual database connection.
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Failed to get database connection:", err)
	}

	if err := sqlDB.Ping(); err != nil {
		log.Fatal("PostgreSQL ping failed:", err)
	}

	DB = db

	log.Println("PostgreSQL connected successfully")
}

func MigrateDB() {

	err := DB.AutoMigrate(&models.WebhookEvent{})

	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	log.Println("Webhook events table created successfully")
}

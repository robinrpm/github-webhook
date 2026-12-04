package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                string
	GithubWebhookSecret string
}

func LoadConfig() *Config {

	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	return &Config{
		Port:                getEnv("PORT", "8080"),
		GithubWebhookSecret: getEnv("GITHUB_WEBHOOK_SECRET", ""),
	}
}

func getEnv(key, fallback string) string {

	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}

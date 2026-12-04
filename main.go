package main

import (
	"fmt"
	"log"

	"github-webhook/config"
	"github-webhook/database"
	"github-webhook/handler"

	"github.com/gin-gonic/gin"
)

func main() {

	// Load configuration
	cfg := config.LoadConfig()

	if cfg.GithubWebhookSecret == "" {
		log.Fatal("GITHUB_WEBHOOK_SECRET is missing")
	}
	database.ConnectDB()
	database.MigrateDB()

	// Create Gin router
	router := gin.Default()

	// Webhook endpoint
	router.POST(
		"/webhook/github",
		handler.VerifyGitHubSignature(cfg.GithubWebhookSecret),
		handler.GitHubWebhookHandler,
	)

	// Start server
	serverAddress := ":" + cfg.Port

	fmt.Println("GitHub Webhook Server Started")
	fmt.Println("Listening on:", serverAddress)

	err := router.Run(serverAddress)

	if err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

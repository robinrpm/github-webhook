package main

import (
	"fmt"
	"log"

	"github-webhook/config"
	"github-webhook/handler"

	"github.com/gin-gonic/gin"
)

func main() {

	// Load configuration
	cfg := config.LoadConfig()

	// Create Gin router
	router := gin.Default()

	// Webhook endpoint
	router.POST("/webhook/github", handler.GitHubWebhookHandler)

	// Start server
	serverAddress := ":" + cfg.Port

	fmt.Println("GitHub Webhook Server Started")
	fmt.Println("Listening on:", serverAddress)

	err := router.Run(serverAddress)

	if err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

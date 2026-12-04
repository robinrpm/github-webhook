package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GitHubWebhookHandler(c *gin.Context) {

	// 1. Read GitHub event type
	eventType := c.GetHeader("X-GitHub-Event")

	// 2. Read unique delivery ID
	deliveryID := c.GetHeader("X-GitHub-Delivery")

	// 3. Read request body
	body, err := io.ReadAll(c.Request.Body)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Unable to read request body",
		})
		return
	}

	// 4. Convert JSON payload into a map
	var payload map[string]interface{}

	err = json.Unmarshal(body, &payload)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON payload",
		})
		return
	}

	// 5. Print received information
	fmt.Println("GitHub Webhook Received")

	fmt.Println("Event Type:", eventType)
	fmt.Println("Delivery ID:", deliveryID)

	// 6. Identify event
	switch eventType {

	case "push":

		fmt.Println("Push Event Received")

		repository := payload["repository"].(map[string]interface{})

		fmt.Println("Repository:", repository["full_name"])

	case "pull_request":

		fmt.Println("Pull Request Event Received")

		action := payload["action"]

		fmt.Println("Action:", action)

	default:

		fmt.Println("Other GitHub Event:", eventType)
	}

	// 7. Send response to GitHub
	c.JSON(http.StatusOK, gin.H{
		"message":     "GitHub webhook received successfully",
		"event":       eventType,
		"delivery_id": deliveryID,
	})
}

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
	
		// Repository details
		repository, ok := payload["repository"].(map[string]interface{})
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Repository information missing",
			})
			return
		}
	
		repoName := repository["full_name"]
		fmt.Println("Repository:", repoName)
	
		// Branch details
		branch := payload["ref"]
		fmt.Println("Branch:", branch)
	
		// Pusher details
		pusher, ok := payload["pusher"].(map[string]interface{})
		if ok {
			fmt.Println("Pusher:", pusher["name"])
		}
	
		// Commit details
		commits, ok := payload["commits"].([]interface{})
		if ok {
			for _, commitData := range commits {
	
				commit, ok := commitData.(map[string]interface{})
				if !ok {
					continue
				}
	
				fmt.Println("Commit ID:", commit["id"])
				fmt.Println("Commit Message:", commit["message"])
			}
		}

	case "pull_request":

		fmt.Println("Pull Request Event Received")
	
		// Action
		action := payload["action"]
		fmt.Println("Action:", action)
	
		// Pull request details
		pullRequest, ok := payload["pull_request"].(map[string]interface{})
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Pull request information missing",
			})
			return
		}
	
		fmt.Println("PR Number:", pullRequest["number"])
		fmt.Println("PR Title:", pullRequest["title"])
		fmt.Println("PR State:", pullRequest["state"])
	
		// User details
		user, ok := pullRequest["user"].(map[string]interface{})
		if ok {
			fmt.Println("PR Author:", user["login"])
		}
	
		// Branch details
		head, ok := pullRequest["head"].(map[string]interface{})
		if ok {
			fmt.Println("Source Branch:", head["ref"])
		}
	
		base, ok := pullRequest["base"].(map[string]interface{})
		if ok {
			fmt.Println("Target Branch:", base["ref"])
		}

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

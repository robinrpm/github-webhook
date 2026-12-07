package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github-webhook/database"
	"github-webhook/models"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func GitHubWebhookHandler(c *gin.Context) {

	// 1. Read GitHub headers
	eventType := c.GetHeader("X-GitHub-Event")
	deliveryID := c.GetHeader("X-GitHub-Delivery")

	// 2. Validate headers
	if deliveryID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing GitHub delivery ID",
		})
		return
	}

	if eventType == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing GitHub event type",
		})
		return
	}

	// 3. Read request body
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Unable to read request body",
		})
		return
	}

	// 4. Validate JSON payload
	var payload map[string]interface{}

	if err := json.Unmarshal(body, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON payload",
		})
		return
	}

	if database.DB == nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database connection is not available",
		})
		return
	}

	fmt.Println("GitHub Webhook Received")
	fmt.Println("Event Type:", eventType)
	fmt.Println("Delivery ID:", deliveryID)

	// 5. Insert event or find existing delivery
	event := models.WebhookEvent{
		DeliveryID: deliveryID,
		EventType:  eventType,
		Payload:    datatypes.JSON(body),
		Status:     "RECEIVED",
	}

	shouldProcess := false
	duplicate := false

	err = database.DB.Transaction(func(tx *gorm.DB) error {

		// Insert only if this delivery ID does not already exist.
		err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "delivery_id"},
			},
			DoNothing: true,
		}).Create(&event).Error

		if err != nil {
			return err
		}

		// Lock the existing row while checking its status.
		var existingEvent models.WebhookEvent

		err = tx.Clauses(clause.Locking{
			Strength: "UPDATE",
		}).Where("delivery_id = ?", deliveryID).
			First(&existingEvent).Error

		if err != nil {
			return err
		}

		// Already processed: do not process it again.
		if existingEvent.Status == "PROCESSED" {
			duplicate = true
			return nil
		}

		// Another request is currently processing it.
		if existingEvent.Status == "PROCESSING" {
			duplicate = true
			return nil
		}

		// RECEIVED or FAILED: allow processing/retry.
		existingEvent.Status = "PROCESSING"
		existingEvent.EventType = eventType
		existingEvent.Payload = datatypes.JSON(body)

		if err := tx.Save(&existingEvent).Error; err != nil {
			return err
		}

		shouldProcess = true
		return nil
	})

	if err != nil {
		fmt.Println("Database error:", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to save or retrieve webhook event",
		})
		return
	}

	// 6. Handle duplicate delivery
	if duplicate {
		c.JSON(http.StatusOK, gin.H{
			"message":     "Duplicate event ignored",
			"delivery_id": deliveryID,
		})
		return
	}

	if !shouldProcess {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to process webhook event",
		})
		return
	}

	// 7. Process the GitHub event
	err = processGitHubEvent(eventType, payload)

	if err != nil {

		// Mark event as failed so a later redelivery can retry it.
		updateErr := database.DB.Model(&models.WebhookEvent{}).
			Where("delivery_id = ?", deliveryID).
			Update("status", "FAILED").Error

		if updateErr != nil {
			fmt.Println("Failed to update event status:", updateErr)
		}

		fmt.Println("Event processing failed:", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Webhook event processing failed",
		})
		return
	}

	// 8. Mark event as successfully processed
	err = database.DB.Model(&models.WebhookEvent{}).
		Where("delivery_id = ?", deliveryID).
		Update("status", "PROCESSED").Error

	if err != nil {
		fmt.Println("Failed to update event status:", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Event processed but status update failed",
		})
		return
	}

	fmt.Println("Webhook event processed successfully")

	// 9. Send success response to GitHub
	c.JSON(http.StatusOK, gin.H{
		"message":     "GitHub webhook received and processed successfully",
		"event":       eventType,
		"delivery_id": deliveryID,
	})
}

// Process push and pull request events.
func processGitHubEvent(eventType string, payload map[string]interface{}) error {

	// return errors.New("simulated processing failure")
	switch eventType {

	case "push":

		fmt.Println("Push Event Received")

		repository, ok := payload["repository"].(map[string]interface{})
		if !ok {
			return errors.New("repository information missing")
		}

		fmt.Println("Repository:", repository["full_name"])
		fmt.Println("Branch:", payload["ref"])

		pusher, ok := payload["pusher"].(map[string]interface{})
		if ok {
			fmt.Println("Pusher:", pusher["name"])
		}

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
		fmt.Println("Action:", payload["action"])

		pullRequest, ok := payload["pull_request"].(map[string]interface{})
		if !ok {
			return errors.New("pull request information missing")
		}

		fmt.Println("PR Number:", pullRequest["number"])
		fmt.Println("PR Title:", pullRequest["title"])
		fmt.Println("PR State:", pullRequest["state"])

		user, ok := pullRequest["user"].(map[string]interface{})
		if ok {
			fmt.Println("PR Author:", user["login"])
		}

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

	return nil
}

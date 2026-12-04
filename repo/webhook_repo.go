
package repo

import (
	"github-webhook/models"

	"gorm.io/gorm"
)

type WebhookRepository struct {
	DB *gorm.DB
}

func NewWebhookRepository(db *gorm.DB) *WebhookRepository {
	return &WebhookRepository{
		DB: db,
	}
}

func (r *WebhookRepository) SaveEvent(event *models.WebhookEvent) error {

	return r.DB.Create(event).Error
}

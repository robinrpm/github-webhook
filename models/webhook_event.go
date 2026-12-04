
package models

import (
	"time"

	"gorm.io/datatypes"
)

type WebhookEvent struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	DeliveryID string         `gorm:"uniqueIndex;not null" json:"delivery_id"`
	EventType  string         `gorm:"not null" json:"event_type"`
	Payload    datatypes.JSON `gorm:"type:jsonb;not null" json:"payload"`
	Status     string         `gorm:"default:RECEIVED" json:"status"`
	CreatedAt  time.Time      `json:"created_at"`
}

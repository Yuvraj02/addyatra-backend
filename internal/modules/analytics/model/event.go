package model

import "time"

// Event is a minimal analytics fact owned by the analytics schema.
type Event struct {
	ID         string    `gorm:"column:id;primaryKey" json:"id"`
	EventType  string    `gorm:"column:event_type" json:"event_type"`
	EntityType string    `gorm:"column:entity_type" json:"entity_type"`
	EntityID   string    `gorm:"column:entity_id" json:"entity_id"`
	OccurredAt time.Time `gorm:"column:occurred_at" json:"occurred_at"`
	IsDemo     bool      `gorm:"column:is_demo" json:"is_demo"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"created_at"`
}

func (Event) TableName() string { return "analytics.events" }

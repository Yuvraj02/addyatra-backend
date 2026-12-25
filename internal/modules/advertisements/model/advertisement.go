package model

import "time"

// Advertisement is owned by the advertisements schema.
// business_id references businesses.businesses.id (no cross-schema FK).
type Advertisement struct {
	ID         string    `gorm:"column:id;primaryKey" json:"id"`
	BusinessID string    `gorm:"column:business_id" json:"business_id"`
	Title      string    `gorm:"column:title" json:"title"`
	MediaURL   string    `gorm:"column:media_url" json:"media_url"`
	MediaType  string    `gorm:"column:media_type" json:"media_type"`
	Status     string    `gorm:"column:status" json:"status"`
	IsDemo     bool      `gorm:"column:is_demo" json:"is_demo"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Advertisement) TableName() string { return "advertisements.advertisements" }

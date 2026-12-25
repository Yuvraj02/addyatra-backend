package model

import "time"

// Business is owned by the businesses schema.
// owner_user_id references users.users.id (no cross-schema FK).
type Business struct {
	ID          string    `gorm:"column:id;primaryKey" json:"id"`
	OwnerUserID string    `gorm:"column:owner_user_id" json:"owner_user_id"`
	Name        string    `gorm:"column:name" json:"name"`
	Phone       string    `gorm:"column:phone" json:"phone"`
	Category    string    `gorm:"column:category" json:"category"`
	Status      string    `gorm:"column:status" json:"status"`
	IsDemo      bool      `gorm:"column:is_demo" json:"is_demo"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Business) TableName() string { return "businesses.businesses" }

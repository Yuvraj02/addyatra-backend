package model

import "time"

// Credential stores password material for a users.users row.
// Cross-module link: user_id references users.users.id (no cross-schema FK).
type Credential struct {
	ID           string    `gorm:"column:id;primaryKey"`
	UserID       string    `gorm:"column:user_id"`
	PasswordHash string    `gorm:"column:password_hash"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (Credential) TableName() string { return "auth.credentials" }

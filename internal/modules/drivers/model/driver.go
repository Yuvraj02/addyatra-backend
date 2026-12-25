package model

import "time"

// Driver is owned by the drivers schema.
// user_id references users.users.id (no cross-schema FK).
type Driver struct {
	ID        string    `gorm:"column:id;primaryKey" json:"id"`
	UserID    string    `gorm:"column:user_id" json:"user_id"`
	LicenseNo string    `gorm:"column:license_no" json:"license_no"`
	Phone     string    `gorm:"column:phone" json:"phone"`
	Status    string    `gorm:"column:status" json:"status"`
	IsDemo    bool      `gorm:"column:is_demo" json:"is_demo"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Driver) TableName() string { return "drivers.drivers" }

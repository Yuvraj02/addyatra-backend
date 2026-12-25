package model

import "time"

// User is owned by the users schema.
type User struct {
	ID        string    `gorm:"column:id;primaryKey" json:"id"`
	Email     string    `gorm:"column:email" json:"email"`
	FullName  string    `gorm:"column:full_name" json:"full_name"`
	Phone     string    `gorm:"column:phone" json:"phone"`
	Role      Role      `gorm:"column:role" json:"role"`
	Status    string    `gorm:"column:status" json:"status"`
	IsDemo    bool      `gorm:"column:is_demo" json:"is_demo"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (User) TableName() string { return "users.users" }

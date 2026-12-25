package model

import "time"

const (
	StatusPending   = "pending"
	StatusConfirmed = "confirmed"
	StatusActive    = "active"
	StatusCompleted = "completed"
	StatusCancelled = "cancelled"
	StatusRejected  = "rejected"

	PlanWeekly  = "weekly"
	PlanMonthly = "monthly"
)

// Booking is owned by the bookings schema.
// Cross-module IDs are soft references (no cross-schema FKs).
type Booking struct {
	ID              string    `gorm:"column:id;primaryKey" json:"id"`
	BusinessID      string    `gorm:"column:business_id" json:"business_id"`
	AdvertisementID string    `gorm:"column:advertisement_id" json:"advertisement_id"`
	RouteID         string    `gorm:"column:route_id" json:"route_id"`
	VehicleID       *string   `gorm:"column:vehicle_id" json:"vehicle_id,omitempty"`
	CustomerUserID  string    `gorm:"column:customer_user_id" json:"customer_user_id"`
	Status          string    `gorm:"column:status" json:"status"`
	PlanType        string    `gorm:"column:plan_type" json:"plan_type"`
	PriceCents      int64     `gorm:"column:price_cents" json:"price_cents"`
	Currency        string    `gorm:"column:currency" json:"currency"`
	StartsAt        time.Time `gorm:"column:starts_at" json:"starts_at"`
	EndsAt          time.Time `gorm:"column:ends_at" json:"ends_at"`
	IsDemo          bool      `gorm:"column:is_demo" json:"is_demo"`
	CreatedAt       time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Booking) TableName() string { return "bookings.bookings" }

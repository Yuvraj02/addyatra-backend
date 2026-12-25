package model

import "time"

const (
	StatusPending   = "pending"
	StatusSucceeded = "succeeded"
	StatusFailed    = "failed"
	StatusRefunded  = "refunded"
)

// Payment is owned by the payments schema.
// booking_id references bookings.bookings.id (no cross-schema FK).
type Payment struct {
	ID            string     `gorm:"column:id;primaryKey" json:"id"`
	BookingID     string     `gorm:"column:booking_id" json:"booking_id"`
	Amount        int64      `gorm:"column:amount_cents" json:"amount_cents"`
	RefundedCents int64      `gorm:"column:refunded_cents" json:"refunded_cents"`
	Currency      string     `gorm:"column:currency" json:"currency"`
	Status        string     `gorm:"column:status" json:"status"`
	PaidAt        *time.Time `gorm:"column:paid_at" json:"paid_at,omitempty"`
	IsDemo        bool       `gorm:"column:is_demo" json:"is_demo"`
	CreatedAt     time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"column:updated_at" json:"updated_at"`
}

func (Payment) TableName() string { return "payments.payments" }

// RealizedRevenueCents is amount - refunds for succeeded/refunded payments.
func (p Payment) RealizedRevenueCents() int64 {
	switch p.Status {
	case StatusSucceeded:
		return p.Amount - p.RefundedCents
	case StatusRefunded:
		return p.Amount - p.RefundedCents
	default:
		return 0
	}
}

package seed

import (
	"context"
	"fmt"
	"time"

	bookingmodel "github.com/addyatra/backend/internal/modules/bookings/model"
	paymentmodel "github.com/addyatra/backend/internal/modules/payments/model"
)

func (s *seeder) seedPayments(ctx context.Context) error {
	now := seedNow()
	specs := bookingSpecs(now)

	for i, spec := range specs {
		bookingKey := fmt.Sprintf("booking-%03d", i+1)
		bookingID := demoID("booking:" + bookingKey)
		payID := demoID("payment:" + bookingKey)

		price := priceWeeklyPaise
		if spec.Plan == bookingmodel.PlanMonthly {
			price = priceMonthlyPaise
		}

		status := paymentmodel.StatusSucceeded
		var refunded int64
		start := now.AddDate(0, 0, spec.OffsetDays)
		paidAt := start.Add(2 * time.Hour)

		switch spec.Status {
		case bookingmodel.StatusPending:
			status = paymentmodel.StatusPending
			paidAt = time.Time{}
		case bookingmodel.StatusRejected:
			status = paymentmodel.StatusFailed
			paidAt = time.Time{}
		case bookingmodel.StatusCancelled:
			status = paymentmodel.StatusRefunded
			refunded = price
		}

		var paidAtPtr *time.Time
		if !paidAt.IsZero() {
			t := paidAt
			paidAtPtr = &t
		}

		createdAt := start.Add(-24 * time.Hour)
		if createdAt.After(now) {
			createdAt = now.Add(-12 * time.Hour)
		}
		paidAtForRow := paidAtPtr
		if paidAtForRow != nil && paidAtForRow.After(now) {
			t := createdAt.Add(2 * time.Hour)
			paidAtForRow = &t
		}
		row := &paymentmodel.Payment{
			ID: payID, BookingID: bookingID, Amount: price, RefundedCents: refunded,
			Currency: "INR", Status: status, PaidAt: paidAtForRow, IsDemo: true,
			CreatedAt: createdAt, UpdatedAt: now,
		}
		if err := s.saveDemo(ctx, "payments.payments", payID, func() error {
			return s.db.WithContext(ctx).Create(row).Error
		}, func() error {
			return s.db.WithContext(ctx).Model(row).Where("id = ? AND is_demo = ?", payID, true).
				Select("booking_id", "amount_cents", "refunded_cents", "currency", "status", "paid_at", "is_demo", "created_at", "updated_at").
				Updates(row).Error
		}); err != nil {
			return err
		}
	}
	return nil
}

package seed

import (
	"context"
	"fmt"
	"time"

	bookingmodel "github.com/addyatra/backend/internal/modules/bookings/model"
	paymentmodel "github.com/addyatra/backend/internal/modules/payments/model"
)

func (s *seeder) seedPayments(ctx context.Context) error {
	now := time.Date(time.Now().UTC().Year(), time.Now().UTC().Month(), time.Now().UTC().Day(), 12, 0, 0, 0, time.UTC)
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
		paidAt := specsStart(now, spec).Add(2 * time.Hour)

		switch spec.Status {
		case bookingmodel.StatusPending:
			status = paymentmodel.StatusPending
			paidAt = time.Time{}
		case bookingmodel.StatusRejected:
			status = paymentmodel.StatusFailed
			paidAt = time.Time{}
		case bookingmodel.StatusCancelled:
			if i%2 == 0 {
				status = paymentmodel.StatusRefunded
				refunded = price
			} else {
				status = paymentmodel.StatusSucceeded // retained fee demo: full succeeded
			}
		}

		var paidAtPtr *time.Time
		if !paidAt.IsZero() {
			t := paidAt
			paidAtPtr = &t
		}

		row := &paymentmodel.Payment{
			ID: payID, BookingID: bookingID, Amount: price, RefundedCents: refunded,
			Currency: "INR", Status: status, PaidAt: paidAtPtr, IsDemo: true,
			CreatedAt: specsStart(now, spec).Add(-24 * time.Hour),
			UpdatedAt: specsStart(now, spec),
		}
		if err := s.upsert(ctx, "payments.payments", payID, func() error {
			return s.db.WithContext(ctx).Create(row).Error
		}); err != nil {
			return err
		}
	}
	return nil
}

func specsStart(now time.Time, spec bookingSpec) time.Time {
	return now.AddDate(0, 0, spec.OffsetDays)
}

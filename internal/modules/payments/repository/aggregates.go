package repository

import (
	"context"
	"time"
)

type RevenuePoint struct {
	Day    time.Time `gorm:"column:day" json:"day"`
	Amount int64     `gorm:"column:amount" json:"amount_cents"`
}

type NamedRevenue struct {
	ID     string `gorm:"column:id" json:"id"`
	Name   string `gorm:"column:name" json:"name"`
	Amount int64  `gorm:"column:amount" json:"amount_cents"`
}

// RealizedRevenueCents sums succeeded/refunded payments net of refunds in [from,to).
func (r *Repository) RealizedRevenueCents(ctx context.Context, from, to time.Time) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount_cents - refunded_cents), 0)
		FROM payments.payments
		WHERE status IN ('succeeded', 'refunded')
		  AND paid_at IS NOT NULL
		  AND paid_at >= ? AND paid_at < ?
	`, from, to).Scan(&total).Error
	return total, err
}

// RealizedRevenueCentsForCustomer scopes realized revenue to one customer's bookings.
func (r *Repository) RealizedRevenueCentsForCustomer(ctx context.Context, customerUserID string, from, to time.Time) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(p.amount_cents - p.refunded_cents), 0)
		FROM payments.payments p
		INNER JOIN bookings.bookings b ON b.id = p.booking_id
		WHERE p.status IN ('succeeded', 'refunded')
		  AND p.paid_at IS NOT NULL
		  AND p.paid_at >= ? AND p.paid_at < ?
		  AND b.customer_user_id = ?
	`, from, to, customerUserID).Scan(&total).Error
	return total, err
}

func (r *Repository) RevenueOverTime(ctx context.Context, from, to time.Time, interval string) ([]RevenuePoint, error) {
	return r.revenueOverTime(ctx, from, to, interval, "")
}

func (r *Repository) RevenueOverTimeForCustomer(ctx context.Context, customerUserID string, from, to time.Time, interval string) ([]RevenuePoint, error) {
	return r.revenueOverTime(ctx, from, to, interval, customerUserID)
}

func (r *Repository) revenueOverTime(ctx context.Context, from, to time.Time, interval, customerUserID string) ([]RevenuePoint, error) {
	trunc := "day"
	if interval == "month" {
		trunc = "month"
	}

	var rows []RevenuePoint
	var err error
	if customerUserID == "" {
		err = r.db.WithContext(ctx).Raw(`
			SELECT date_trunc(?, paid_at AT TIME ZONE 'UTC') AS day,
			       COALESCE(SUM(amount_cents - refunded_cents), 0) AS amount
			FROM payments.payments
			WHERE status IN ('succeeded', 'refunded')
			  AND paid_at IS NOT NULL
			  AND paid_at >= ? AND paid_at < ?
			GROUP BY 1
			ORDER BY 1
		`, trunc, from, to).Scan(&rows).Error
	} else {
		err = r.db.WithContext(ctx).Raw(`
			SELECT date_trunc(?, p.paid_at AT TIME ZONE 'UTC') AS day,
			       COALESCE(SUM(p.amount_cents - p.refunded_cents), 0) AS amount
			FROM payments.payments p
			INNER JOIN bookings.bookings b ON b.id = p.booking_id
			WHERE p.status IN ('succeeded', 'refunded')
			  AND p.paid_at IS NOT NULL
			  AND p.paid_at >= ? AND p.paid_at < ?
			  AND b.customer_user_id = ?
			GROUP BY 1
			ORDER BY 1
		`, trunc, from, to, customerUserID).Scan(&rows).Error
	}
	return rows, err
}

func (r *Repository) RevenueByBookingIDs(ctx context.Context, from, to time.Time) (map[string]int64, error) {
	type row struct {
		BookingID string `gorm:"column:booking_id"`
		Amount    int64  `gorm:"column:amount"`
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT booking_id,
		       COALESCE(SUM(amount_cents - refunded_cents), 0) AS amount
		FROM payments.payments
		WHERE status IN ('succeeded', 'refunded')
		  AND paid_at IS NOT NULL
		  AND paid_at >= ? AND paid_at < ?
		GROUP BY booking_id
	`, from, to).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(rows))
	for _, item := range rows {
		out[item.BookingID] = item.Amount
	}
	return out, nil
}

func (r *Repository) RevenueByBusiness(ctx context.Context, from, to time.Time) ([]NamedRevenue, error) {
	var rows []NamedRevenue
	err := r.db.WithContext(ctx).Raw(`
		SELECT b.business_id::text AS id,
		       COALESCE(NULLIF(biz.name, ''), b.business_id::text) AS name,
		       COALESCE(SUM(p.amount_cents - p.refunded_cents), 0) AS amount
		FROM payments.payments p
		INNER JOIN bookings.bookings b ON b.id = p.booking_id
		LEFT JOIN businesses.businesses biz ON biz.id = b.business_id
		WHERE p.status IN ('succeeded', 'refunded')
		  AND p.paid_at IS NOT NULL
		  AND p.paid_at >= ? AND p.paid_at < ?
		GROUP BY b.business_id, biz.name
		ORDER BY amount DESC
	`, from, to).Scan(&rows).Error
	return rows, err
}

func (r *Repository) RevenueByRoute(ctx context.Context, from, to time.Time) ([]NamedRevenue, error) {
	var rows []NamedRevenue
	err := r.db.WithContext(ctx).Raw(`
		SELECT b.route_id::text AS id,
		       COALESCE(NULLIF(rt.name, ''), b.route_id::text) AS name,
		       COALESCE(SUM(p.amount_cents - p.refunded_cents), 0) AS amount
		FROM payments.payments p
		INNER JOIN bookings.bookings b ON b.id = p.booking_id
		LEFT JOIN routes.routes rt ON rt.id = b.route_id
		WHERE p.status IN ('succeeded', 'refunded')
		  AND p.paid_at IS NOT NULL
		  AND p.paid_at >= ? AND p.paid_at < ?
		GROUP BY b.route_id, rt.name
		ORDER BY amount DESC
	`, from, to).Scan(&rows).Error
	return rows, err
}

func (r *Repository) RevenueByVehicle(ctx context.Context, from, to time.Time) ([]NamedRevenue, error) {
	var rows []NamedRevenue
	err := r.db.WithContext(ctx).Raw(`
		SELECT b.vehicle_id::text AS id,
		       COALESCE(NULLIF(v.plate_number, ''), b.vehicle_id::text) AS name,
		       COALESCE(SUM(p.amount_cents - p.refunded_cents), 0) AS amount
		FROM payments.payments p
		INNER JOIN bookings.bookings b ON b.id = p.booking_id
		LEFT JOIN vehicles.vehicles v ON v.id = b.vehicle_id
		WHERE p.status IN ('succeeded', 'refunded')
		  AND p.paid_at IS NOT NULL
		  AND p.paid_at >= ? AND p.paid_at < ?
		  AND b.vehicle_id IS NOT NULL
		GROUP BY b.vehicle_id, v.plate_number
		ORDER BY amount DESC
	`, from, to).Scan(&rows).Error
	return rows, err
}

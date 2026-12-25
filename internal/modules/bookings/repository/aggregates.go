package repository

import (
	"context"
	"time"

	"github.com/addyatra/backend/internal/modules/bookings/model"
)

type StatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

type BookingTrendPoint struct {
	Period    time.Time `gorm:"column:period" json:"period"`
	Total     int64     `gorm:"column:total" json:"total"`
	Completed int64     `gorm:"column:completed" json:"completed"`
	Active    int64     `gorm:"column:active" json:"active"`
	Pending   int64     `gorm:"column:pending" json:"pending"`
}

type UtilizationPoint struct {
	Period   time.Time `gorm:"column:period" json:"period"`
	Occupied int64     `gorm:"column:occupied" json:"occupied"`
}

type ListFilter struct {
	From           *time.Time
	To             *time.Time
	Status         string
	BusinessID     string
	VehicleID      string
	RouteID        string
	CustomerUserID string
	Limit          int
}

func (r *Repository) CountByStatus(ctx context.Context, from, to time.Time) ([]StatusCount, error) {
	return r.countByStatus(ctx, from, to, "")
}

func (r *Repository) CountByStatusForCustomer(ctx context.Context, customerUserID string, from, to time.Time) ([]StatusCount, error) {
	return r.countByStatus(ctx, from, to, customerUserID)
}

func (r *Repository) countByStatus(ctx context.Context, from, to time.Time, customerUserID string) ([]StatusCount, error) {
	var rows []StatusCount
	var err error
	if customerUserID == "" {
		err = r.db.WithContext(ctx).Raw(`
			SELECT status, COUNT(*) AS count
			FROM bookings.bookings
			WHERE created_at >= ? AND created_at < ?
			GROUP BY status
			ORDER BY status
		`, from, to).Scan(&rows).Error
	} else {
		err = r.db.WithContext(ctx).Raw(`
			SELECT status, COUNT(*) AS count
			FROM bookings.bookings
			WHERE created_at >= ? AND created_at < ?
			  AND customer_user_id = ?
			GROUP BY status
			ORDER BY status
		`, from, to, customerUserID).Scan(&rows).Error
	}
	return rows, err
}

func (r *Repository) BookingsOverTime(ctx context.Context, from, to time.Time, interval string) ([]BookingTrendPoint, error) {
	return r.bookingsOverTime(ctx, from, to, interval, "")
}

func (r *Repository) BookingsOverTimeForCustomer(ctx context.Context, customerUserID string, from, to time.Time, interval string) ([]BookingTrendPoint, error) {
	return r.bookingsOverTime(ctx, from, to, interval, customerUserID)
}

func (r *Repository) bookingsOverTime(ctx context.Context, from, to time.Time, interval, customerUserID string) ([]BookingTrendPoint, error) {
	trunc := "day"
	if interval == "month" {
		trunc = "month"
	}

	var rows []BookingTrendPoint
	var err error
	if customerUserID == "" {
		err = r.db.WithContext(ctx).Raw(`
			SELECT date_trunc(?, created_at AT TIME ZONE 'UTC') AS period,
			       COUNT(*) AS total,
			       COUNT(*) FILTER (WHERE status = 'completed') AS completed,
			       COUNT(*) FILTER (WHERE status = 'active') AS active,
			       COUNT(*) FILTER (WHERE status = 'pending') AS pending
			FROM bookings.bookings
			WHERE created_at >= ? AND created_at < ?
			GROUP BY 1
			ORDER BY 1
		`, trunc, from, to).Scan(&rows).Error
	} else {
		err = r.db.WithContext(ctx).Raw(`
			SELECT date_trunc(?, created_at AT TIME ZONE 'UTC') AS period,
			       COUNT(*) AS total,
			       COUNT(*) FILTER (WHERE status = 'completed') AS completed,
			       COUNT(*) FILTER (WHERE status = 'active') AS active,
			       COUNT(*) FILTER (WHERE status = 'pending') AS pending
			FROM bookings.bookings
			WHERE created_at >= ? AND created_at < ?
			  AND customer_user_id = ?
			GROUP BY 1
			ORDER BY 1
		`, trunc, from, to, customerUserID).Scan(&rows).Error
	}
	return rows, err
}

func (r *Repository) OccupiedVehiclesOverTime(ctx context.Context, from, to time.Time, interval string) ([]UtilizationPoint, error) {
	trunc := "day"
	step := "1 day"
	if interval == "month" {
		trunc = "month"
		step = "1 month"
	}

	var rows []UtilizationPoint
	err := r.db.WithContext(ctx).Raw(`
		WITH periods AS (
			SELECT generate_series(
				date_trunc(?, ?::timestamptz),
				date_trunc(?, (?::timestamptz - INTERVAL '1 microsecond')),
				?::interval
			) AS period
		)
		SELECT p.period,
		       COALESCE((
		         SELECT COUNT(DISTINCT b.vehicle_id)
		         FROM bookings.bookings b
		         WHERE b.vehicle_id IS NOT NULL
		           AND b.status IN ('confirmed', 'active')
		           AND b.starts_at < (p.period + ?::interval)
		           AND b.ends_at >= p.period
		       ), 0) AS occupied
		FROM periods p
		ORDER BY p.period
	`, trunc, from, trunc, to, step, step).Scan(&rows).Error
	return rows, err
}

func (r *Repository) ListFiltered(ctx context.Context, f ListFilter) ([]model.Booking, error) {
	q := r.db.WithContext(ctx).Model(&model.Booking{})
	if f.From != nil {
		q = q.Where("created_at >= ?", *f.From)
	}
	if f.To != nil {
		q = q.Where("created_at < ?", *f.To)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.BusinessID != "" {
		q = q.Where("business_id = ?", f.BusinessID)
	}
	if f.VehicleID != "" {
		q = q.Where("vehicle_id = ?", f.VehicleID)
	}
	if f.RouteID != "" {
		q = q.Where("route_id = ?", f.RouteID)
	}
	if f.CustomerUserID != "" {
		q = q.Where("customer_user_id = ?", f.CustomerUserID)
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 100
	}
	var items []model.Booking
	err := q.Order("created_at DESC").Limit(limit).Find(&items).Error
	return items, err
}

func (r *Repository) ListByIDs(ctx context.Context, ids []string) ([]model.Booking, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var items []model.Booking
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&items).Error
	return items, err
}

func (r *Repository) OccupiedVehicleCount(ctx context.Context, at time.Time) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(DISTINCT vehicle_id)
		FROM bookings.bookings
		WHERE vehicle_id IS NOT NULL
		  AND status IN ('confirmed', 'active')
		  AND starts_at <= ? AND ends_at >= ?
	`, at, at).Scan(&n).Error
	return n, err
}

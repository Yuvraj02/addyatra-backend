package service

import (
	"time"

	"github.com/addyatra/backend/internal/modules/analytics/helpers"
	bookingsrepo "github.com/addyatra/backend/internal/modules/bookings/repository"
	paymentsrepo "github.com/addyatra/backend/internal/modules/payments/repository"
)

type TimeAmountPoint struct {
	Period      time.Time `json:"period"`
	AmountCents int64     `json:"amount_cents"`
}

type BookingSeriesPoint struct {
	Period    time.Time `json:"period"`
	Total     int64     `json:"total"`
	Completed int64     `json:"completed"`
	Active    int64     `json:"active"`
	Pending   int64     `json:"pending"`
}

type UtilizationSeriesPoint struct {
	Period         time.Time `json:"period"`
	Occupied       int64     `json:"occupied"`
	VehiclesTotal  int64     `json:"vehicles_total"`
	UtilizationPct float64   `json:"utilization_pct"`
}

type NamedAmount struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	AmountCents int64  `json:"amount_cents"`
}

func fillRevenueSeries(from, to time.Time, interval string, points []paymentsrepo.RevenuePoint) []TimeAmountPoint {
	raw := make([]helpers.AmountPoint, 0, len(points))
	for _, p := range points {
		raw = append(raw, helpers.AmountPoint{Period: p.Day, Amount: p.Amount})
	}
	filled := helpers.FillAmountSeries(from, to, interval, raw)
	out := make([]TimeAmountPoint, 0, len(filled))
	for _, p := range filled {
		out = append(out, TimeAmountPoint{Period: p.Period, AmountCents: p.Amount})
	}
	return out
}

func fillBookingSeries(from, to time.Time, interval string, points []bookingsrepo.BookingTrendPoint) []BookingSeriesPoint {
	byPeriod := make(map[int64]bookingsrepo.BookingTrendPoint, len(points))
	for _, p := range points {
		key := helpers.TruncatePeriod(p.Period, interval).Unix()
		byPeriod[key] = p
	}
	out := make([]BookingSeriesPoint, 0)
	for cursor := helpers.TruncatePeriod(from, interval); cursor.Before(to); cursor = helpers.NextPeriod(cursor, interval) {
		if existing, ok := byPeriod[cursor.Unix()]; ok {
			out = append(out, BookingSeriesPoint{
				Period: cursor, Total: existing.Total, Completed: existing.Completed,
				Active: existing.Active, Pending: existing.Pending,
			})
			continue
		}
		out = append(out, BookingSeriesPoint{Period: cursor})
	}
	return out
}

func fillUtilizationSeries(from, to time.Time, interval string, vehiclesTotal int64, points []bookingsrepo.UtilizationPoint) []UtilizationSeriesPoint {
	byPeriod := make(map[int64]int64, len(points))
	for _, p := range points {
		key := helpers.TruncatePeriod(p.Period, interval).Unix()
		byPeriod[key] = p.Occupied
	}
	out := make([]UtilizationSeriesPoint, 0)
	for cursor := helpers.TruncatePeriod(from, interval); cursor.Before(to); cursor = helpers.NextPeriod(cursor, interval) {
		occupied := byPeriod[cursor.Unix()]
		pct := 0.0
		if vehiclesTotal > 0 {
			pct = (float64(occupied) / float64(vehiclesTotal)) * 100
		}
		out = append(out, UtilizationSeriesPoint{
			Period: cursor, Occupied: occupied, VehiclesTotal: vehiclesTotal, UtilizationPct: pct,
		})
	}
	return out
}

func changePct(current, previous int64) *float64 {
	if previous == 0 {
		return nil
	}
	v := (float64(current-previous) / float64(previous)) * 100
	return &v
}

func namedFromPayments(rows []paymentsrepo.NamedRevenue) []NamedAmount {
	out := make([]NamedAmount, 0, len(rows))
	for _, row := range rows {
		out = append(out, NamedAmount{ID: row.ID, Name: row.Name, AmountCents: row.Amount})
	}
	return out
}

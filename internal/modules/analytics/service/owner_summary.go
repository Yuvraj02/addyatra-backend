package service

import (
	"context"
	"time"

	"github.com/addyatra/backend/internal/modules/analytics/helpers"
	bookingsrepo "github.com/addyatra/backend/internal/modules/bookings/repository"
)

type OwnerSummary struct {
	From                 time.Time                  `json:"from"`
	To                   time.Time                  `json:"to"`
	Interval             string                     `json:"interval"`
	RevenueCents         int64                      `json:"revenue_cents"`
	PreviousRevenueCents int64                      `json:"previous_revenue_cents"`
	RevenueChangePct     *float64                   `json:"revenue_change_pct"`
	Currency             string                     `json:"currency"`
	BookingsByStatus     []bookingsrepo.StatusCount `json:"bookings_by_status"`
	RevenueOverTime      []TimeAmountPoint          `json:"revenue_over_time"`
	BookingsOverTime     []BookingSeriesPoint       `json:"bookings_over_time"`
	UtilizationOverTime  []UtilizationSeriesPoint   `json:"utilization_over_time"`
	UtilizationAvailable bool                       `json:"utilization_available"`
	RevenueByBusiness    []NamedAmount              `json:"revenue_by_business"`
	RevenueByRoute       []NamedAmount              `json:"revenue_by_route"`
	RevenueByVehicle     []NamedAmount              `json:"revenue_by_vehicle"`
	VehiclesTotal        int64                      `json:"vehicles_total"`
	VehiclesByStatus     map[string]int64           `json:"vehicles_by_status"`
	OccupiedVehiclesNow  int64                      `json:"occupied_vehicles_now"`
	TrackingMetricsNote  string                     `json:"tracking_metrics_note"`
}

func (s *Service) OwnerSummary(ctx context.Context, preset, fromStr, toStr string) (*OwnerSummary, error) {
	from, to, err := helpers.ParseRange(preset, fromStr, toStr, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	interval := helpers.AggregationInterval(from, to)
	prevFrom, prevTo := helpers.PreviousWindow(from, to)

	revenue, err := s.payments.RealizedRevenueCents(ctx, from, to)
	if err != nil {
		return nil, err
	}
	prevRevenue, err := s.payments.RealizedRevenueCents(ctx, prevFrom, prevTo)
	if err != nil {
		return nil, err
	}
	byStatus, err := s.bookings.CountByStatus(ctx, from, to)
	if err != nil {
		return nil, err
	}
	rawRevenue, err := s.payments.RevenueOverTime(ctx, from, to, interval)
	if err != nil {
		return nil, err
	}
	rawBookings, err := s.bookings.BookingsOverTime(ctx, from, to, interval)
	if err != nil {
		return nil, err
	}
	byBusiness, err := s.payments.RevenueByBusiness(ctx, from, to)
	if err != nil {
		return nil, err
	}
	byRoute, err := s.payments.RevenueByRoute(ctx, from, to)
	if err != nil {
		return nil, err
	}
	byVehicle, err := s.payments.RevenueByVehicle(ctx, from, to)
	if err != nil {
		return nil, err
	}
	vehTotal, err := s.vehicles.Total(ctx)
	if err != nil {
		return nil, err
	}
	vehStatus, err := s.vehicles.CountByStatus(ctx)
	if err != nil {
		return nil, err
	}
	occupied, err := s.bookings.OccupiedVehicleCount(ctx, time.Now().UTC())
	if err != nil {
		return nil, err
	}

	utilizationAvailable := vehTotal > 0
	var utilization []UtilizationSeriesPoint
	if utilizationAvailable {
		rawUtil, utilErr := s.bookings.OccupiedVehiclesOverTime(ctx, from, to, interval)
		if utilErr != nil {
			return nil, utilErr
		}
		utilization = fillUtilizationSeries(from, to, interval, vehTotal, rawUtil)
	}

	return &OwnerSummary{
		From: from, To: to, Interval: interval,
		RevenueCents: revenue, PreviousRevenueCents: prevRevenue,
		RevenueChangePct: changePct(revenue, prevRevenue), Currency: "INR",
		BookingsByStatus:    byStatus,
		RevenueOverTime:     fillRevenueSeries(from, to, interval, rawRevenue),
		BookingsOverTime:    fillBookingSeries(from, to, interval, rawBookings),
		UtilizationOverTime: utilization, UtilizationAvailable: utilizationAvailable,
		RevenueByBusiness: namedFromPayments(byBusiness),
		RevenueByRoute:    namedFromPayments(byRoute),
		RevenueByVehicle:  namedFromPayments(byVehicle),
		VehiclesTotal:     vehTotal, VehiclesByStatus: vehStatus, OccupiedVehiclesNow: occupied,
		TrackingMetricsNote: "Impressions/reach are unavailable until vehicle tracking is integrated.",
	}, nil
}

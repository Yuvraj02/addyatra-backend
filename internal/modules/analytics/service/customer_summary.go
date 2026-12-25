package service

import (
	"context"
	"time"

	"github.com/addyatra/backend/internal/modules/analytics/helpers"
	bookingmodel "github.com/addyatra/backend/internal/modules/bookings/model"
	bookingsrepo "github.com/addyatra/backend/internal/modules/bookings/repository"
)

type CampaignProgress struct {
	ID            string    `json:"id"`
	Status        string    `json:"status"`
	PlanType      string    `json:"plan_type"`
	PriceCents    int64     `json:"price_cents"`
	StartsAt      time.Time `json:"starts_at"`
	EndsAt        time.Time `json:"ends_at"`
	ProgressPct   float64   `json:"progress_pct"`
	RemainingDays int       `json:"remaining_days"`
	DurationDays  int       `json:"duration_days"`
}

type CustomerSummary struct {
	From                time.Time                  `json:"from"`
	To                  time.Time                  `json:"to"`
	Interval            string                     `json:"interval"`
	SpendCents          int64                      `json:"spend_cents"`
	PreviousSpendCents  int64                      `json:"previous_spend_cents"`
	SpendChangePct      *float64                   `json:"spend_change_pct"`
	Currency            string                     `json:"currency"`
	BookingsByStatus    []bookingsrepo.StatusCount `json:"bookings_by_status"`
	ActiveCampaigns     int                        `json:"active_campaigns"`
	UpcomingCampaigns   int                        `json:"upcoming_campaigns"`
	CompletedCampaigns  int                        `json:"completed_campaigns"`
	SpendOverTime       []TimeAmountPoint          `json:"spend_over_time"`
	BookingsOverTime    []BookingSeriesPoint       `json:"bookings_over_time"`
	Bookings            []bookingmodel.Booking     `json:"bookings"`
	CampaignProgress    []CampaignProgress         `json:"campaign_progress"`
	TrackingMetricsNote string                     `json:"tracking_metrics_note"`
}

func (s *Service) CustomerSummary(ctx context.Context, customerUserID, preset, fromStr, toStr string) (*CustomerSummary, error) {
	from, to, err := helpers.ParseRange(preset, fromStr, toStr, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	interval := helpers.AggregationInterval(from, to)
	prevFrom, prevTo := helpers.PreviousWindow(from, to)

	items, err := s.bookings.ListFiltered(ctx, bookingsrepo.ListFilter{
		From: &from, To: &to, CustomerUserID: customerUserID, Limit: 200,
	})
	if err != nil {
		return nil, err
	}

	spend, err := s.payments.RealizedRevenueCentsForCustomer(ctx, customerUserID, from, to)
	if err != nil {
		return nil, err
	}
	prevSpend, err := s.payments.RealizedRevenueCentsForCustomer(ctx, customerUserID, prevFrom, prevTo)
	if err != nil {
		return nil, err
	}
	byStatus, err := s.bookings.CountByStatusForCustomer(ctx, customerUserID, from, to)
	if err != nil {
		return nil, err
	}
	rawSpend, err := s.payments.RevenueOverTimeForCustomer(ctx, customerUserID, from, to, interval)
	if err != nil {
		return nil, err
	}
	rawBookings, err := s.bookings.BookingsOverTimeForCustomer(ctx, customerUserID, from, to, interval)
	if err != nil {
		return nil, err
	}

	active, upcoming, completed := 0, 0, 0
	now := time.Now().UTC()
	progress := make([]CampaignProgress, 0, len(items))
	for _, b := range items {
		switch b.Status {
		case bookingmodel.StatusActive:
			active++
		case bookingmodel.StatusCompleted:
			completed++
		case bookingmodel.StatusConfirmed:
			if b.StartsAt.After(now) {
				upcoming++
			}
		}
		progress = append(progress, campaignProgress(b, now))
	}

	return &CustomerSummary{
		From: from, To: to, Interval: interval,
		SpendCents: spend, PreviousSpendCents: prevSpend,
		SpendChangePct: changePct(spend, prevSpend), Currency: "INR",
		BookingsByStatus: byStatus,
		ActiveCampaigns:  active, UpcomingCampaigns: upcoming, CompletedCampaigns: completed,
		SpendOverTime:    fillRevenueSeries(from, to, interval, rawSpend),
		BookingsOverTime: fillBookingSeries(from, to, interval, rawBookings),
		Bookings:         items, CampaignProgress: progress,
		TrackingMetricsNote: "Campaign performance metrics require tracking integration.",
	}, nil
}

func campaignProgress(b bookingmodel.Booking, now time.Time) CampaignProgress {
	duration := b.EndsAt.Sub(b.StartsAt)
	days := int(duration.Hours() / 24)
	if days < 1 {
		days = 1
	}
	remaining := int(b.EndsAt.Sub(now).Hours() / 24)
	if remaining < 0 {
		remaining = 0
	}
	pct := 0.0
	switch {
	case now.Before(b.StartsAt):
		pct = 0
	case now.After(b.EndsAt) || !now.Before(b.EndsAt):
		pct = 100
	default:
		elapsed := now.Sub(b.StartsAt).Seconds()
		total := duration.Seconds()
		if total > 0 {
			pct = (elapsed / total) * 100
		}
	}
	return CampaignProgress{
		ID: b.ID, Status: b.Status, PlanType: b.PlanType, PriceCents: b.PriceCents,
		StartsAt: b.StartsAt, EndsAt: b.EndsAt, ProgressPct: pct,
		RemainingDays: remaining, DurationDays: days,
	}
}

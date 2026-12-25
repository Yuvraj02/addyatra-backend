package service

import (
	"context"

	"github.com/addyatra/backend/internal/modules/bookings/model"
	"github.com/addyatra/backend/internal/modules/bookings/repository"
)

func (s *Service) ListBookings(ctx context.Context, limit int) ([]model.Booking, error) {
	return s.repo.List(ctx, limit)
}

func (s *Service) ListBookingsFiltered(ctx context.Context, filter repository.ListFilter) ([]model.Booking, error) {
	return s.repo.ListFiltered(ctx, filter)
}

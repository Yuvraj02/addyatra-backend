package service

import (
	bookingsrepo "github.com/addyatra/backend/internal/modules/bookings/repository"
	paymentsrepo "github.com/addyatra/backend/internal/modules/payments/repository"
	vehiclesrepo "github.com/addyatra/backend/internal/modules/vehicles/repository"
)

// Service derives analytics from domain repositories (not static seed numbers).
type Service struct {
	bookings *bookingsrepo.Repository
	payments *paymentsrepo.Repository
	vehicles *vehiclesrepo.Repository
}

func New(
	bookings *bookingsrepo.Repository,
	payments *paymentsrepo.Repository,
	vehicles *vehiclesrepo.Repository,
) *Service {
	return &Service{bookings: bookings, payments: payments, vehicles: vehicles}
}

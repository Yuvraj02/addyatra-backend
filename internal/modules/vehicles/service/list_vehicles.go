package service

import (
	"context"

	"github.com/addyatra/backend/internal/modules/vehicles/model"
)

func (s *Service) ListVehicles(ctx context.Context, limit int) ([]model.Vehicle, error) {
	return s.repo.List(ctx, limit)
}

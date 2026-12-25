package service

import (
	"context"

	"github.com/addyatra/backend/internal/modules/businesses/model"
)

func (s *Service) ListBusinesses(ctx context.Context, limit int) ([]model.Business, error) {
	return s.repo.List(ctx, limit)
}

func (s *Service) ListBusinessesForOwner(ctx context.Context, ownerUserID string, limit int) ([]model.Business, error) {
	return s.repo.ListByOwner(ctx, ownerUserID, limit)
}

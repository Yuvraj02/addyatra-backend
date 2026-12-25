package service

import (
	"context"

	"github.com/addyatra/backend/internal/modules/businesses/model"
)

func (s *Service) ListBusinesses(ctx context.Context, limit int) ([]model.Business, error) {
	return s.repo.List(ctx, limit)
}

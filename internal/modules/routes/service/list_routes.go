package service

import (
	"context"

	"github.com/addyatra/backend/internal/modules/routes/model"
)

func (s *Service) ListRoutes(ctx context.Context, limit int) ([]model.Route, error) {
	return s.repo.List(ctx, limit)
}

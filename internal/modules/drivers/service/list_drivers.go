package service

import (
	"context"

	"github.com/addyatra/backend/internal/modules/drivers/model"
)

func (s *Service) ListDrivers(ctx context.Context, limit int) ([]model.Driver, error) {
	return s.repo.List(ctx, limit)
}

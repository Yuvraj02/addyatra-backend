package service

import (
	"context"

	"github.com/addyatra/backend/internal/modules/advertisements/model"
)

func (s *Service) ListAdvertisements(ctx context.Context, limit int) ([]model.Advertisement, error) {
	return s.repo.List(ctx, limit)
}

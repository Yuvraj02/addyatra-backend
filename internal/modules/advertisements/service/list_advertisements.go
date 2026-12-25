package service

import (
	"context"

	"github.com/addyatra/backend/internal/modules/advertisements/model"
)

func (s *Service) ListAdvertisements(ctx context.Context, limit int) ([]model.Advertisement, error) {
	return s.repo.List(ctx, limit)
}

func (s *Service) ListAdvertisementsForOwner(ctx context.Context, ownerUserID string, limit int) ([]model.Advertisement, error) {
	return s.repo.ListForOwner(ctx, ownerUserID, limit)
}

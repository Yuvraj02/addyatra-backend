package service

import (
	"context"

	"github.com/addyatra/backend/internal/modules/users/model"
)

func (s *Service) ListUsers(ctx context.Context, limit, offset int) ([]model.User, error) {
	return s.repo.List(ctx, limit, offset)
}

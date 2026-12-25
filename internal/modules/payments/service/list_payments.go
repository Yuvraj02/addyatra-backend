package service

import (
	"context"

	"github.com/addyatra/backend/internal/modules/payments/model"
)

func (s *Service) ListPayments(ctx context.Context, limit int) ([]model.Payment, error) {
	return s.repo.List(ctx, limit)
}

package repository

import (
	"context"

	"github.com/addyatra/backend/internal/modules/payments/model"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, payment *model.Payment) error {
	return r.db.WithContext(ctx).Create(payment).Error
}

func (r *Repository) List(ctx context.Context, limit int) ([]model.Payment, error) {
	if limit <= 0 {
		limit = 500
	}
	var items []model.Payment
	err := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Find(&items).Error
	return items, err
}

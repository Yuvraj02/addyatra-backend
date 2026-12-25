package repository

import (
	"context"

	"github.com/addyatra/backend/internal/modules/analytics/model"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) List(ctx context.Context, limit int) ([]model.Event, error) {
	if limit <= 0 {
		limit = 50
	}
	var items []model.Event
	err := r.db.WithContext(ctx).Order("occurred_at DESC").Limit(limit).Find(&items).Error
	return items, err
}

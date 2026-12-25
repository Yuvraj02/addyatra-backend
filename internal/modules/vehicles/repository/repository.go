package repository

import (
	"context"

	"github.com/addyatra/backend/internal/modules/vehicles/model"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, vehicle *model.Vehicle) error {
	return r.db.WithContext(ctx).Create(vehicle).Error
}

func (r *Repository) List(ctx context.Context, limit int) ([]model.Vehicle, error) {
	if limit <= 0 {
		limit = 200
	}
	var items []model.Vehicle
	err := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Find(&items).Error
	return items, err
}

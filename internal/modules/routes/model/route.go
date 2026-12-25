package model

import "time"

// Route is an advertising path owned by the routes schema.
type Route struct {
	ID                       string    `gorm:"column:id;primaryKey" json:"id"`
	Name                     string    `gorm:"column:name" json:"name"`
	Description              string    `gorm:"column:description" json:"description"`
	StartLocation            string    `gorm:"column:start_location" json:"start_location"`
	EndLocation              string    `gorm:"column:end_location" json:"end_location"`
	EstimatedDurationMinutes int       `gorm:"column:estimated_duration_minutes" json:"estimated_duration_minutes"`
	DistanceKM               float64   `gorm:"column:distance_km" json:"distance_km"`
	Status                   string    `gorm:"column:status" json:"status"`
	IsDemo                   bool      `gorm:"column:is_demo" json:"is_demo"`
	CreatedAt                time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt                time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Route) TableName() string { return "routes.routes" }

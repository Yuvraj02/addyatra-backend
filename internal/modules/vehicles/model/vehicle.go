package model

import "time"

const (
	StatusActive      = "active"
	StatusInactive    = "inactive"
	StatusMaintenance = "maintenance"
)

// Vehicle is owned by the vehicles schema.
// driver_id / route_id are soft references.
type Vehicle struct {
	ID             string    `gorm:"column:id;primaryKey" json:"id"`
	PlateNumber    string    `gorm:"column:plate_number" json:"plate_number"`
	VehicleType    string    `gorm:"column:vehicle_type" json:"vehicle_type"`
	Status         string    `gorm:"column:status" json:"status"`
	DriverID       *string   `gorm:"column:driver_id" json:"driver_id,omitempty"`
	RouteID        *string   `gorm:"column:route_id" json:"route_id,omitempty"`
	ScreenWidthCM  int       `gorm:"column:screen_width_cm" json:"screen_width_cm"`
	ScreenHeightCM int       `gorm:"column:screen_height_cm" json:"screen_height_cm"`
	IsDemo         bool      `gorm:"column:is_demo" json:"is_demo"`
	CreatedAt      time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Vehicle) TableName() string { return "vehicles.vehicles" }

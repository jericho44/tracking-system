package models

import (
	"time"

	"github.com/google/uuid"
)

type VehicleTrack struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID         uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();unique" json:"uuid"`
	VehicleID    int64     `gorm:"not null" json:"vehicle_id"`
	Vehicle      Vehicle   `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	Latitude     float64   `gorm:"not null" json:"latitude"`
	Longitude    float64   `gorm:"not null" json:"longitude"`
	Speed        float64   `gorm:"default:0" json:"speed"`
	Heading      float64   `gorm:"default:0" json:"heading"`
	Fuel         float64   `gorm:"default:0" json:"fuel"`
	EngineStatus bool      `gorm:"default:false" json:"engine_status"`
	Status       string    `gorm:"type:varchar(50);default:'offline'" json:"status"`
	TrackedAt    time.Time `gorm:"not null" json:"tracked_at"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
}

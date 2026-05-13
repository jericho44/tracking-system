package models

import (
	"time"

	"github.com/google/uuid"
)

type Trip struct {
	ID            int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID          uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();unique" json:"uuid"`
	VehicleID     int64      `gorm:"not null" json:"vehicle_id"`
	Vehicle       Vehicle    `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	StartTime     time.Time  `gorm:"not null" json:"start_time"`
	EndTime       *time.Time `json:"end_time"`
	TotalDistance float64    `gorm:"default:0" json:"total_distance"`
	AverageSpeed  float64    `gorm:"default:0" json:"average_speed"`
	CreatedAt     time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

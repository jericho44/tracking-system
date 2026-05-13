package models

import (
	"time"

	"github.com/google/uuid"
)

type Alert struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID      uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();unique" json:"uuid"`
	VehicleID int64     `gorm:"not null" json:"vehicle_id"`
	Vehicle   Vehicle   `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	Type      string    `gorm:"type:varchar(50);not null" json:"type"`
	Message   string    `gorm:"type:text;not null" json:"message"`
	Severity  string    `gorm:"type:varchar(50);default:'info'" json:"severity"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

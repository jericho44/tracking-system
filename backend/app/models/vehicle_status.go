package models

import (
	"time"

	"github.com/google/uuid"
)

type VehicleStatus struct {
	ID           int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID         uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();unique" json:"uuid"`
	VehicleID    int64      `gorm:"unique;not null" json:"vehicle_id"`
	Vehicle      Vehicle    `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	OnlineStatus bool       `gorm:"default:false" json:"online_status"`
	LastSeen     *time.Time `json:"last_seen"`
	UpdatedAt    time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (VehicleStatus) TableName() string {
	return "vehicle_status"
}

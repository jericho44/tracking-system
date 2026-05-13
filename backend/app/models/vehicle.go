package models

import (
	"time"

	"github.com/google/uuid"
)

type Vehicle struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID         uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();unique" json:"uuid"`
	VehicleCode  string    `gorm:"type:varchar(50);unique;not null" json:"vehicle_code"`
	VehicleName  string    `gorm:"type:varchar(255);not null" json:"vehicle_name"`
	PlateNumber  string    `gorm:"type:varchar(50);unique;not null" json:"plate_number"`
	Status       string    `gorm:"type:varchar(50);default:'offline'" json:"status"`
	DriverID     *int64    `json:"driver_id"`
	Driver       *Driver   `gorm:"foreignKey:DriverID" json:"driver,omitempty"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

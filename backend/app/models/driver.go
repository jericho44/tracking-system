package models

import (
	"time"

	"github.com/google/uuid"
)

type Driver struct {
	ID            int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();unique" json:"uuid"`
	Name          string    `gorm:"type:varchar(255);not null" json:"name"`
	Phone         string    `gorm:"type:varchar(50)" json:"phone"`
	LicenseNumber string    `gorm:"type:varchar(100)" json:"license_number"`
	Status        string    `gorm:"type:varchar(50);default:'active'" json:"status"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

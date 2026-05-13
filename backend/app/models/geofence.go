package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Geofence struct {
	ID        int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID      uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();unique" json:"uuid"`
	Name      string         `gorm:"type:varchar(255);not null" json:"name"`
	Polygon   datatypes.JSON `gorm:"type:jsonb;not null" json:"polygon"`
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
}

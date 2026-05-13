package seeds

import (
	"fmt"
	"golang_starter_kit_2025/app/models"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SeedDummyVehicleSeeder populates dummy drivers and vehicles
func SeedDummyVehicleSeeder(db *gorm.DB) error {
	for i := 1; i <= 5; i++ {
		// Create Driver
		driver := models.Driver{
			UUID:          uuid.New(),
			Name:          gofakeit.Name(),
			Phone:         gofakeit.Phone(),
			LicenseNumber: fmt.Sprintf("LIC-%d", gofakeit.Number(10000, 99999)),
			Status:        "active",
		}
		if err := db.Create(&driver).Error; err != nil {
			return err
		}

		// Create Vehicle
		vehicle := models.Vehicle{
			UUID:        uuid.New(),
			VehicleCode: fmt.Sprintf("VEH-%d", gofakeit.Number(100, 999)),
			VehicleName: gofakeit.CarModel(),
			PlateNumber: fmt.Sprintf("B %d %s", gofakeit.Number(1000, 9999), gofakeit.LetterN(3)),
			Status:      "offline",
			DriverID:    &driver.ID,
		}
		if err := db.Create(&vehicle).Error; err != nil {
			return err
		}

		// Create initial status
		status := models.VehicleStatus{
			UUID:         uuid.New(),
			VehicleID:    vehicle.ID,
			OnlineStatus: false,
		}
		if err := db.Create(&status).Error; err != nil {
			return err
		}
	}
	return nil
}

// RollbackDummyVehicleSeeder deletes the dummy data
func RollbackDummyVehicleSeeder(db *gorm.DB) error {
	if err := db.Exec("DELETE FROM vehicle_status").Error; err != nil {
		return err
	}
	if err := db.Exec("DELETE FROM vehicles").Error; err != nil {
		return err
	}
	if err := db.Exec("DELETE FROM drivers").Error; err != nil {
		return err
	}
	return nil
}

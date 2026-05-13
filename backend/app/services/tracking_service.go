package services

import (
	"golang_starter_kit_2025/app/models"
	"golang_starter_kit_2025/facades"
)

type TrackingService struct{}

func NewTrackingService() *TrackingService {
	return &TrackingService{}
}

func (s *TrackingService) GetDashboardStats() (map[string]interface{}, error) {
	conn, _ := facades.GetConnection("postgres")
	db := conn.DB

	var totalVehicles int64
	var onlineVehicles int64
	var totalTrips int64

	db.Model(&models.Vehicle{}).Count(&totalVehicles)
	db.Model(&models.VehicleStatus{}).Where("online_status = ?", true).Count(&onlineVehicles)
	db.Model(&models.Trip{}).Count(&totalTrips)

	return map[string]interface{}{
		"total_vehicles":  totalVehicles,
		"online_vehicles": onlineVehicles,
		"offline_vehicles": totalVehicles - onlineVehicles,
		"total_trips":     totalTrips,
	}, nil
}

func (s *TrackingService) GetActiveVehicles() ([]models.Vehicle, error) {
	conn, _ := facades.GetConnection("postgres")
	db := conn.DB

	var vehicles []models.Vehicle
	if err := db.Preload("Driver").Find(&vehicles).Error; err != nil {
		return nil, err
	}
	return vehicles, nil
}

func (s *TrackingService) GetVehicleHistory(uuid string) ([]models.VehicleTrack, error) {
	conn, _ := facades.GetConnection("postgres")
	db := conn.DB

	var vehicle models.Vehicle
	if err := db.Where("uuid = ?", uuid).First(&vehicle).Error; err != nil {
		return nil, err
	}

	var tracks []models.VehicleTrack
	if err := db.Where("vehicle_id = ?", vehicle.ID).Order("tracked_at desc").Limit(100).Find(&tracks).Error; err != nil {
		return nil, err
	}
	return tracks, nil
}

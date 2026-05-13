package services

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"golang_starter_kit_2025/app/helpers"
	"golang_starter_kit_2025/app/models"
	"golang_starter_kit_2025/facades"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type GPSPayload struct {
	VehicleID    string    `json:"vehicle_id"`
	DriverName   string    `json:"driver_name"`
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	Speed        float64   `json:"speed"`
	Heading      float64   `json:"heading"`
	Fuel         float64   `json:"fuel"`
	EngineStatus bool      `json:"engine_status"`
	Status       string    `json:"status"`
	Timestamp    time.Time `json:"timestamp"`
}

type MQTTService struct {
	Client mqtt.Client
	DB     *gorm.DB
	Redis  *redis.Client
}

func NewMQTTService() *MQTTService {
	conn, err := facades.GetConnection("postgres")
	if err != nil {
		log.Error().Err(err).Msg("Failed to get DB connection for MQTT Service")
	}

	redisClient := helpers.GetRedisClient()

	return &MQTTService{
		DB:    conn.DB,
		Redis: redisClient,
	}
}

func (s *MQTTService) ConnectAndSubscribe() {
	opts := mqtt.NewClientOptions()
	broker := os.Getenv("MQTT_BROKER")
	if broker == "" {
		broker = "tcp://mqtt:1883"
	}
	opts.AddBroker(broker)
	opts.SetClientID(os.Getenv("MQTT_CLIENT_ID"))
	opts.SetUsername(os.Getenv("MQTT_USER"))
	opts.SetPassword(os.Getenv("MQTT_PASSWORD"))

	opts.OnConnect = func(c mqtt.Client) {
		log.Info().Msg("Connected to MQTT Broker")
		// Subscribe to location updates
		topic := "fleet/+/location"
		if token := c.Subscribe(topic, 1, s.MessageHandler); token.Wait() && token.Error() != nil {
			log.Error().Err(token.Error()).Str("topic", topic).Msg("Failed to subscribe")
		} else {
			log.Info().Str("topic", topic).Msg("Subscribed to MQTT topic")
		}
	}

	opts.OnConnectionLost = func(c mqtt.Client, err error) {
		log.Error().Err(err).Msg("MQTT connection lost")
	}

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Error().Err(token.Error()).Msg("Failed to connect to MQTT broker")
		return
	}

	s.Client = client
}

func (s *MQTTService) MessageHandler(client mqtt.Client, msg mqtt.Message) {
	var payload GPSPayload
	if err := json.Unmarshal(msg.Payload(), &payload); err != nil {
		log.Error().Err(err).Msg("Failed to parse MQTT payload")
		return
	}

	// Process payload
	parsedUUID, err := uuid.Parse(payload.VehicleID)
	if err != nil {
		log.Error().Err(err).Msg("Invalid vehicle UUID")
		return
	}

	var vehicle models.Vehicle
	if err := s.DB.Where("uuid = ?", parsedUUID).First(&vehicle).Error; err != nil {
		log.Error().Err(err).Str("uuid", payload.VehicleID).Msg("Vehicle not found")
		return
	}

	// Insert track history
	track := models.VehicleTrack{
		UUID:         uuid.New(),
		VehicleID:    vehicle.ID,
		Latitude:     payload.Latitude,
		Longitude:    payload.Longitude,
		Speed:        payload.Speed,
		Heading:      payload.Heading,
		Fuel:         payload.Fuel,
		EngineStatus: payload.EngineStatus,
		Status:       payload.Status,
		TrackedAt:    payload.Timestamp,
	}

	if err := s.DB.Create(&track).Error; err != nil {
		log.Error().Err(err).Msg("Failed to save vehicle track")
	}

	// Update vehicle status
	now := time.Now()
	s.DB.Model(&models.VehicleStatus{}).Where("vehicle_id = ?", vehicle.ID).Updates(map[string]interface{}{
		"online_status": true,
		"last_seen":     &now,
		"updated_at":    now,
	})

	// Broadcast to Redis Pub/Sub
	redisPayload, _ := json.Marshal(map[string]interface{}{
		"vehicle_uuid":  vehicle.UUID.String(),
		"plate_number":  vehicle.PlateNumber,
		"latitude":      payload.Latitude,
		"longitude":     payload.Longitude,
		"speed":         payload.Speed,
		"heading":       payload.Heading,
		"fuel":          payload.Fuel,
		"engine_status": payload.EngineStatus,
		"status":        payload.Status,
		"tracked_at":    payload.Timestamp,
	})

	ctx := context.Background()
	if err := s.Redis.Publish(ctx, "realtime:tracking", redisPayload).Err(); err != nil {
		log.Error().Err(err).Msg("Failed to publish to Redis")
	}
}

func (s *MQTTService) Disconnect() {
	if s.Client != nil {
		s.Client.Disconnect(250)
		fmt.Println("MQTT Disconnected")
	}
}

package cmd

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"time"

	"golang_starter_kit_2025/app/models"
	"golang_starter_kit_2025/app/services"
	"golang_starter_kit_2025/facades"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v2"
)

var SimulateGPSCommand = &cli.Command{
	Name:  "gps:simulate",
	Usage: "Simulate Dummy GPS movements and publish to MQTT",
	Action: func(c *cli.Context) error {
		facades.ConnectDB()
		defer facades.CloseDB()

		conn, _ := facades.GetConnection("postgres")
		db := conn.DB

		var vehicles []models.Vehicle
		db.Preload("Driver").Find(&vehicles)

		if len(vehicles) == 0 {
			log.Warn().Msg("No vehicles found. Please run seeders first.")
			return nil
		}

		// MQTT setup
		opts := mqtt.NewClientOptions()
		broker := os.Getenv("MQTT_BROKER")
		if broker == "" {
			broker = "tcp://localhost:1883"
		}
		opts.AddBroker(broker)
		opts.SetClientID("dummy_gps_simulator")

		client := mqtt.NewClient(opts)
		if token := client.Connect(); token.Wait() && token.Error() != nil {
			return fmt.Errorf("MQTT connect error: %w", token.Error())
		}
		defer client.Disconnect(250)

		log.Info().Msgf("Started GPS Simulator for %d vehicles", len(vehicles))

		// Set initial coordinates (Surabaya)
		baseLat := -7.2575
		baseLng := 112.7521

		vehicleStates := make(map[string]*services.GPSPayload)
		for _, v := range vehicles {
			driverName := "Unknown"
			if v.Driver != nil {
				driverName = v.Driver.Name
			}
			vehicleStates[v.UUID.String()] = &services.GPSPayload{
				VehicleID:    v.UUID.String(),
				DriverName:   driverName,
				Latitude:     baseLat + (rand.Float64()-0.5)*0.1,
				Longitude:    baseLng + (rand.Float64()-0.5)*0.1,
				Speed:        40.0 + rand.Float64()*20.0,
				Heading:      rand.Float64() * 360,
				Fuel:         100.0,
				EngineStatus: true,
				Status:       "moving",
			}
		}

		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				for _, state := range vehicleStates {
					// Simulate movement
					state.Latitude += (rand.Float64() - 0.5) * 0.001
					state.Longitude += (rand.Float64() - 0.5) * 0.001
					state.Speed = 40.0 + rand.Float64()*40.0
					state.Heading = rand.Float64() * 360
					state.Fuel -= 0.01
					state.Timestamp = time.Now().UTC()

					payloadBytes, _ := json.Marshal(state)
					topic := fmt.Sprintf("fleet/%s/location", state.VehicleID)

					token := client.Publish(topic, 0, false, payloadBytes)
					token.Wait()
					if token.Error() != nil {
						log.Error().Err(token.Error()).Msg("Failed to publish GPS data")
					} else {
						log.Info().Str("vehicle_id", state.VehicleID).Msg("Published GPS location")
					}
				}
			}
		}
	},
}

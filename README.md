# Realtime Fleet Tracking System

A production-ready fleet tracking system built with **Golang**, **Vue 3**, **MQTT**, and **WebSockets**.

## 🏗️ Architecture

The system follows an event-driven architecture:
1.  **GPS Simulator**: Generates random vehicle movements and publishes them to the MQTT Broker.
2.  **MQTT Broker (Mosquitto)**: Handles incoming GPS data streams.
3.  **Go Backend (Consumer)**: Listens to MQTT, persists data to PostgreSQL, and broadcasts updates via Redis Pub/Sub.
4.  **WebSocket Gateway**: Bridges Redis Pub/Sub events to connected Vue.js clients.
5.  **Vue Dashboard**: Real-time map visualization using Leaflet.js.

## 🛠️ Technology Stack

- **Backend**: Golang 1.24 (Gin Gonic, GORM)
- **Frontend**: Vue 3 (TypeScript, Pinia, Leaflet.js)
- **Messaging**: Mosquitto (MQTT), Redis (Pub/Sub)
- **Database**: PostgreSQL 16
- **Infrastructure**: Docker & Docker Compose

## 🚀 Quick Start / Installation

### 1. Clone the Repository
```bash
git clone https://github.com/your-username/tracking-system.git
cd tracking-system
```

### 2. Prepare Environment Files
Copy the example environment files for both backend and frontend:
```bash
# Backend
cp backend/.env.example backend/.env

# Frontend
cp frontend/.env.example frontend/.env
```
*Note: The default `.env` values are optimized for this Docker environment.*

### 3. Build and Launch Services
```bash
docker-compose up -d --build
```

### 4. Database Initialization
After the containers are up, run the migrations and seeders:
```bash
# Run database migrations
docker-compose exec backend /main migrate:all --connection=postgres

# Seed dummy data (Vehicles, Drivers)
docker-compose exec backend /main db:seed DummyVehicleSeeder --connection=postgres
```

### 5. Run GPS Simulator
To start receiving real-time data, run the simulator in a separate terminal:
```bash
docker-compose exec backend /main gps:simulate
```

### 6. Access the Dashboard
Open your browser and navigate to:
**[http://localhost:5173/tracking/map](http://localhost:5173/tracking/map)**


---


## 📡 API Endpoints

- `GET /api/v1/tracking/stats`: Get overview counts (vehicles, trips, etc.)
- `GET /api/v1/tracking/vehicles`: List all active vehicles with latest position.
- `GET /api/v1/tracking/history/:uuid`: Get movement history for a specific vehicle.
- `WS /api/v1/ws`: Real-time WebSocket stream.

---

## 🔧 Troubleshooting

- **Container keeps restarting**: Check logs using `docker-compose logs backend`.
- **Port Conflict**: If port `5173`, `8080`, or `5433` is already in use, modify the `ports` mapping in `docker-compose.yml`.
- **WebSocket Connection Failed**: Ensure the backend container is running and the `ALLOWED_ORIGINS` in `.env` includes your dashboard URL.

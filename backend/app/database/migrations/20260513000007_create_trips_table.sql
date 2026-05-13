-- +++ UP Migration
CREATE TABLE trips (
    id BIGSERIAL PRIMARY KEY,
    uuid UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    vehicle_id BIGINT NOT NULL REFERENCES vehicles(id) ON DELETE CASCADE,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NULL,
    total_distance DOUBLE PRECISION DEFAULT 0,
    average_speed DOUBLE PRECISION DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_trips_vehicle_id ON trips(vehicle_id);
-- --- DOWN Migration
DROP TABLE IF EXISTS trips;

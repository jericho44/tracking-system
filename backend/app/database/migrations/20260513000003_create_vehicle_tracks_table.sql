-- +++ UP Migration
CREATE TABLE vehicle_tracks (
    id BIGSERIAL PRIMARY KEY,
    uuid UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    vehicle_id BIGINT NOT NULL REFERENCES vehicles(id) ON DELETE CASCADE,
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    speed DOUBLE PRECISION DEFAULT 0,
    heading DOUBLE PRECISION DEFAULT 0,
    fuel DOUBLE PRECISION DEFAULT 0,
    engine_status BOOLEAN DEFAULT false,
    status VARCHAR(50) DEFAULT 'offline',
    tracked_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_vehicle_tracks_vehicle_id ON vehicle_tracks(vehicle_id);
CREATE INDEX idx_vehicle_tracks_tracked_at ON vehicle_tracks(tracked_at);
-- --- DOWN Migration
DROP TABLE IF EXISTS vehicle_tracks;

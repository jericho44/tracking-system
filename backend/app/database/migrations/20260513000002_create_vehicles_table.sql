-- +++ UP Migration
CREATE TABLE vehicles (
    id BIGSERIAL PRIMARY KEY,
    uuid UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    vehicle_code VARCHAR(50) UNIQUE NOT NULL,
    vehicle_name VARCHAR(255) NOT NULL,
    plate_number VARCHAR(50) UNIQUE NOT NULL,
    status VARCHAR(50) DEFAULT 'offline',
    driver_id BIGINT NULL REFERENCES drivers(id) ON DELETE SET NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
-- --- DOWN Migration
DROP TABLE IF EXISTS vehicles;

-- +++ UP Migration
CREATE TABLE vehicle_status (
    id BIGSERIAL PRIMARY KEY,
    uuid UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    vehicle_id BIGINT NOT NULL UNIQUE REFERENCES vehicles(id) ON DELETE CASCADE,
    online_status BOOLEAN DEFAULT false,
    last_seen TIMESTAMP NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
-- --- DOWN Migration
DROP TABLE IF EXISTS vehicle_status;

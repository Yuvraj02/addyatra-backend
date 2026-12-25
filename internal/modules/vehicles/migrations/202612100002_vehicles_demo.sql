ALTER TABLE vehicles.vehicles
    ADD COLUMN IF NOT EXISTS driver_id uuid,
    ADD COLUMN IF NOT EXISTS route_id uuid,
    ADD COLUMN IF NOT EXISTS screen_width_cm integer NOT NULL DEFAULT 120,
    ADD COLUMN IF NOT EXISTS screen_height_cm integer NOT NULL DEFAULT 60,
    ADD COLUMN IF NOT EXISTS is_demo boolean NOT NULL DEFAULT false;

-- Normalize statuses toward active/inactive/maintenance.
UPDATE vehicles.vehicles SET status = 'active' WHERE status IN ('available', 'ACTIVE');
UPDATE vehicles.vehicles SET status = 'inactive' WHERE status IN ('INACTIVE');
UPDATE vehicles.vehicles SET status = 'maintenance' WHERE status IN ('MAINTENANCE');

ALTER TABLE vehicles.vehicles DROP CONSTRAINT IF EXISTS chk_vehicles_status;
ALTER TABLE vehicles.vehicles
    ADD CONSTRAINT chk_vehicles_status CHECK (status IN ('active', 'inactive', 'maintenance'));

CREATE INDEX IF NOT EXISTS idx_vehicles_driver ON vehicles.vehicles (driver_id);
CREATE INDEX IF NOT EXISTS idx_vehicles_route ON vehicles.vehicles (route_id);
CREATE INDEX IF NOT EXISTS idx_vehicles_is_demo ON vehicles.vehicles (is_demo);

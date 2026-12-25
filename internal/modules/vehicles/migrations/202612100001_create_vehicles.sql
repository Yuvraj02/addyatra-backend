CREATE TABLE vehicles.vehicles (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    plate_number text NOT NULL,
    vehicle_type text NOT NULL DEFAULT 'van',
    status       text NOT NULL DEFAULT 'available',
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_vehicles_plate UNIQUE (plate_number)
);

CREATE INDEX idx_vehicles_status ON vehicles.vehicles (status);

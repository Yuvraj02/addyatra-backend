ALTER TABLE routes.routes
    ADD COLUMN IF NOT EXISTS start_location text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS end_location text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS estimated_duration_minutes integer NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS distance_km numeric(8,2) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS is_demo boolean NOT NULL DEFAULT false;

CREATE INDEX IF NOT EXISTS idx_routes_is_demo ON routes.routes (is_demo);

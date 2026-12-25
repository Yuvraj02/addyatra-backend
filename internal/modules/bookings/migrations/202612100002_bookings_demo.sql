ALTER TABLE bookings.bookings
    ADD COLUMN IF NOT EXISTS vehicle_id uuid,
    ADD COLUMN IF NOT EXISTS price_cents bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS currency text NOT NULL DEFAULT 'INR',
    ADD COLUMN IF NOT EXISTS plan_type text NOT NULL DEFAULT 'weekly',
    ADD COLUMN IF NOT EXISTS is_demo boolean NOT NULL DEFAULT false;

ALTER TABLE bookings.bookings DROP CONSTRAINT IF EXISTS chk_bookings_status;
ALTER TABLE bookings.bookings
    ADD CONSTRAINT chk_bookings_status CHECK (status IN ('pending', 'confirmed', 'active', 'completed', 'cancelled', 'rejected'));

ALTER TABLE bookings.bookings DROP CONSTRAINT IF EXISTS chk_bookings_plan;
ALTER TABLE bookings.bookings
    ADD CONSTRAINT chk_bookings_plan CHECK (plan_type IN ('weekly', 'monthly'));

CREATE INDEX IF NOT EXISTS idx_bookings_vehicle ON bookings.bookings (vehicle_id);
CREATE INDEX IF NOT EXISTS idx_bookings_is_demo ON bookings.bookings (is_demo);
CREATE INDEX IF NOT EXISTS idx_bookings_created ON bookings.bookings (created_at);

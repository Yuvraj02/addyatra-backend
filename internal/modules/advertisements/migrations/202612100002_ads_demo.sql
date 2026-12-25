ALTER TABLE advertisements.advertisements
    ADD COLUMN IF NOT EXISTS is_demo boolean NOT NULL DEFAULT false;

CREATE INDEX IF NOT EXISTS idx_advertisements_is_demo ON advertisements.advertisements (is_demo);

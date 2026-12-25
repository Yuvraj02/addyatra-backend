ALTER TABLE businesses.businesses
    ADD COLUMN IF NOT EXISTS phone text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS category text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS is_demo boolean NOT NULL DEFAULT false;

CREATE INDEX IF NOT EXISTS idx_businesses_is_demo ON businesses.businesses (is_demo);

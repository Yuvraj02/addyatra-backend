ALTER TABLE analytics.events
    ADD COLUMN IF NOT EXISTS is_demo boolean NOT NULL DEFAULT false;

CREATE INDEX IF NOT EXISTS idx_analytics_events_is_demo ON analytics.events (is_demo);

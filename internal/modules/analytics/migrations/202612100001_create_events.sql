CREATE TABLE analytics.events (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type  text NOT NULL,
    entity_type text NOT NULL,
    entity_id   uuid NOT NULL,
    occurred_at timestamptz NOT NULL DEFAULT now(),
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_analytics_events_type ON analytics.events (event_type);
CREATE INDEX idx_analytics_events_entity ON analytics.events (entity_type, entity_id);
CREATE INDEX idx_analytics_events_occurred ON analytics.events (occurred_at);

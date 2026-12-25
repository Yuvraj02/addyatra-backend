-- business_id references businesses.businesses.id (no cross-schema FK).
CREATE TABLE advertisements.advertisements (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    business_id uuid NOT NULL,
    title       text NOT NULL,
    media_url   text NOT NULL DEFAULT '',
    media_type  text NOT NULL DEFAULT 'image',
    status      text NOT NULL DEFAULT 'draft',
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_advertisements_business ON advertisements.advertisements (business_id);
CREATE INDEX idx_advertisements_status ON advertisements.advertisements (status);

-- businesses schema ownership.
-- owner_user_id references users.users.id (no cross-schema FK).
CREATE TABLE businesses.businesses (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id uuid NOT NULL,
    name          text NOT NULL,
    status        text NOT NULL DEFAULT 'active',
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_businesses_owner ON businesses.businesses (owner_user_id);
CREATE INDEX idx_businesses_status ON businesses.businesses (status);

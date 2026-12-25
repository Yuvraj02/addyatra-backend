-- auth schema ownership: credential material.
-- user_id references users.users.id at the application layer (no cross-schema FK).
CREATE TABLE auth.credentials (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       uuid NOT NULL,
    password_hash text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_credentials_user_id UNIQUE (user_id)
);

CREATE INDEX idx_credentials_user_id ON auth.credentials (user_id);

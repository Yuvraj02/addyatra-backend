-- Soft references across modules; consistency enforced in services.
CREATE TABLE bookings.bookings (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    business_id       uuid NOT NULL,
    advertisement_id  uuid NOT NULL,
    route_id          uuid NOT NULL,
    customer_user_id  uuid NOT NULL,
    status            text NOT NULL DEFAULT 'pending',
    starts_at         timestamptz NOT NULL,
    ends_at           timestamptz NOT NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT chk_bookings_window CHECK (ends_at > starts_at)
);

CREATE INDEX idx_bookings_customer ON bookings.bookings (customer_user_id);
CREATE INDEX idx_bookings_status ON bookings.bookings (status);
CREATE INDEX idx_bookings_window ON bookings.bookings (starts_at, ends_at);

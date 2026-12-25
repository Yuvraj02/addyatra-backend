-- booking_id references bookings.bookings.id (no cross-schema FK).
CREATE TABLE payments.payments (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id   uuid NOT NULL,
    amount_cents bigint NOT NULL CHECK (amount_cents >= 0),
    currency     text NOT NULL DEFAULT 'INR',
    status       text NOT NULL DEFAULT 'pending',
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_payments_booking ON payments.payments (booking_id);
CREATE INDEX idx_payments_status ON payments.payments (status);

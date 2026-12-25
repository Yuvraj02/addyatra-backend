ALTER TABLE payments.payments
    ADD COLUMN IF NOT EXISTS refunded_cents bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS paid_at timestamptz,
    ADD COLUMN IF NOT EXISTS is_demo boolean NOT NULL DEFAULT false;

ALTER TABLE payments.payments DROP CONSTRAINT IF EXISTS chk_payments_status;
ALTER TABLE payments.payments
    ADD CONSTRAINT chk_payments_status CHECK (status IN ('pending', 'succeeded', 'failed', 'refunded'));

ALTER TABLE payments.payments DROP CONSTRAINT IF EXISTS chk_payments_refund;
ALTER TABLE payments.payments
    ADD CONSTRAINT chk_payments_refund CHECK (refunded_cents >= 0 AND refunded_cents <= amount_cents);

CREATE INDEX IF NOT EXISTS idx_payments_paid_at ON payments.payments (paid_at);
CREATE INDEX IF NOT EXISTS idx_payments_is_demo ON payments.payments (is_demo);

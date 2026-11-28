-- [fork] Bangla QR payments: the transaction ID a payer submits after scanning.
--
-- Bangla QR has no API, so an admin confirms each order by checking the
-- transaction ID against their bank / wallet app. One claim per order; the payer
-- can correct it until the order is confirmed or rejected.
-- Upstream ignores this table, so switching back to the upstream image is safe.

CREATE TABLE IF NOT EXISTS fork_banglaqr_claims (
    order_id     BIGINT       PRIMARY KEY REFERENCES payment_orders(id) ON DELETE CASCADE,
    trx_id       VARCHAR(64)  NOT NULL,
    submitted_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    reviewed_at  TIMESTAMPTZ,
    reviewed_by  BIGINT,
    -- pending: waiting for an admin; confirmed / rejected: reviewed.
    status       VARCHAR(10)  NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'rejected'))
);

CREATE INDEX IF NOT EXISTS idx_fork_banglaqr_claims_status ON fork_banglaqr_claims (status, submitted_at);

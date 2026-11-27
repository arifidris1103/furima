-- +goose Up

-- One payment per order. Amounts are whole yen.
CREATE TABLE payments (
    id             TEXT        PRIMARY KEY,
    -- UNIQUE makes CreatePayment idempotent on order_id.
    order_id       TEXT        NOT NULL UNIQUE,
    buyer_id       TEXT        NOT NULL,
    seller_id      TEXT        NOT NULL,
    amount_jpy     BIGINT      NOT NULL CHECK (amount_jpy > 0),
    -- Kept for the price-outlier fraud rule.
    category       TEXT        NOT NULL,
    state          TEXT        NOT NULL DEFAULT 'PENDING'
                               CHECK (state IN ('PENDING', 'SUCCEEDED', 'FAILED', 'CANCELLED',
                                                'REFUNDED', 'PAYOUT_HELD', 'PAID_OUT')),
    failure_reason TEXT,
    psp_charge_id  TEXT        UNIQUE,
    -- Fraud check 1 said "review": hold the payout when the order completes.
    risk_review    BOOLEAN     NOT NULL DEFAULT false,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Card-testing and velocity rules: a buyer's recent payments.
CREATE INDEX payments_by_buyer ON payments (buyer_id, created_at);
-- Repeat-pair rule: trades between one buyer and one seller.
CREATE INDEX payments_by_pair ON payments (buyer_id, seller_id, created_at);
-- Price-outlier rule: recent prices in a category.
CREATE INDEX payments_by_category ON payments (category, created_at);

-- Every PSP webhook event we've applied. The primary key rejects duplicates.
CREATE TABLE psp_events (
    event_id    TEXT        PRIMARY KEY,
    type        TEXT        NOT NULL,
    received_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Every fraud decision, so "why was this blocked?" always has an answer.
CREATE TABLE risk_assessments (
    payment_id    TEXT        NOT NULL REFERENCES payments (id),
    checkpoint    TEXT        NOT NULL CHECK (checkpoint IN ('charge', 'payout')),
    score         INTEGER     NOT NULL,
    decision      TEXT        NOT NULL CHECK (decision IN ('allow', 'review', 'block')),
    rule_hits     TEXT[]      NOT NULL DEFAULT '{}',
    rules_version TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (payment_id, checkpoint)
);

-- Double-entry ledger. The entries of one transaction share a txn_id and
-- must sum to zero.
CREATE TABLE ledger_entries (
    id         BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    txn_id     TEXT        NOT NULL,
    -- psp_clearing, escrow, fees, or seller:<user id>
    account    TEXT        NOT NULL,
    amount_jpy BIGINT      NOT NULL CHECK (amount_jpy <> 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ledger_entries_by_txn ON ledger_entries (txn_id);

-- Should always be empty. Tests check it after every scenario.
CREATE VIEW ledger_unbalanced AS
SELECT txn_id, sum(amount_jpy) AS total
FROM ledger_entries
GROUP BY txn_id
HAVING sum(amount_jpy) <> 0;

-- Events waiting to be published. See pkg/outbox.
CREATE TABLE outbox (
    id           BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id     TEXT        NOT NULL UNIQUE,
    subject      TEXT        NOT NULL,
    key          TEXT        NOT NULL,
    payload      BYTEA       NOT NULL,
    traceparent  TEXT        NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ
);
CREATE INDEX outbox_unpublished ON outbox (id) WHERE published_at IS NULL;

-- Events this service has already applied. See pkg/inbox.
CREATE TABLE inbox (
    event_id     TEXT        PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE inbox;
DROP TABLE outbox;
DROP VIEW ledger_unbalanced;
DROP TABLE ledger_entries;
DROP TABLE risk_assessments;
DROP TABLE psp_events;
DROP TABLE payments;

-- +goose Up

-- One row per purchase attempt. Prices are whole yen.
CREATE TABLE orders (
    id              TEXT        PRIMARY KEY,
    listing_id      TEXT        NOT NULL,
    buyer_id        TEXT        NOT NULL,
    -- The seller and price come back from ReserveListing, so they stay
    -- empty while the order is CREATED.
    seller_id       TEXT,
    price_jpy       BIGINT      CHECK (price_jpy > 0),
    state           TEXT        NOT NULL DEFAULT 'CREATED'
                                CHECK (state IN ('CREATED', 'PENDING_PAYMENT', 'PAID',
                                                 'SHIPPED', 'COMPLETED', 'CANCELLED')),
    idempotency_key TEXT        NOT NULL,
    payment_id      TEXT,
    tracking_no     TEXT,
    cancel_reason   TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- A retry with the same key finds this order instead of creating another.
    UNIQUE (buyer_id, idempotency_key),
    -- Past CREATED, an order always knows its seller and price.
    CHECK (state IN ('CREATED', 'CANCELLED') OR (seller_id IS NOT NULL AND price_jpy IS NOT NULL)),
    -- Nobody buys their own listing.
    CHECK (seller_id IS NULL OR seller_id <> buyer_id)
);

-- The sweeper's query: orders still waiting for payment, oldest first.
CREATE INDEX orders_pending_payment ON orders (updated_at) WHERE state = 'PENDING_PAYMENT';

-- ListMyOrders, for buyers and for sellers.
CREATE INDEX orders_by_buyer ON orders (buyer_id, created_at DESC, id DESC);
CREATE INDEX orders_by_seller ON orders (seller_id, created_at DESC, id DESC);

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
DROP TABLE orders;

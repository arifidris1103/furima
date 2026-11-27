-- +goose Up

-- One row per item for sale. Prices are whole yen.
CREATE TABLE listings (
    id                TEXT        PRIMARY KEY,
    seller_id         TEXT        NOT NULL,
    title             TEXT        NOT NULL CHECK (char_length(title) BETWEEN 1 AND 100),
    description       TEXT        NOT NULL DEFAULT '',
    category          TEXT        NOT NULL,
    price_jpy         BIGINT      NOT NULL CHECK (price_jpy BETWEEN 300 AND 9999999),
    status            TEXT        NOT NULL DEFAULT 'ON_SALE'
                                  CHECK (status IN ('ON_SALE', 'RESERVED', 'SOLD')),
    -- The order holding the item: set exactly when it is RESERVED or SOLD.
    reserved_order_id TEXT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((status = 'ON_SALE') = (reserved_order_id IS NULL))
);

-- ListListings pages newest first on (created_at, id).
CREATE INDEX listings_newest ON listings (created_at DESC, id DESC);

-- Events this service has already applied. See pkg/inbox.
CREATE TABLE inbox (
    event_id     TEXT        PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE inbox;
DROP TABLE listings;

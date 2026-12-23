CREATE TABLE payments (
    transaction_id    uuid        PRIMARY KEY DEFAULT uuidv7(),
    merchant_id       text        NOT NULL CHECK (char_length(merchant_id) BETWEEN 1 AND 255),
    merchant_order_id text        NOT NULL CHECK (char_length(merchant_order_id) BETWEEN 1 AND 255),
    request_hash      bytea       NOT NULL CHECK (octet_length(request_hash) = 32),
    amount_minor      bigint      NOT NULL CHECK (amount_minor > 0),
    currency          text        NOT NULL CHECK (currency IN ('TWD', 'USD', 'JPY')),
    status            text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'succeeded', 'failed')),
    psp_reference     text,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT payments_merchant_order_key UNIQUE (merchant_id, merchant_order_id)
);

CREATE INDEX payments_created_at_idx ON payments (created_at DESC, transaction_id DESC);

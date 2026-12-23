-- TODO(T-02): the constraints and indexes are added after gate 3.
CREATE TABLE payments (
    transaction_id    uuid        DEFAULT uuidv7(),
    merchant_id       text,
    merchant_order_id text,
    request_hash      bytea,
    amount_minor      bigint,
    currency          text,
    status            text        DEFAULT 'pending',
    psp_reference     text,
    created_at        timestamptz DEFAULT now(),
    updated_at        timestamptz DEFAULT now()
);

ALTER TABLE operations
    ADD COLUMN dest_currency TEXT,
    ADD COLUMN dest_amount_cents BIGINT,
    ADD COLUMN fx_rate TEXT;

ALTER TABLE operations ADD CONSTRAINT operations_fx_check CHECK (
    (
        dest_currency IS NULL
        AND dest_amount_cents IS NULL
        AND fx_rate IS NULL
    )
    OR (
        dest_currency IS NOT NULL
        AND dest_amount_cents IS NOT NULL
        AND fx_rate IS NOT NULL
    )
);

CREATE TABLE bank_balances (
    bank_id BIGINT NOT NULL REFERENCES banks (id) ON DELETE CASCADE,
    currency TEXT NOT NULL,
    balance_cents BIGINT NOT NULL,
    PRIMARY KEY (bank_id, currency)
);

INSERT INTO bank_balances (bank_id, currency, balance_cents)
SELECT id, currency, balance_cents FROM banks;

ALTER TABLE operations ADD COLUMN currency TEXT;

UPDATE operations AS o
SET currency = b.currency
FROM banks AS b
WHERE o.bank_id = b.id
  AND o.type IN ('add', 'spend', 'set', 'transfer');

ALTER TABLE banks DROP COLUMN balance_cents;
ALTER TABLE banks DROP COLUMN currency;

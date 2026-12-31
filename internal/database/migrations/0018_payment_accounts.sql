-- The restaurant's own bKash, Nagad and Bangla QR accounts, one row per method. Money goes straight
-- to them: Bosho only shows the number (on the guest's phone) and the QR (on the counter screen and
-- the printed bill).
CREATE TABLE payment_accounts (
  restaurant_id BIGINT  NOT NULL REFERENCES restaurants(id),
  method        TEXT    NOT NULL,                -- bkash, nagad, bangla_qr
  enabled       BOOLEAN NOT NULL DEFAULT FALSE,
  number        TEXT    NOT NULL DEFAULT '',     -- merchant number; empty for bangla_qr
  qr            TEXT    NOT NULL DEFAULT '',     -- uploaded picture, a name in photo storage
  on_phone      BOOLEAN NOT NULL DEFAULT FALSE,  -- guests may pay to the number from their phone
  on_bill       BOOLEAN NOT NULL DEFAULT FALSE,  -- the QR shows at the counter and on the printed bill
  PRIMARY KEY (restaurant_id, method)
);
ALTER TABLE payment_accounts ENABLE ROW LEVEL SECURITY;

-- "I have paid", sent by a guest with the transaction id. It is only a claim: the bill is paid when
-- staff have seen the money and confirm.
CREATE TABLE payment_claims (
  id            BIGSERIAL PRIMARY KEY,
  restaurant_id BIGINT NOT NULL REFERENCES restaurants(id),
  session_id    BIGINT NOT NULL REFERENCES table_sessions(id),
  method        TEXT   NOT NULL,
  trx_id        TEXT   NOT NULL,
  amount        BIGINT NOT NULL,                 -- the bill's total when the guest paid
  guest_name    TEXT   NOT NULL DEFAULT '',
  status        TEXT   NOT NULL DEFAULT 'pending', -- pending, confirmed, declined, replaced (paid another way, or closed)
  created_at    BIGINT NOT NULL,
  decided_at    BIGINT NOT NULL DEFAULT 0,
  decided_by    TEXT   NOT NULL DEFAULT ''
);
ALTER TABLE payment_claims ENABLE ROW LEVEL SECURITY;
CREATE INDEX idx_claims_session ON payment_claims(session_id);
-- A transaction id counts once per restaurant; one that staff declined (a typing mistake) may be sent again.
CREATE UNIQUE INDEX idx_claims_trx ON payment_claims(restaurant_id, method, trx_id) WHERE status <> 'declined';
-- A group has at most one claim waiting.
CREATE UNIQUE INDEX idx_claims_pending ON payment_claims(session_id) WHERE status = 'pending';

ALTER TABLE payments ADD COLUMN trx_id TEXT NOT NULL DEFAULT '';

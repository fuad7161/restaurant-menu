-- Outreach (internal/server/outreach.go): restaurants the platform admin contacts on WhatsApp,
-- with where each one stands, and the message and picture to send. Admin only; nothing here is
-- sent automatically: the admin opens each chat and presses send.
CREATE TABLE leads (
  id          BIGSERIAL PRIMARY KEY,
  restaurant  TEXT   NOT NULL,
  phone       TEXT   NOT NULL DEFAULT '',     -- WhatsApp number as 8801XXXXXXXXX; '' = none yet
  area        TEXT   NOT NULL DEFAULT '',
  email       TEXT   NOT NULL DEFAULT '',
  status      TEXT   NOT NULL DEFAULT 'new',
  note        TEXT   NOT NULL DEFAULT '',
  sent_at     BIGINT NOT NULL DEFAULT 0,      -- first message sent; 0 = not yet
  followed_at BIGINT NOT NULL DEFAULT 0,      -- follow-up sent; 0 = not yet
  created_at  BIGINT NOT NULL,
  updated_at  BIGINT NOT NULL,
  CONSTRAINT leads_status_check CHECK (status IN ('new','sent','follow','replied','client','no'))
);
CREATE UNIQUE INDEX idx_leads_phone ON leads (phone) WHERE phone <> '';
CREATE INDEX idx_leads_status ON leads (status, sent_at);

-- One row (id 1): the messages, the picture (a name in the photo store) and the admin's own
-- WhatsApp number for trying a message first.
CREATE TABLE outreach_settings (
  id         INTEGER PRIMARY KEY CHECK (id = 1),
  first_msg  TEXT NOT NULL DEFAULT '',
  follow_msg TEXT NOT NULL DEFAULT '',
  picture    TEXT NOT NULL DEFAULT '',
  test_phone TEXT NOT NULL DEFAULT ''
);

-- Plans (internal/server/plans.go): Free, Pro and Business. The platform admin sets a business's
-- plan by hand (there is no online payment yet), with an optional last paid day. After that day
-- the business has the Free plan's limits again; nothing it already has is removed.
ALTER TABLE businesses ADD COLUMN plan       TEXT   NOT NULL DEFAULT 'free';
ALTER TABLE businesses ADD COLUMN plan_until BIGINT NOT NULL DEFAULT 0;  -- Unix seconds, end of the last paid day; 0 = no end date
ALTER TABLE businesses ADD CONSTRAINT businesses_plan_check CHECK (plan IN ('free','pro','business'));

-- Counting a business's dishes for the plan limit.
CREATE INDEX idx_menu_items_live ON menu_items(restaurant_id) WHERE NOT deleted;

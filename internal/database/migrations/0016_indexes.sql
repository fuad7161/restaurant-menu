-- Indexes for the queries that run most often or read the most rows. Plain CREATE INDEX (not
-- CONCURRENTLY, which can't run inside the migration's transaction): at Bosho's size each one
-- takes well under a second, and lock_timeout (see migrate) stops it from waiting on a busy table.

-- Dashboard, reports and the closing report read a restaurant's orders by time; the old index
-- (restaurant_id, status) made them read every order the restaurant ever had.
CREATE INDEX IF NOT EXISTS idx_orders_restaurant_time ON orders(restaurant_id, placed_at);

-- Guest screens check a group's calls, payment and review on every refresh.
CREATE INDEX IF NOT EXISTS idx_calls_session ON waiter_calls(session_id);
CREATE INDEX IF NOT EXISTS idx_payments_session ON payments(session_id);
CREATE INDEX IF NOT EXISTS idx_reviews_session ON reviews(session_id);

-- The dish sheet reads a dish's options.
CREATE INDEX IF NOT EXISTS idx_item_options_item ON item_options(menu_item_id);

-- Every login deletes expired sessions.
CREATE INDEX IF NOT EXISTS idx_staff_sessions_expires ON staff_sessions(expires_at);

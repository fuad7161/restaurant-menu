-- Owners who sign up with Google may have no password of their own. Their password_hash is then a
-- random one nobody knows, and My account offers "Set a password" without asking for the current one.
ALTER TABLE staff_users ADD COLUMN password_set BOOLEAN NOT NULL DEFAULT TRUE;

-- Supabase also serves every table in the public schema through its own web API, to anyone who has
-- the project's anon key, unless row level security is on. Bosho never uses that API: with row level
-- security on and no policies, it returns no rows and refuses writes. The app itself is not affected, because
-- it connects as the owner of the tables, and owners skip row level security.
-- A migration that creates a table must also run ALTER TABLE ... ENABLE ROW LEVEL SECURITY on it
-- (TestRowLevelSecurity checks this).
DO $$
DECLARE t record;
BEGIN
  FOR t IN SELECT schemaname, tablename FROM pg_tables
           WHERE schemaname = current_schema() AND tableowner = current_user AND NOT rowsecurity
           ORDER BY tablename LOOP
    EXECUTE format('ALTER TABLE %I.%I ENABLE ROW LEVEL SECURITY', t.schemaname, t.tablename);
  END LOOP;
END $$;

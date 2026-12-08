-- Extra informatie per auditregel (bv. SQL-console). Idempotent; draait na audit.sql.
ALTER TABLE audit_events ADD COLUMN IF NOT EXISTS detail TEXT NOT NULL DEFAULT '';

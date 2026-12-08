-- Gegenereerd door DevTeam2 uit features/audit/spec.yaml (PostgreSQL)

CREATE TABLE IF NOT EXISTS "audit_events" (
  "id" CHAR(36) NOT NULL PRIMARY KEY,
  "tenant_id" VARCHAR(64) NOT NULL,
  "actor" VARCHAR(100) NOT NULL,
  "action" VARCHAR(100) NOT NULL,
  "entity" VARCHAR(100) NOT NULL DEFAULT '',
  "entity_id" VARCHAR(200) NOT NULL DEFAULT '',
  "occurred_at" TIMESTAMPTZ NOT NULL,
  "request_id" VARCHAR(100) NOT NULL DEFAULT '',
  "ip" VARCHAR(64) NOT NULL DEFAULT '',
  "detail" TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS ix_audit_events_tenant_id ON "audit_events" ("tenant_id");

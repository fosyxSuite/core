-- Gegenereerd door DevTeam2 uit features/operations/spec.yaml (PostgreSQL)

CREATE TABLE IF NOT EXISTS "operations" (
  "id" CHAR(36) NOT NULL PRIMARY KEY,
  "tenant_id" BIGINT NOT NULL,
  "cluster_id" BIGINT NOT NULL,
  "op_type" VARCHAR(40) NOT NULL,
  "status" VARCHAR(20) NOT NULL,
  "reason" TEXT NOT NULL DEFAULT '',
  "progress" INT NOT NULL,
  "created_at" TIMESTAMPTZ NOT NULL,
  "updated_at" TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS ix_operations_status ON "operations" ("status");

CREATE TABLE IF NOT EXISTS "op_steps" (
  "id" CHAR(36) NOT NULL PRIMARY KEY,
  "operation_id" CHAR(36) NOT NULL,
  "seq" INT NOT NULL,
  "name" VARCHAR(60) NOT NULL,
  "status" VARCHAR(20) NOT NULL,
  "resumable" BOOLEAN NOT NULL DEFAULT FALSE,
  "updated_at" TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS ix_op_steps_operation_id ON "op_steps" ("operation_id");

CREATE TABLE IF NOT EXISTS "op_logs" (
  "id" CHAR(36) NOT NULL PRIMARY KEY,
  "operation_id" CHAR(36) NOT NULL,
  "step_seq" INT NOT NULL,
  "level" VARCHAR(10) NOT NULL,
  "message" TEXT NOT NULL,
  "created_at" TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS ix_op_logs_operation_id ON "op_logs" ("operation_id");

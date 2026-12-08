package operations

import (
	"context"

	"fosyx-platform/platform"
)

// schemaStatements zijn de indexen die de gegenereerde migratie niet maakt (idempotent, PostgreSQL).
var schemaStatements = []string{
	`CREATE INDEX IF NOT EXISTS ix_operations_status ON "operations" ("status", "id")`,
	`CREATE UNIQUE INDEX IF NOT EXISTS uq_op_steps_operation_seq ON "op_steps" ("operation_id", "seq")`,
	`CREATE INDEX IF NOT EXISTS ix_op_logs_operation ON "op_logs" ("operation_id", "id")`,
	`CREATE INDEX IF NOT EXISTS ix_op_logs_created ON "op_logs" ("created_at")`,
}

// EnsureSchema maakt de indexen aan. Zonder database (geheugenopslag) doet het niets.
func EnsureSchema(ctx context.Context, deps platform.Deps) error {
	if deps.DB == nil {
		return nil
	}
	for _, q := range schemaStatements {
		if _, err := deps.DB.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

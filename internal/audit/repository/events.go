package repository

import (
	"context"
	"database/sql"
)

type Events struct{ Tx *sql.Tx }

func (r Events) RecordAuditEvent(ctx context.Context, id, actorID, event string, at int64) error {
	_, err := r.Tx.ExecContext(ctx, "INSERT INTO audit_logs(id,actor_id,event,created_at) VALUES(?,?,?,?)", id, actorID, event, at)
	return err
}

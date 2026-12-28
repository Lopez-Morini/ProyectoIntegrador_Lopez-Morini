package repository

import (
	"context"
	"database/sql"
)

type Sessions struct{ Tx *sql.Tx }

func (r Sessions) CreateSession(ctx context.Context, id, userID string, at int64) error {
	_, err := r.Tx.ExecContext(ctx, "INSERT INTO sessions(id,user_id,created_at) VALUES(?,?,?)", id, userID, at)
	return err
}

func (r Sessions) RevokeUserSessions(ctx context.Context, id string, at int64) error {
	_, err := r.Tx.ExecContext(ctx, "UPDATE sessions SET revoked_at=max(created_at,?) WHERE user_id=? AND revoked_at IS NULL", at, id)
	return err
}

func (r Sessions) RevokeAllSessions(ctx context.Context, at int64) error {
	_, err := r.Tx.ExecContext(ctx, "UPDATE sessions SET revoked_at=max(created_at,?) WHERE revoked_at IS NULL", at)
	return err
}

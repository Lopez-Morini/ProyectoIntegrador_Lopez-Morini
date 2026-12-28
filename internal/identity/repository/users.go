package repository

import (
	"context"
	"database/sql"
)

type Users struct{ Tx *sql.Tx }

func (r Users) CreateUser(ctx context.Context, id, role string, at int64) error {
	_, err := r.Tx.ExecContext(ctx, "INSERT INTO users(id,role,created_at) VALUES(?,?,?)", id, role, at)
	return err
}

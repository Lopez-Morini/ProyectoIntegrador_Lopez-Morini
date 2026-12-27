package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/admin"
)

var _ admin.Transactions = (*Store)(nil)

func transaction(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if rollback := tx.Rollback(); rollback != nil && !errors.Is(rollback, sql.ErrTxDone) {
			err = errors.Join(err, rollback)
		}
	}()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Within(ctx context.Context, fn func(admin.Repositories) error) error {
	return transaction(ctx, s.db, func(tx *sql.Tx) error {
		r := repositories{tx}
		return fn(admin.Repositories{Identity: r, Access: r, Inventory: r, Assignments: r, Audit: r})
	})
}

type repositories struct{ tx *sql.Tx }

func (r repositories) InsertUser(ctx context.Context, id, role string, at int64) error {
	_, err := r.tx.ExecContext(ctx, "INSERT INTO users(id,role,created_at) VALUES(?,?,?)", id, role, at)
	return err
}

func (r repositories) InsertSession(ctx context.Context, id, userID string, at int64) error {
	_, err := r.tx.ExecContext(ctx, "INSERT INTO sessions(id,user_id,created_at) VALUES(?,?,?)", id, userID, at)
	return err
}

func (r repositories) InsertRobot(ctx context.Context, id, modelID string, at int64) error {
	_, err := r.tx.ExecContext(ctx, "INSERT INTO robots(id,model_id,created_at) VALUES(?,?,?)", id, modelID, at)
	return err
}

func (r repositories) Assign(ctx context.Context, userID, robotID string, at int64) error {
	_, err := r.tx.ExecContext(ctx, "INSERT INTO user_robots(user_id,robot_id,created_at) VALUES(?,?,?)", userID, robotID, at)
	return err
}

func (r repositories) Record(ctx context.Context, id, actorID, event string, at int64) error {
	_, err := r.tx.ExecContext(ctx, "INSERT INTO audit_logs(id,actor_id,event,created_at) VALUES(?,?,?,?)", id, actorID, event, at)
	return err
}

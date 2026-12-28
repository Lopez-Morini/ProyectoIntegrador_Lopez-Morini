package repository

import (
	"context"
	"database/sql"
)

type Robots struct{ Tx *sql.Tx }

func (r Robots) CreateRobot(ctx context.Context, id, modelID string, at int64) error {
	_, err := r.Tx.ExecContext(ctx, "INSERT INTO robots(id,model_id,created_at) VALUES(?,?,?)", id, modelID, at)
	return err
}

func (r Robots) AssignRobot(ctx context.Context, userID, robotID string, at int64) error {
	_, err := r.Tx.ExecContext(ctx, "INSERT INTO user_robots(user_id,robot_id,created_at) VALUES(?,?,?)", userID, robotID, at)
	return err
}

package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/unitofwork"
)

func TestAssignmentIsolation(t *testing.T) {
	s := seeded(t, pathFor(t))
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	const otherRobot = "00000000-0000-4000-8000-000000000006"
	const otherMonitor = "00000000-0000-4000-8000-000000000007"
	must(t, s.Within(ctx, func(r unitofwork.Repositories) error {
		if err := r.Identity.CreateUser(ctx, otherMonitor, "monitor", 6); err != nil {
			return err
		}
		if err := r.Inventory.CreateRobot(ctx, otherRobot, "salus", 7); err != nil {
			return err
		}
		if err := r.Assignments.AssignRobot(ctx, monitor, otherRobot, 8); err != nil {
			return err
		}
		return r.Assignments.AssignRobot(ctx, otherMonitor, robot, 9)
	}))
	checkCount(t, s.db, "SELECT count(*) FROM user_robots", 3)
	_, err := s.db.ExecContext(ctx, "DELETE FROM robots WHERE id=?", robot)
	must(t, err)
	var userID, robotID string
	must(t, s.db.QueryRowContext(ctx, "SELECT user_id,robot_id FROM user_robots").Scan(&userID, &robotID))
	if userID != monitor || robotID != otherRobot {
		t.Fatal("asignación de otra instancia afectada")
	}
	checkCount(t, s.db, "SELECT count(*) FROM user_robots", 1)
	checkCount(t, s.db, "SELECT count(*) FROM sessions WHERE revoked_at IS NULL", 1)
	checkCount(t, s.db, "SELECT count(*) FROM audit_logs", 1)
}

func TestTransactionScope(t *testing.T) {
	s := openTest(t, pathFor(t))
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var users unitofwork.Identity
	must(t, s.Within(ctx, func(r unitofwork.Repositories) error {
		users = r.Identity
		return nil
	}))
	if err := users.CreateUser(ctx, manager, "admin", 1); !errors.Is(err, sql.ErrTxDone) {
		t.Fatalf("repositorio fuera de transacción: %v", err)
	}
	canceled, stop := context.WithCancel(ctx)
	defer stop()
	err := s.Within(canceled, func(r unitofwork.Repositories) error {
		if err := seed(canceled, r); err != nil {
			return err
		}
		stop()
		return nil
	})
	if !errors.Is(err, context.Canceled) && !errors.Is(err, sql.ErrTxDone) {
		t.Fatalf("commit tras cancelación: %v", err)
	}
	must(t, s.Within(ctx, func(r unitofwork.Repositories) error { return seed(ctx, r) }))
}

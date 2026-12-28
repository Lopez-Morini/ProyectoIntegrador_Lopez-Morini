package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	access "github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/access/repository"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/unitofwork"
)

const (
	monitor = "00000000-0000-4000-8000-000000000001"
	manager = "00000000-0000-4000-8000-000000000002"
	robot   = "00000000-0000-4000-8000-000000000003"
	session = "00000000-0000-4000-8000-000000000004"
	audit   = "00000000-0000-4000-8000-000000000005"
)

func pathFor(t *testing.T) string { return filepath.Join(t.TempDir(), "private", "salus ?#.db") }
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func openTest(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(t.Context(), path)
	must(t, err)
	t.Cleanup(func() { must(t, s.Close()) })
	return s
}
func checkCount(t *testing.T, db *sql.DB, query string, want int) {
	t.Helper()
	var n int
	must(t, db.QueryRowContext(t.Context(), query).Scan(&n))
	if n != want {
		t.Fatalf("%s: got %d, want %d", query, n, want)
	}
}
func seed(ctx context.Context, r unitofwork.Repositories) error {
	if err := r.Identity.CreateUser(ctx, manager, "admin", 1); err != nil {
		return err
	}
	if err := r.Identity.CreateUser(ctx, monitor, "monitor", 1); err != nil {
		return err
	}
	if err := r.Inventory.CreateRobot(ctx, robot, "salus", 2); err != nil {
		return err
	}
	if err := r.Assignments.AssignRobot(ctx, monitor, robot, 3); err != nil {
		return err
	}
	if err := r.Access.CreateSession(ctx, session, monitor, 4); err != nil {
		return err
	}
	return r.Audit.RecordAuditEvent(ctx, audit, monitor, "created", 5)
}
func seeded(t *testing.T, path string) *Store {
	t.Helper()
	s := openTest(t, path)
	must(t, s.Within(t.Context(), func(r unitofwork.Repositories) error { return seed(t.Context(), r) }))
	return s
}
func TestOpenAndReopen(t *testing.T) {
	path := pathFor(t)
	s := seeded(t, path)
	if s.db.Stats().MaxOpenConnections != 1 {
		t.Fatal("pool")
	}
	checkCount(t, s.db, "SELECT count(*) FROM pragma_table_list WHERE strict=1", 6)
	for _, suffix := range []string{"", "-wal", "-shm"} {
		info, err := os.Stat(path + suffix)
		must(t, err)
		if info.Mode().Perm() != 0600 {
			t.Fatal(info.Mode())
		}
	}
	must(t, s.Close())
	s = openTest(t, path)
	must(t, s.Ready(t.Context()))
	checkCount(t, s.db, "SELECT count(*) FROM user_robots", 1)
}
func TestConstraints(t *testing.T) {
	s := seeded(t, pathFor(t))
	for _, q := range []string{
		"INSERT INTO users VALUES('bad','admin',1,0)",
		"UPDATE users SET role='owner'",
		"UPDATE users SET active=2",
		"UPDATE users SET active=0 WHERE role='admin'",
		"DELETE FROM users WHERE role='admin'",
		"UPDATE users SET role='monitor' WHERE role='admin'",
		"INSERT INTO user_robots SELECT * FROM user_robots",
		"INSERT INTO user_robots SELECT users.id,robots.id,0 FROM users,robots WHERE role='admin'",
		"UPDATE user_robots SET user_id=(SELECT id FROM users WHERE role='admin')",
		"UPDATE user_robots SET robot_id=user_id",
		"UPDATE sessions SET user_id=id",
		"UPDATE sessions SET revoked_at=0",
		"UPDATE robots SET model_id=''",
	} {
		if _, err := s.db.ExecContext(t.Context(), q); err == nil {
			t.Errorf("accepted %s", q)
		}
	}
	_, err := s.db.ExecContext(t.Context(), "UPDATE users SET role='admin' WHERE role='monitor'")
	must(t, err)
	checkCount(t, s.db, "SELECT count(*) FROM user_robots", 0)
	checkCount(t, s.db, "SELECT count(*) FROM sessions WHERE revoked_at IS NOT NULL", 1)
	_, err = s.db.ExecContext(t.Context(), "DELETE FROM users WHERE id=?", monitor)
	must(t, err)
	checkCount(t, s.db, "SELECT count(*) FROM sessions", 0)
	checkCount(t, s.db, "SELECT count(*) FROM audit_logs", 1)
}
func TestTransactionRollback(t *testing.T) {
	s := openTest(t, pathFor(t))
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	failure := errors.New("abort")
	err := s.Within(ctx, func(r unitofwork.Repositories) error {
		if err := seed(ctx, r); err != nil {
			return err
		}
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
	for _, table := range []string{"users", "robots", "sessions", "user_robots", "audit_logs"} {
		checkCount(t, s.db, "SELECT count(*) FROM "+table, 0)
	}
}
func TestConcurrentAdmins(t *testing.T) {
	s := seeded(t, pathFor(t))
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, err := s.db.ExecContext(ctx, "UPDATE users SET role='admin'")
	must(t, err)
	start := make(chan struct{})
	done := make(chan error, 2)
	for _, id := range []string{manager, monitor} {
		go func() {
			<-start
			done <- transaction(ctx, s.db, func(tx *sql.Tx) error {
				_, err := tx.ExecContext(ctx, "UPDATE users SET active=0 WHERE id=?", id)
				return err
			})
		}()
	}
	close(start)
	a, b := <-done, <-done
	if (a == nil) == (b == nil) || ctx.Err() != nil {
		t.Fatalf("updates %v %v", a, b)
	}
	checkCount(t, s.db, "SELECT count(*) FROM users WHERE active=1", 1)
}
func TestMigrations(t *testing.T) {
	ctx := t.Context()
	path, err := prepare(pathFor(t), true)
	must(t, err)
	db, err := connect(path, false)
	must(t, err)
	defer db.Close()
	must(t, migrate(ctx, db, migrations[:1]))
	_, err = db.ExecContext(ctx, "INSERT INTO users(id,role,created_at) VALUES(?,'admin',1)", manager)
	must(t, err)
	if migrate(ctx, db, []string{accounts, fleet, "CREATE TABLE partial(a); INVALID SQL;"}) == nil {
		t.Fatal("expected migration failure")
	}
	checkCount(t, db, "PRAGMA user_version", 1)
	checkCount(t, db, "SELECT count(*) FROM sqlite_schema WHERE name IN ('robots','partial')", 0)
	must(t, db.Close())
	s := openTest(t, path)
	checkCount(t, s.db, "PRAGMA user_version", len(migrations))
	checkCount(t, s.db, "SELECT count(*) FROM users", 1)
}
func TestIncompatible(t *testing.T) {
	for _, q := range []string{"PRAGMA user_version=42", "DROP TRIGGER users_promote", "PRAGMA user_version=0"} {
		path := pathFor(t)
		s := openTest(t, path)
		_, err := s.db.ExecContext(t.Context(), q)
		must(t, err)
		must(t, s.Close())
		if _, err = Open(t.Context(), path); !errors.Is(err, ErrSchema) {
			t.Fatalf("%s: %v", q, err)
		}
		if err = RestoreForTest(t.Context(), path, pathFor(t)); !errors.Is(err, ErrSchema) {
			t.Fatal(err)
		}
	}
}
func TestBackup(t *testing.T) {
	ctx := t.Context()
	path, copyPath, dest := pathFor(t), pathFor(t), pathFor(t)
	s := seeded(t, path)
	_, err := s.db.ExecContext(ctx, "UPDATE users SET active=0 WHERE role='monitor'")
	must(t, err)
	must(t, s.Backup(ctx, copyPath))
	if !errors.Is(s.Backup(ctx, copyPath), os.ErrExist) {
		t.Fatal("backup overwritten")
	}
	_, err = s.db.ExecContext(ctx, "DELETE FROM users WHERE role='monitor'")
	must(t, err)
	if !errors.Is(RestoreForTest(ctx, copyPath, path), os.ErrExist) {
		t.Fatal("overwrote live database")
	}
	must(t, RestoreForTest(ctx, copyPath, dest))
	restored := openTest(t, dest)
	checkCount(t, restored.db, "SELECT count(*) FROM sessions WHERE revoked_at IS NOT NULL", 1)
	checkCount(t, restored.db, "SELECT count(*) FROM users WHERE active=0", 1)
	checkCount(t, restored.db, "SELECT count(*) FROM user_robots", 1)
	checkCount(t, s.db, "SELECT count(*) FROM sessions", 0)
}
func TestUnsafeFiles(t *testing.T) {
	path := pathFor(t)
	s := openTest(t, path)
	must(t, s.Close())
	must(t, os.Chmod(path, 0644))
	must(t, os.Symlink(path, path+".link"))
	for _, p := range []string{path, path + ".link", ":memory:", "file:foo", ""} {
		if _, err := Open(t.Context(), p); err == nil {
			t.Errorf("opened %q", p)
		}
	}
}

func TestCommitFailure(t *testing.T) {
	s := openTest(t, pathFor(t))
	ctx := t.Context()
	err := transaction(ctx, s.db, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "PRAGMA defer_foreign_keys=ON")
		must(t, err)
		must(t, access.Sessions{Tx: tx}.CreateSession(ctx, session, monitor, 1))
		return nil
	})
	if err == nil {
		t.Fatal("commit accepted invalid FK")
	}
	checkCount(t, s.db, "SELECT count(*) FROM sessions", 0)
	must(t, s.Within(ctx, func(r unitofwork.Repositories) error { return seed(ctx, r) }))
}

func TestRejectInvalidBackup(t *testing.T) {
	ctx := t.Context()
	path := pathFor(t)
	s := openTest(t, path)
	_, err := s.db.ExecContext(ctx, "PRAGMA foreign_keys=OFF")
	must(t, err)
	_, err = s.db.ExecContext(ctx, "INSERT INTO sessions(id,user_id,created_at) VALUES(?,?,1)", session, monitor)
	must(t, err)
	dest := pathFor(t)
	if err = s.Backup(ctx, dest); err == nil {
		t.Fatal("backup accepted invalid FK")
	}
	if _, err = os.Stat(dest); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("invalid backup published")
	}
	must(t, s.Close())
	if err = RestoreForTest(ctx, path, dest); err == nil {
		t.Fatal("restore accepted invalid FK")
	}
}

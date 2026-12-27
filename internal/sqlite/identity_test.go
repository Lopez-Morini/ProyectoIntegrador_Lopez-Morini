package sqlite

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity"
)

func TestCredentialsUpgradeAndRevocation(t *testing.T) {
	ctx := t.Context()
	path, err := prepare(pathFor(t), true)
	must(t, err)
	db, err := connect(path, false)
	must(t, err)
	must(t, migrate(ctx, db, migrations[:2]))
	must(t, transaction(ctx, db, func(tx *sql.Tx) error { return repositories{tx}.InsertUser(ctx, manager, "admin", 1) }))
	must(t, db.Close())
	s := openTest(t, path)
	checkCount(t, s.db, "SELECT count(*) FROM users", 1)
	checkCount(t, s.db, "SELECT count(*) FROM credentials", 0)
	repo := s.Credentials()
	service := identity.New(repo, nil, nil, time.Now)
	err = service.Bootstrap(ctx, "root", "Admin", func(identity.Secret) error { return nil })
	if !errors.Is(err, identity.ErrConflict) {
		t.Fatal("bootstrap must check users, not credentials")
	}
	_, err = s.db.ExecContext(ctx, "INSERT INTO sessions(id,user_id,created_at) VALUES(?,?,1)", session, manager)
	must(t, err)
	must(t, repo.Write(ctx, func(tx identity.Tx) error { return tx.RevokeAll(ctx, 2) }))
	checkCount(t, s.db, "SELECT count(*) FROM sessions WHERE revoked_at=2", 1)
}

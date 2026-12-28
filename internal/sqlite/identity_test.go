package sqlite

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/adapter"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
	identityrepo "github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/repository"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/service"
)

func TestCredentialsUpgradeAndRevocation(t *testing.T) {
	ctx := t.Context()
	path, err := prepare(pathFor(t), true)
	must(t, err)
	db, err := connect(path, false)
	must(t, err)
	must(t, migrate(ctx, db, migrations[:2]))
	must(t, transaction(ctx, db, func(tx *sql.Tx) error { return identityrepo.Users{Tx: tx}.CreateUser(ctx, manager, "admin", 1) }))
	must(t, db.Close())
	s := openTest(t, path)
	checkCount(t, s.db, "SELECT count(*) FROM users", 1)
	checkCount(t, s.db, "SELECT count(*) FROM credentials", 0)
	repo := s.Credentials()
	credentials := service.New(repo, adapter.NewPasswords(), nil, nil, time.Now)
	err = credentials.CreateFirstAdmin(ctx, "root", "Admin", func(domain.Secret) error { return nil })
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatal("bootstrap must check users, not credentials")
	}
	_, err = s.db.ExecContext(ctx, "INSERT INTO sessions(id,user_id,created_at) VALUES(?,?,1)", session, manager)
	must(t, err)
	must(t, repo.WithinTransaction(ctx, func(tx service.Tx) error { return tx.RevokeAllSessions(ctx, 2) }))
	checkCount(t, s.db, "SELECT count(*) FROM sessions WHERE revoked_at=2", 1)
}

func TestPasswordChangeRevocationIsAtomic(t *testing.T) {
	ctx := t.Context()
	s := openTest(t, pathFor(t))
	p := adapter.NewPasswords()
	credentials := service.New(s.Credentials(), p, nil, nil, time.Now)
	var temp domain.Secret
	must(t, credentials.CreateFirstAdmin(ctx, "root", "Admin", func(value domain.Secret) error {
		temp = value
		return nil
	}))
	proof, err := credentials.VerifyPassword(ctx, "root", temp)
	must(t, err)
	_, err = s.db.ExecContext(ctx, "INSERT INTO users(id,role,created_at) VALUES(?,'monitor',1)", monitor)
	must(t, err)
	const previous = "00000000-0000-4000-8000-000000000008"
	const unrelated = "00000000-0000-4000-8000-000000000009"
	_, err = s.db.ExecContext(ctx, `INSERT INTO sessions(id,user_id,created_at,revoked_at)
		VALUES(?,?,1,NULL),(?,?,2,3),(?,?,1,NULL)`,
		session, proof.UserID(), previous, proof.UserID(), unrelated, monitor)
	must(t, err)
	_, err = s.db.ExecContext(ctx, "CREATE TEMP TRIGGER reject_event BEFORE INSERT ON audit_logs BEGIN SELECT RAISE(ABORT,'audit offline'); END")
	must(t, err)
	next := p.GeneratePassword()
	if credentials.ChangePassword(ctx, proof, next, domain.Secret{}) == nil {
		t.Fatal("cambio sin auditoría")
	}
	checkCount(t, s.db, "SELECT count(*) FROM sessions WHERE revoked_at IS NULL", 2)
	_, err = s.db.ExecContext(ctx, "DROP TRIGGER reject_event")
	must(t, err)
	must(t, credentials.ChangePassword(ctx, proof, next, domain.Secret{}))
	checkCount(t, s.db, "SELECT count(*) FROM sessions WHERE revoked_at=3", 1)
	checkCount(t, s.db, "SELECT count(*) FROM sessions WHERE revoked_at IS NULL", 1)
	checkCount(t, s.db, "SELECT count(*) FROM sessions JOIN users ON users.id=sessions.user_id WHERE users.role='monitor' AND revoked_at IS NULL", 1)
	checkCount(t, s.db, "SELECT count(*) FROM audit_logs WHERE event='password.change'", 1)
}

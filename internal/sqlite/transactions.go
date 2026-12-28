package sqlite

import (
	"context"
	"database/sql"
	"errors"

	accessrepo "github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/access/repository"
	auditrepo "github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/audit/repository"
	fleetrepo "github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/fleet/repository"
	identityrepo "github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/repository"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/service"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/unitofwork"
)

var _ unitofwork.Transactions = (*Store)(nil)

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

func (s *Store) Within(ctx context.Context, fn func(unitofwork.Repositories) error) error {
	return transaction(ctx, s.db, func(tx *sql.Tx) error {
		return fn(unitofwork.Repositories{
			Identity:    identityrepo.Users{Tx: tx},
			Access:      accessrepo.Sessions{Tx: tx},
			Inventory:   fleetrepo.Robots{Tx: tx},
			Assignments: fleetrepo.Robots{Tx: tx},
			Audit:       auditrepo.Events{Tx: tx},
		})
	})
}

func (s *Store) Credentials() service.Repository {
	return identityrepo.NewCredentials(s.db, func(ctx context.Context, fn func(*sql.Tx) error) error { return transaction(ctx, s.db, fn) })
}

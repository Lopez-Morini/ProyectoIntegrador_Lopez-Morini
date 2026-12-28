package repository

import (
	"context"
	"database/sql"
	"errors"

	access "github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/access/repository"
	audit "github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/audit/repository"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/service"
	"github.com/google/uuid"
)

type runTransaction func(context.Context, func(*sql.Tx) error) error

func NewCredentials(db *sql.DB, run runTransaction) service.Repository {
	return credentialStore{credentialReader{db}, run}
}

type credentialReader struct {
	q interface {
		QueryContext(context.Context, string, ...any) (*sql.Rows, error)
		QueryRowContext(context.Context, string, ...any) *sql.Row
	}
}

type credentialStore struct {
	credentialReader
	run runTransaction
}

type credentialTx struct {
	credentialReader
	tx *sql.Tx
	access.Sessions
}

func (s credentialStore) WithinTransaction(ctx context.Context, fn func(service.Tx) error) error {
	return s.run(ctx, func(tx *sql.Tx) error { return fn(credentialTx{credentialReader{tx}, tx, access.Sessions{Tx: tx}}) })
}

const accountSQL = `SELECT u.id,c.username,c.name,u.role,u.active,c.password_hash,
 COALESCE(c.password_copy,''),c.setup_until
 FROM users u JOIN credentials c ON u.id=c.user_id`

func scanAccount(row interface{ Scan(...any) error }) (domain.Account, error) {
	var a domain.Account
	var hash, copy string
	err := row.Scan(&a.ID, &a.Username, &a.Name, &a.Role, &a.Active, &hash, &copy, &a.SetupUntil)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Account{}, domain.ErrDenied
	}
	if err != nil {
		return domain.Account{}, err
	}
	a.Hash = domain.NewSecret(hash)
	a.Copy = domain.NewSecret(copy)
	return a, nil
}

func (r credentialReader) FindAccountByUsername(ctx context.Context, username string) (domain.Account, error) {
	return scanAccount(r.q.QueryRowContext(ctx, accountSQL+" WHERE c.username=?", username))
}

func (r credentialReader) ListAccounts(ctx context.Context) ([]domain.Account, error) {
	var accounts []domain.Account
	err := r.visitAccounts(ctx, func(a domain.Account) error {
		accounts = append(accounts, a)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return accounts, nil
}

// CheckAccountsUnchanged compara también altas y bajas sin retener una segunda lista.
func (r credentialTx) CheckAccountsUnchanged(ctx context.Context, snapshot []domain.Account) error {
	i := 0
	err := r.visitAccounts(ctx, func(a domain.Account) error {
		if i >= len(snapshot) || snapshot[i] != a {
			return domain.ErrConflict
		}
		i++
		return nil
	})
	if err != nil {
		return err
	}
	if i != len(snapshot) {
		return domain.ErrConflict
	}
	return nil
}

func (r credentialReader) visitAccounts(ctx context.Context, visit func(domain.Account) error) error {
	rows, err := r.q.QueryContext(ctx, accountSQL+" ORDER BY u.id")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		a, err := scanAccount(rows)
		if err != nil {
			return err
		}
		if err := visit(a); err != nil {
			return err
		}
	}
	return rows.Err()
}

func (r credentialTx) HasUsers(ctx context.Context) (bool, error) {
	var exists bool
	err := r.tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users)").Scan(&exists)
	return exists, err
}

func (r credentialTx) CreateAccount(ctx context.Context, a domain.Account, at int64) error {
	if err := (Users{Tx: r.tx}).CreateUser(ctx, a.ID, a.Role, at); err != nil {
		return err
	}
	result, err := r.tx.ExecContext(ctx, `INSERT INTO credentials(user_id,username,name,password_hash,password_copy,setup_until)
 VALUES(?,?,?,?,NULLIF(?,''),?) ON CONFLICT(username) DO NOTHING`, a.ID, a.Username, a.Name, a.Hash.Reveal(), a.Copy.Reveal(), a.SetupUntil)
	return changed(result, err)
}

func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}

func (r credentialTx) UpdatePassword(ctx context.Context, a domain.Account) error {
	return changed(r.tx.ExecContext(ctx, `UPDATE credentials SET password_hash=?,password_copy=NULLIF(?,''),setup_until=? WHERE user_id=?`, a.Hash.Reveal(), a.Copy.Reveal(), a.SetupUntil, a.ID))
}

func (r credentialTx) ConsumeTemporaryPassword(ctx context.Context, id string) error {
	return changed(r.tx.ExecContext(ctx, "UPDATE credentials SET setup_until=-1 WHERE user_id=? AND setup_until>0", id))
}

func (r credentialTx) UpdatePasswordCopy(ctx context.Context, id string, copy domain.Secret) error {
	return changed(r.tx.ExecContext(ctx, "UPDATE credentials SET password_copy=? WHERE user_id=?", copy.Reveal(), id))
}

func (r credentialTx) RecordAuditEvent(ctx context.Context, actor, event string, at int64) error {
	return (audit.Events{Tx: r.tx}).RecordAuditEvent(ctx, uuid.NewString(), actor, event, at)
}

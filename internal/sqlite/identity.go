package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity"
	"github.com/google/uuid"
)

// Credentials usa el mismo pool y coordinador transaccional de T06.
func (s *Store) Credentials() identity.Repository {
	return credentialStore{credentialReader{s.db}, s.db}
}

type credentialReader struct {
	q interface {
		queryer
		QueryRowContext(context.Context, string, ...any) *sql.Row
	}
}

type credentialStore struct {
	credentialReader
	db *sql.DB
}

type credentialTx struct {
	credentialReader
	tx *sql.Tx
}

func (s credentialStore) Write(ctx context.Context, fn func(identity.Tx) error) error {
	return transaction(ctx, s.db, func(tx *sql.Tx) error { return fn(credentialTx{credentialReader{tx}, tx}) })
}

const accountSQL = `SELECT u.id,c.username,c.name,u.role,u.active,c.password_hash,
 COALESCE(c.password_copy,''),c.setup_until
 FROM users u JOIN credentials c ON u.id=c.user_id`

func scanAccount(row interface{ Scan(...any) error }) (identity.Account, error) {
	var a identity.Account
	var hash, copy string
	err := row.Scan(&a.ID, &a.Username, &a.Name, &a.Role, &a.Active, &hash, &copy, &a.SetupUntil)
	if errors.Is(err, sql.ErrNoRows) {
		return identity.Account{}, identity.ErrDenied
	}
	if err != nil {
		return identity.Account{}, err
	}
	a.Hash = identity.NewSecret(hash)
	a.Copy = identity.NewSecret(copy)
	return a, nil
}

func (r credentialReader) Lookup(ctx context.Context, username string) (identity.Account, error) {
	return scanAccount(r.q.QueryRowContext(ctx, accountSQL+" WHERE c.username=?", username))
}

func (r credentialReader) Accounts(ctx context.Context) ([]identity.Account, error) {
	rows, err := r.q.QueryContext(ctx, accountSQL+" ORDER BY u.id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []identity.Account
	for rows.Next() {
		a, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, a)
	}
	return result, rows.Err()
}

func (r credentialTx) Insert(ctx context.Context, a identity.Account, at int64) error {
	if a.Role == "admin" {
		var exists bool
		if err := r.tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users)").Scan(&exists); err != nil {
			return err
		}
		if exists {
			return identity.ErrConflict
		}
	}
	if err := (repositories{r.tx}).InsertUser(ctx, a.ID, a.Role, at); err != nil {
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
		return identity.ErrConflict
	}
	return nil
}

func (r credentialTx) Replace(ctx context.Context, a identity.Account) error {
	return changed(r.tx.ExecContext(ctx, `UPDATE credentials SET password_hash=?,password_copy=NULLIF(?,''),setup_until=? WHERE user_id=?`, a.Hash.Reveal(), a.Copy.Reveal(), a.SetupUntil, a.ID))
}

func (r credentialTx) Revoke(ctx context.Context, id string, at int64) error {
	_, err := r.tx.ExecContext(ctx, "UPDATE sessions SET revoked_at=max(created_at,?) WHERE user_id=? AND revoked_at IS NULL", at, id)
	return err
}

func (r credentialTx) RevokeAll(ctx context.Context, at int64) error {
	_, err := r.tx.ExecContext(ctx, "UPDATE sessions SET revoked_at=max(created_at,?) WHERE revoked_at IS NULL", at)
	return err
}

func (r credentialTx) Record(ctx context.Context, actor, event string, at int64) error {
	return (repositories{r.tx}).Record(ctx, uuid.NewString(), actor, event, at)
}

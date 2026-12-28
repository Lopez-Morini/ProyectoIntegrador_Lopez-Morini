package service

import (
	"context"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
)

func (s *Service) RevealPassword(ctx context.Context, p Proof, username string) (domain.Secret, error) {
	actor, err := s.authorize(ctx, p)
	if err != nil {
		return domain.Secret{}, err
	}
	target, err := s.repo.FindAccountByUsername(ctx, username)
	if err != nil {
		return domain.Secret{}, err
	}
	if target.ID == actor.ID || target.Role != "monitor" || s.vault == nil {
		return domain.Secret{}, domain.ErrDenied
	}
	value, err := s.vault.OpenPassword(target.ID, target.Copy)
	if err != nil {
		return domain.Secret{}, err
	}
	err = s.repo.WithinTransaction(ctx, func(tx Tx) error {
		if err := recheck(ctx, tx, actor, target); err != nil {
			return err
		}
		return tx.RecordAuditEvent(ctx, actor.ID, "password.reveal", s.now().UnixMilli())
	})
	if err != nil {
		return domain.Secret{}, err
	}
	return value, nil
}

func (s *Service) ResetPassword(ctx context.Context, p Proof, username string) (domain.Secret, error) {
	actor, err := s.authorize(ctx, p)
	if err != nil {
		return domain.Secret{}, err
	}
	target, err := s.repo.FindAccountByUsername(ctx, username)
	if err != nil {
		return domain.Secret{}, err
	}
	if target.ID == actor.ID {
		return domain.Secret{}, domain.ErrDenied
	}
	updated := target
	password, err := s.prepareTemporaryPassword(ctx, &updated)
	if err != nil {
		return domain.Secret{}, err
	}
	err = s.repo.WithinTransaction(ctx, func(tx Tx) error {
		if err := recheck(ctx, tx, actor, target); err != nil {
			return err
		}
		at := s.now().UnixMilli()
		if err := savePassword(ctx, tx, updated, at); err != nil {
			return err
		}
		return tx.RecordAuditEvent(ctx, actor.ID, "password.reset", at)
	})
	if err != nil {
		return domain.Secret{}, err
	}
	return password, nil
}

// RotatePasswordKeys requiere cargar primero el archivo con la nueva clave activa y todas
// las anteriores. Si falla una copia no se confirma ninguna modificación.
func (s *Service) RotatePasswordKeys(ctx context.Context, p Proof) error {
	actor, err := s.authorize(ctx, p)
	if err != nil {
		return err
	}
	if s.vault == nil {
		return domain.ErrVault
	}
	accounts, err := s.repo.ListAccounts(ctx)
	if err != nil {
		return err
	}
	copies := make([]domain.Secret, len(accounts))
	for i, a := range accounts {
		if err := ctx.Err(); err != nil {
			return err
		}
		if a.Role != "monitor" {
			continue
		}
		password, err := s.vault.OpenPassword(a.ID, a.Copy)
		if err != nil {
			return err
		}
		copies[i] = s.vault.SealPassword(a.ID, password)
	}
	return s.repo.WithinTransaction(ctx, func(tx Tx) error {
		if err := recheck(ctx, tx, actor); err != nil {
			return err
		}
		if err := tx.CheckAccountsUnchanged(ctx, accounts); err != nil {
			return err
		}
		for i, a := range accounts {
			if a.Role != "monitor" {
				continue
			}
			if err := tx.UpdatePasswordCopy(ctx, a.ID, copies[i]); err != nil {
				return err
			}
		}
		now := s.now().UnixMilli()
		if err := tx.RevokeAllSessions(ctx, now); err != nil {
			return err
		}
		return tx.RecordAuditEvent(ctx, actor.ID, "vault.rotate", now)
	})
}

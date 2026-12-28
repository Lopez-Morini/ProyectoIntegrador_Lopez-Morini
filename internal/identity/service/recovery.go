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
	copies := make([]domain.Account, 0, len(accounts))
	for _, a := range accounts {
		if a.Role != "monitor" {
			continue
		}
		password, err := s.vault.OpenPassword(a.ID, a.Copy)
		if err != nil {
			return err
		}
		a.Copy = s.vault.SealPassword(a.ID, password)
		copies = append(copies, a)
	}
	return s.repo.WithinTransaction(ctx, func(tx Tx) error {
		if err := recheck(ctx, tx, actor); err != nil {
			return err
		}
		current, err := tx.ListAccounts(ctx)
		if err != nil {
			return err
		}
		if len(current) != len(accounts) {
			return domain.ErrConflict
		}
		for i, a := range current {
			if a != accounts[i] {
				return domain.ErrConflict
			}
		}
		for _, a := range copies {
			if err = tx.UpdatePasswordCopy(ctx, a.ID, a.Copy); err != nil {
				return err
			}
		}
		now := s.now().UnixMilli()
		if err = tx.RevokeAllSessions(ctx, now); err != nil {
			return err
		}
		return tx.RecordAuditEvent(ctx, actor.ID, "vault.rotate", now)
	})
}

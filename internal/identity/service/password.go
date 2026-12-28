package service

import (
	"context"
	"errors"
	"strings"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
)

// Verified solo acredita este paso de contraseña. El cambio inicial requiere
// el resultado opaco de una verificación correcta, nunca un ID del navegador.
type Verified struct{ account domain.Account }

func (v Verified) UserID() string { return v.account.ID }

func (v Verified) MustChange() bool { return v.account.SetupUntil != 0 }

func (Verified) String() string { return "[verified]" }

func (Verified) GoString() string { return "[verified]" }

func (s *Service) VerifyPassword(ctx context.Context, username string, password domain.Secret) (Verified, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if !domain.ValidUsername(username) {
		return Verified{}, domain.ErrDenied
	}
	a, err := s.repo.FindAccountByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, domain.ErrDenied) {
			// También derivar en ausencia de cuenta.
			if e := s.passwords.DummyVerification(ctx); e != nil {
				return Verified{}, e
			}
		}
		return Verified{}, err
	}
	if err = s.passwords.VerifyPassword(ctx, password, a.Hash); err != nil {
		return Verified{}, err
	}
	err = s.repo.WithinTransaction(ctx, func(tx Tx) error {
		if err := recheck(ctx, tx, a); err != nil {
			return err
		}
		if !a.Active {
			return domain.ErrDenied
		}
		if a.SetupUntil == 0 {
			return nil
		}
		if a.SetupUntil <= s.now().UnixMilli() {
			return domain.ErrDenied
		}
		a.SetupUntil = -1
		return tx.ConsumeTemporaryPassword(ctx, a.ID)
	})
	if err != nil {
		return Verified{}, err
	}
	return Verified{a}, nil
}

func (s *Service) ChangePassword(ctx context.Context, v Verified, next, code domain.Secret) error {
	a := v.account
	if !a.Active {
		return domain.ErrDenied
	}
	if a.Role == "admin" && a.SetupUntil == 0 {
		if s.factor == nil || s.factor.ConsumeTOTP(ctx, a.ID, code) != nil {
			return domain.ErrDenied
		}
	}
	if err := s.passwords.VerifyPassword(ctx, next, a.Hash); err == nil {
		return domain.ErrInvalid
	} else if !errors.Is(err, domain.ErrDenied) {
		return err
	}
	updated := a
	if err := s.preparePassword(ctx, &updated, next); err != nil {
		return err
	}
	return s.repo.WithinTransaction(ctx, func(tx Tx) error {
		if err := recheck(ctx, tx, a); err != nil {
			return err
		}
		at := s.now().UnixMilli()
		if err := savePassword(ctx, tx, updated, at); err != nil {
			return err
		}
		return tx.RecordAuditEvent(ctx, a.ID, "password.change", at)
	})
}

func savePassword(ctx context.Context, tx Tx, a domain.Account, at int64) error {
	if err := tx.UpdatePassword(ctx, a); err != nil {
		return err
	}
	return tx.RevokeUserSessions(ctx, a.ID, at)
}

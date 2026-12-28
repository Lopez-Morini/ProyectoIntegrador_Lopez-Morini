package service

import (
	"context"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
)

// CreateFirstAdmin reserva la entrega local antes de confirmar el primer administrador.
// El llamador debe descartar el archivo si la transacción no se confirma.
func (s *Service) CreateFirstAdmin(ctx context.Context, username, name string, deliver func(domain.Secret) error) error {
	a, err := domain.NewAccount(username, name, "admin")
	if err != nil {
		return err
	}
	password, err := s.prepareTemporaryPassword(ctx, &a)
	if err != nil {
		return err
	}
	if err = deliver(password); err != nil {
		return err
	}
	return s.repo.WithinTransaction(ctx, func(tx Tx) error {
		exists, err := tx.HasUsers(ctx)
		if err != nil {
			return err
		}
		if exists {
			return domain.ErrConflict
		}
		now := s.now().UnixMilli()
		if err := tx.CreateAccount(ctx, a, now); err != nil {
			return err
		}
		return tx.RecordAuditEvent(ctx, a.ID, "admin.bootstrap", now)
	})
}

// CreateMonitor conserva como definitiva una clave inicial explícita.
// Solo devuelve la clave cuando el servidor la generó.
func (s *Service) CreateMonitor(ctx context.Context, p Proof, username, name string, initial *domain.Secret) (domain.Secret, error) {
	actor, err := s.authorize(ctx, p)
	if err != nil {
		return domain.Secret{}, err
	}
	a, err := domain.NewAccount(username, name, "monitor")
	if err != nil {
		return domain.Secret{}, err
	}
	var input domain.Secret
	if initial == nil {
		input, err = s.prepareTemporaryPassword(ctx, &a)
	} else {
		err = s.preparePassword(ctx, &a, *initial)
	}
	if err != nil {
		return domain.Secret{}, err
	}
	err = s.repo.WithinTransaction(ctx, func(tx Tx) error {
		if err := recheck(ctx, tx, actor); err != nil {
			return err
		}
		now := s.now().UnixMilli()
		if err := tx.CreateAccount(ctx, a, now); err != nil {
			return err
		}
		return tx.RecordAuditEvent(ctx, actor.ID, "monitor.create", now)
	})
	if err != nil || initial != nil {
		return domain.Secret{}, err
	}
	return input, nil
}

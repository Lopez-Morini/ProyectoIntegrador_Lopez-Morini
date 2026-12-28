package service

import (
	"context"
	"time"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
)

type Service struct {
	repo      Repository
	vault     Vault
	factor    SecondFactor
	now       func() time.Time
	passwords Passwords
}

func New(repo Repository, passwords Passwords, vault Vault, factor SecondFactor, now func() time.Time) *Service {
	return &Service{repo: repo, vault: vault, factor: factor, now: now, passwords: passwords}
}

type Proof struct {
	Username       string
	Password, Code domain.Secret `json:"-"`
}

func (s *Service) authorize(ctx context.Context, p Proof) (domain.Account, error) {
	if s.factor == nil {
		return domain.Account{}, domain.ErrDenied
	}
	a, err := s.repo.FindAccountByUsername(ctx, p.Username)
	if err != nil {
		return domain.Account{}, err
	}
	if !a.Active || a.Role != "admin" || a.SetupUntil != 0 {
		return domain.Account{}, domain.ErrDenied
	}
	if err = s.passwords.VerifyPassword(ctx, p.Password, a.Hash); err != nil {
		return domain.Account{}, err
	}
	if s.factor.ConsumeTOTP(ctx, a.ID, p.Code) != nil {
		return domain.Account{}, domain.ErrDenied
	}
	return a, nil
}

// Releer después de Argon2 y MFA. Para mutaciones, usar siempre el lector de la transacción.
func recheck(ctx context.Context, reader AccountReader, accounts ...domain.Account) error {
	for _, old := range accounts {
		current, err := reader.FindAccountByUsername(ctx, old.Username)
		if err != nil {
			return err
		}
		if current != old {
			return domain.ErrConflict
		}
	}
	return nil
}

func (s *Service) preparePassword(ctx context.Context, a *domain.Account, input domain.Secret) error {
	value, err := domain.ValidatePassword(a.Username, input)
	if err != nil {
		return err
	}
	hash, err := s.passwords.HashPassword(ctx, value)
	if err != nil {
		return err
	}
	a.Hash = hash
	a.SetupUntil = 0
	if a.Role == "monitor" {
		if s.vault == nil {
			return domain.ErrVault
		}
		a.Copy = s.vault.SealPassword(a.ID, domain.NewSecret(value))
	}
	return nil
}

func (s *Service) prepareTemporaryPassword(ctx context.Context, a *domain.Account) (domain.Secret, error) {
	password := s.passwords.GeneratePassword()
	if err := s.preparePassword(ctx, a, password); err != nil {
		return domain.Secret{}, err
	}
	a.SetupUntil = s.now().Add(24 * time.Hour).UnixMilli()
	return password, nil
}

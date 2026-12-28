package service

import (
	"context"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
)

type AccountReader interface {
	FindAccountByUsername(context.Context, string) (domain.Account, error)
}

type Repository interface {
	AccountReader
	ListAccounts(context.Context) ([]domain.Account, error)
	WithinTransaction(context.Context, func(Tx) error) error
}

type Tx interface {
	AccountReader
	CheckAccountsUnchanged(context.Context, []domain.Account) error
	RevokeAllSessions(context.Context, int64) error
	CreateAccount(context.Context, domain.Account, int64) error
	HasUsers(context.Context) (bool, error)
	ConsumeTemporaryPassword(context.Context, string) error
	UpdatePassword(context.Context, domain.Account) error
	UpdatePasswordCopy(context.Context, string, domain.Secret) error
	RevokeUserSessions(context.Context, string, int64) error
	RecordAuditEvent(context.Context, string, string, int64) error
}

// SecondFactor debe verificar y consumir un código TOTP no reutilizado.
// Sin este puerto, todas las acciones privilegiadas se deniegan.
type SecondFactor interface {
	ConsumeTOTP(context.Context, string, domain.Secret) error
}

type Passwords interface {
	GeneratePassword() domain.Secret
	HashPassword(context.Context, string) (domain.Secret, error)
	VerifyPassword(context.Context, domain.Secret, domain.Secret) error
	DummyVerification(context.Context) error
}

type Vault interface {
	SealPassword(string, domain.Secret) domain.Secret
	OpenPassword(string, domain.Secret) (domain.Secret, error)
}

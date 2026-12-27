// Package identity gestiona las credenciales. Verificar la contraseña no crea
// una sesión ni completa MFA.
package identity

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrConflict     = errors.New("cuenta existente o estado modificado")
	usernamePattern = regexp.MustCompile("^[a-z0-9][a-z0-9._-]{2,63}$")
)

// Account es un registro interno de persistencia. No se entrega al cliente.
type Account struct {
	ID, Username, Name, Role string
	Active                   bool
	Hash                     Secret `json:"-"`
	Copy                     Secret `json:"-"`
	// Cero para definitiva, -1 para temporal consumida y fecha de expiración en otro caso.
	SetupUntil int64
}

func (Account) String() string { return "[account]" }

func (Account) GoString() string { return "[account]" }

type Repository interface {
	Lookup(context.Context, string) (Account, error)
	Accounts(context.Context) ([]Account, error)
	Write(context.Context, func(Tx) error) error
}

type Tx interface {
	Accounts(context.Context) ([]Account, error)
	RevokeAll(context.Context, int64) error
	Lookup(context.Context, string) (Account, error)
	Insert(context.Context, Account, int64) error
	Replace(context.Context, Account) error
	Revoke(context.Context, string, int64) error
	Record(context.Context, string, string, int64) error
}

// SecondFactor debe verificar y consumir un código TOTP no reutilizado.
// Sin este puerto, todas las acciones privilegiadas se deniegan.
type SecondFactor interface {
	Consume(context.Context, string, Secret) error
}

type Service struct {
	repo      Repository
	vault     *Vault
	factor    SecondFactor
	now       func() time.Time
	passwords passwords
}

func New(repo Repository, vault *Vault, factor SecondFactor, now func() time.Time) *Service {
	return &Service{repo: repo, vault: vault, factor: factor, now: now, passwords: passwords{make(chan struct{}, 2)}}
}

type Proof struct {
	Username       string
	Password, Code Secret `json:"-"`
}

func (s *Service) authorize(ctx context.Context, p Proof) (Account, error) {
	if s.factor == nil {
		return Account{}, ErrDenied
	}
	a, err := s.repo.Lookup(ctx, p.Username)
	if err != nil {
		return Account{}, err
	}
	if !a.Active || a.Role != "admin" || a.SetupUntil != 0 {
		return Account{}, ErrDenied
	}
	if err = s.passwords.verify(ctx, p.Password, a.Hash); err != nil {
		return Account{}, err
	}
	if s.factor.Consume(ctx, a.ID, p.Code) != nil {
		return Account{}, ErrDenied
	}
	return a, nil
}

// La comparación se realiza de nuevo bajo la transacción, después de Argon2 y MFA.
func recheck(ctx context.Context, tx Tx, accounts ...Account) error {
	for _, old := range accounts {
		current, err := tx.Lookup(ctx, old.Username)
		if err != nil {
			return err
		}
		if current != old {
			return ErrConflict
		}
	}
	return nil
}

func validate(username string, input Secret) (string, error) {
	value, err := normalize(input)
	n := utf8.RuneCountInString(value)
	if err != nil || n < 15 || n > 128 {
		return "", ErrInvalid
	}
	switch strings.ToLower(value) {
	case username, "passwordpassword", "123456789012345", "contraseñacontraseña", "cockpitcockpitcockpit":
		return "", ErrInvalid
	}
	return value, nil
}

func (s *Service) prepare(ctx context.Context, a *Account, input Secret, generated bool) error {
	value, err := validate(a.Username, input)
	if err != nil {
		return err
	}
	hash, err := s.passwords.hash(ctx, value)
	if err != nil {
		return err
	}
	a.Hash = hash
	a.SetupUntil = 0
	if generated {
		a.SetupUntil = s.now().Add(24 * time.Hour).UnixMilli()
	}
	if a.Role == "monitor" {
		if s.vault == nil {
			return ErrVault
		}
		a.Copy = s.vault.seal(a.ID, NewSecret(value))
	}
	return nil
}

func profile(username, name, role string) (Account, error) {
	name = strings.TrimSpace(name)
	if !usernamePattern.MatchString(username) || name == "" || len(name) > 400 || !utf8.ValidString(name) || len(utf16.Encode([]rune(name))) > 100 {
		return Account{}, ErrInvalid
	}
	return Account{ID: uuid.NewString(), Username: username, Name: name, Role: role, Active: true}, nil
}

// Bootstrap reserva la entrega local antes de confirmar el primer administrador.
// El llamador debe descartar el archivo si la transacción no se confirma.
func (s *Service) Bootstrap(ctx context.Context, username, name string, deliver func(Secret) error) error {
	a, err := profile(username, name, "admin")
	if err != nil {
		return err
	}
	password := temporary()
	if err = s.prepare(ctx, &a, password, true); err != nil {
		return err
	}
	if err = deliver(password); err != nil {
		return err
	}
	return s.repo.Write(ctx, func(tx Tx) error {
		now := s.now().UnixMilli()
		if err := tx.Insert(ctx, a, now); err != nil {
			return err
		}
		return tx.Record(ctx, a.ID, "admin.bootstrap", now)
	})
}

// ProvisionMonitor conserva como definitiva una clave inicial explícita.
// Solo devuelve la clave cuando el servidor la generó.
func (s *Service) ProvisionMonitor(ctx context.Context, p Proof, username, name string, initial *Secret) (Secret, error) {
	actor, err := s.authorize(ctx, p)
	if err != nil {
		return Secret{}, err
	}
	a, err := profile(username, name, "monitor")
	if err != nil {
		return Secret{}, err
	}
	var input Secret
	if initial == nil {
		input = temporary()
	} else {
		input = *initial
	}
	if err := s.prepare(ctx, &a, input, initial == nil); err != nil {
		return Secret{}, err
	}
	err = s.repo.Write(ctx, func(tx Tx) error {
		if err := recheck(ctx, tx, actor); err != nil {
			return err
		}
		now := s.now().UnixMilli()
		if err := tx.Insert(ctx, a, now); err != nil {
			return err
		}
		return tx.Record(ctx, actor.ID, "monitor.create", now)
	})
	if err != nil || initial != nil {
		return Secret{}, err
	}
	return input, nil
}

// Verified solo acredita este paso de contraseña. El cambio inicial requiere
// el resultado opaco de una verificación correcta, nunca un ID del navegador.
type Verified struct{ account Account }

func (v Verified) UserID() string { return v.account.ID }

func (v Verified) MustChange() bool { return v.account.SetupUntil != 0 }

func (Verified) String() string { return "[verified]" }

func (Verified) GoString() string { return "[verified]" }

func (s *Service) Verify(ctx context.Context, username string, password Secret) (Verified, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if !usernamePattern.MatchString(username) {
		return Verified{}, ErrDenied
	}
	a, err := s.repo.Lookup(ctx, username)
	if err != nil {
		if errors.Is(err, ErrDenied) {
			// También derivar en ausencia de cuenta.
			if _, e := s.passwords.derive(ctx, "", make([]byte, 16)); e != nil {
				return Verified{}, e
			}
		}
		return Verified{}, err
	}
	if err = s.passwords.verify(ctx, password, a.Hash); err != nil {
		return Verified{}, err
	}
	err = s.repo.Write(ctx, func(tx Tx) error {
		if err := recheck(ctx, tx, a); err != nil {
			return err
		}
		if !a.Active {
			return ErrDenied
		}
		if a.SetupUntil == 0 {
			return nil
		}
		if a.SetupUntil <= s.now().UnixMilli() {
			return ErrDenied
		}
		a.SetupUntil = -1
		return tx.Replace(ctx, a)
	})
	if err != nil {
		return Verified{}, err
	}
	return Verified{a}, nil
}

func (s *Service) Change(ctx context.Context, v Verified, next, code Secret) error {
	a := v.account
	if !a.Active {
		return ErrDenied
	}
	if a.Role == "admin" && a.SetupUntil == 0 {
		if s.factor == nil || s.factor.Consume(ctx, a.ID, code) != nil {
			return ErrDenied
		}
	}
	if err := s.passwords.verify(ctx, next, a.Hash); err == nil {
		return ErrInvalid
	} else if !errors.Is(err, ErrDenied) {
		return err
	}
	return s.replace(ctx, a, a, next, false)
}

func (s *Service) replace(ctx context.Context, actor, old Account, input Secret, reset bool) error {
	a := old
	if err := s.prepare(ctx, &a, input, reset); err != nil {
		return err
	}
	return s.repo.Write(ctx, func(tx Tx) error {
		if err := recheck(ctx, tx, actor, old); err != nil {
			return err
		}
		if err := tx.Replace(ctx, a); err != nil {
			return err
		}
		at := s.now().UnixMilli()
		if err := tx.Revoke(ctx, a.ID, at); err != nil {
			return err
		}
		event := "password.change"
		if reset {
			event = "password.reset"
		}
		return tx.Record(ctx, actor.ID, event, at)
	})
}

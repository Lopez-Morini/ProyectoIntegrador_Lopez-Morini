package domain

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrConflict     = errors.New("cuenta existente o estado modificado")
	usernamePattern = regexp.MustCompile("^[a-z0-9][a-z0-9._-]{2,63}$")
)

var (
	ErrDenied  = errors.New("credenciales o autorización inválidas")
	ErrInvalid = errors.New("datos de identidad inválidos")
)

var ErrVault = errors.New("no se pudo procesar la credencial cifrada")

// Account reúne los datos privados de una cuenta.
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

func NewAccount(username, name, role string) (Account, error) {
	name = strings.TrimSpace(name)
	if !ValidUsername(username) || name == "" || len(name) > 400 || !utf8.ValidString(name) || len(utf16.Encode([]rune(name))) > 100 {
		return Account{}, ErrInvalid
	}
	return Account{ID: uuid.NewString(), Username: username, Name: name, Role: role, Active: true}, nil
}

func ValidUsername(username string) bool { return usernamePattern.MatchString(username) }

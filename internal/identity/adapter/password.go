package adapter

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"strings"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
	"golang.org/x/crypto/argon2"
)

var encoding = base64.RawURLEncoding.Strict()

// El límite local acota el trabajo simultáneo de Argon2id fuera de SQLite.
type Passwords struct{ slots chan struct{} }

func (p Passwords) derive(ctx context.Context, value string, salt []byte) ([]byte, error) {
	select {
	case p.slots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-p.slots }()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	key := argon2.IDKey([]byte(value), salt, 2, 19*1024, 1, 32)
	return key, ctx.Err()
}

func (p Passwords) HashPassword(ctx context.Context, value string) (domain.Secret, error) {
	salt := make([]byte, 16)
	rand.Read(salt)
	key, err := p.derive(ctx, value, salt)
	if err != nil {
		return domain.Secret{}, err
	}
	return domain.NewSecret("1." + encoding.EncodeToString(salt) + "." + encoding.EncodeToString(key)), nil
}

func (p Passwords) VerifyPassword(ctx context.Context, input, encoded domain.Secret) error {
	value, err := domain.NormalizePassword(input)
	if err != nil || len(encoded.Reveal()) != 68 {
		return domain.ErrDenied
	}
	parts := strings.Split(encoded.Reveal(), ".")
	if len(parts) != 3 || parts[0] != "1" || len(parts[1]) != 22 || len(parts[2]) != 43 {
		return domain.ErrDenied
	}
	salt, err := encoding.DecodeString(parts[1])
	if err != nil || len(salt) != 16 {
		return domain.ErrDenied
	}
	want, err := encoding.DecodeString(parts[2])
	if err != nil || len(want) != 32 {
		return domain.ErrDenied
	}
	got, err := p.derive(ctx, value, salt)
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return domain.ErrDenied
	}
	return nil
}

func (Passwords) GeneratePassword() domain.Secret {
	b := make([]byte, 32)
	rand.Read(b)
	return domain.NewSecret(encoding.EncodeToString(b))
}

func NewPasswords() *Passwords { return &Passwords{slots: make(chan struct{}, 2)} }
func (p Passwords) DummyVerification(ctx context.Context) error {
	_, err := p.derive(ctx, "", make([]byte, 16))
	return err
}

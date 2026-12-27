package identity

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
	"golang.org/x/text/unicode/norm"
)

var (
	ErrDenied  = errors.New("credenciales o autorización inválidas")
	ErrInvalid = errors.New("datos de identidad inválidos")
)

var encoding = base64.RawURLEncoding.Strict()

func normalize(p Secret) (string, error) {
	// Acotar antes de normalizar y reservar memoria, como en la entrada del legado.
	if len(p.value) > 1024 || !utf8.ValidString(p.value) || len(utf16.Encode([]rune(p.value))) > 256 {
		return "", ErrInvalid
	}
	return norm.NFC.String(p.value), nil
}

// El límite local acota el trabajo simultáneo de Argon2id fuera de SQLite.
type passwords struct{ slots chan struct{} }

func (p passwords) derive(ctx context.Context, value string, salt []byte) ([]byte, error) {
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

func (p passwords) hash(ctx context.Context, value string) (Secret, error) {
	salt := make([]byte, 16)
	rand.Read(salt)
	key, err := p.derive(ctx, value, salt)
	if err != nil {
		return Secret{}, err
	}
	return NewSecret("1." + encoding.EncodeToString(salt) + "." + encoding.EncodeToString(key)), nil
}

func (p passwords) verify(ctx context.Context, input, encoded Secret) error {
	value, err := normalize(input)
	if err != nil || len(encoded.value) != 68 {
		return ErrDenied
	}
	parts := strings.Split(encoded.value, ".")
	if len(parts) != 3 || parts[0] != "1" || len(parts[1]) != 22 || len(parts[2]) != 43 {
		return ErrDenied
	}
	salt, err := encoding.DecodeString(parts[1])
	if err != nil || len(salt) != 16 {
		return ErrDenied
	}
	want, err := encoding.DecodeString(parts[2])
	if err != nil || len(want) != 32 {
		return ErrDenied
	}
	got, err := p.derive(ctx, value, salt)
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return ErrDenied
	}
	return nil
}

func temporary() Secret {
	b := make([]byte, 32)
	rand.Read(b)
	return NewSecret(encoding.EncodeToString(b))
}

package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
)

func TestPassword(t *testing.T) {
	ctx := t.Context()
	p := Passwords{make(chan struct{}, 1)}
	input := p.GeneratePassword()
	hash, err := p.HashPassword(ctx, input.Reveal())
	if err != nil {
		t.Fatal(err)
	}
	next, err := p.HashPassword(ctx, input.Reveal())
	if err != nil || next == hash {
		t.Fatal("salt reuse")
	}
	if err = p.VerifyPassword(ctx, input, hash); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(p.VerifyPassword(ctx, p.GeneratePassword(), hash), domain.ErrDenied) {
		t.Fatal("incorrect password accepted")
	}
	for _, malformed := range []string{"", hash.Reveal()[1:], "2" + hash.Reveal()[1:], strings.Repeat(".", 68), hash.Reveal()[:67] + "#"} {
		if !errors.Is(p.VerifyPassword(ctx, input, domain.NewSecret(malformed)), domain.ErrDenied) {
			t.Fatal("invalid hash accepted")
		}
	}
	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("check", "password", input, "hash", hash)
	fmt.Fprintf(&buf, "%v %#v", input, hash)
	if err = json.NewEncoder(&buf).Encode([]domain.Secret{hash, input}); err != nil {
		t.Fatal(err)
	}
	for _, s := range []domain.Secret{input, hash} {
		if strings.Contains(buf.String(), s.Reveal()) {
			t.Fatal("disclosed secret")
		}
	}
}

func BenchmarkPassword(b *testing.B) {
	p := Passwords{make(chan struct{}, 1)}
	input := p.GeneratePassword()
	for b.Loop() {
		if _, err := p.HashPassword(b.Context(), input.Reveal()); err != nil {
			b.Fatal(err)
		}
	}
}

func TestSecretFormatting(t *testing.T) {
	input := NewPasswords().GeneratePassword()
	for _, verb := range []string{"%s", "%v", "%#v", "%d", "%+v"} {
		if strings.Contains(fmt.Sprintf(verb, input), input.Reveal()) || strings.Contains(fmt.Sprintf(verb, domain.Account{Hash: input, Copy: input}), input.Reveal()) {
			t.Errorf("secret leaked via %s", verb)
		}
	}
}

func TestCanceledDerivation(t *testing.T) {
	p := NewPasswords()
	for i := 0; i < cap(p.slots); i++ {
		p.slots <- struct{}{}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := p.DummyVerification(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal("did not cancel queued derivation")
	}
	if len(p.slots) != cap(p.slots) {
		t.Fatal("changed another derivation's reservation")
	}
}

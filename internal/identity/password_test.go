package identity

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestPassword(t *testing.T) {
	ctx := t.Context()
	p := passwords{make(chan struct{}, 1)}
	input := temporary()
	hash, err := p.hash(ctx, input.value)
	if err != nil {
		t.Fatal(err)
	}
	next, err := p.hash(ctx, input.value)
	if err != nil || next == hash {
		t.Fatal("salt reuse")
	}
	if err = p.verify(ctx, input, hash); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(p.verify(ctx, temporary(), hash), ErrDenied) {
		t.Fatal("incorrect password accepted")
	}
	for _, malformed := range []string{"", hash.value[1:], "2" + hash.value[1:], strings.Repeat(".", 68), hash.value[:67] + "#"} {
		if !errors.Is(p.verify(ctx, input, NewSecret(malformed)), ErrDenied) {
			t.Fatal("invalid hash accepted")
		}
	}
	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("check", "password", input, "hash", hash)
	fmt.Fprintf(&buf, "%v %#v", input, hash)
	if err = json.NewEncoder(&buf).Encode([]Secret{hash, input}); err != nil {
		t.Fatal(err)
	}
	for _, s := range []Secret{input, hash} {
		if strings.Contains(buf.String(), s.value) {
			t.Fatal("disclosed secret")
		}
	}
}

func BenchmarkPassword(b *testing.B) {
	p := passwords{make(chan struct{}, 1)}
	input := temporary()
	for b.Loop() {
		if _, err := p.hash(b.Context(), input.value); err != nil {
			b.Fatal(err)
		}
	}
}

func TestPolicy(t *testing.T) {
	for _, p := range []string{strings.Repeat("a", 14), strings.Repeat("a", 129), strings.Repeat("a", 257), "passwordpassword", "test_account_name", string([]byte{0xff})} {
		if _, err := validate("test_account_name", NewSecret(p)); !errors.Is(err, ErrInvalid) {
			t.Fatal("accepted invalid input")
		}
	}
	for _, n := range []int{15, 128} {
		got, err := validate("test", NewSecret(strings.Repeat("e\u0301", n)))
		if err != nil || got != strings.Repeat("é", n) {
			t.Fatal("NFC or bounds")
		}
	}
}

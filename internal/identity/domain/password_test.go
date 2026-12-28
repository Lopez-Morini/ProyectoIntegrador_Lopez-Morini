package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestPolicy(t *testing.T) {
	for _, p := range []string{strings.Repeat("a", 14), strings.Repeat("a", 129), strings.Repeat("a", 257), "passwordpassword", "test_account_name", string([]byte{0xff})} {
		if _, err := ValidatePassword("test_account_name", NewSecret(p)); !errors.Is(err, ErrInvalid) {
			t.Fatal("accepted invalid input")
		}
	}
	for _, n := range []int{15, 128} {
		got, err := ValidatePassword("test", NewSecret(strings.Repeat("e\u0301", n)))
		if err != nil || got != strings.Repeat("é", n) {
			t.Fatal("NFC or bounds")
		}
	}
}

func TestUTF16Limits(t *testing.T) {
	p := strings.Repeat("🐱", 128)
	if got, err := ValidatePassword("test", NewSecret(p)); err != nil || got != p {
		t.Fatal("rejected 256 UTF-16 units")
	}
	if _, err := NormalizePassword(NewSecret(p + "a")); !errors.Is(err, ErrInvalid) {
		t.Fatal("accepted more than 256 UTF-16 units")
	}
	name := strings.Repeat("𐀀", 50)
	a, err := NewAccount("john", " "+name+" ", "monitor")
	if err != nil || a.Name != name {
		t.Fatal("expected trimmed name of 100 UTF-16 units")
	}
	for _, invalid := range []string{name + "a", "\xff", "  "} {
		if _, err := NewAccount("john", invalid, "monitor"); !errors.Is(err, ErrInvalid) {
			t.Fatal("invalid name accepted")
		}
	}
}

func BenchmarkNormalizePassword(b *testing.B) {
	for name, value := range map[string]string{"ascii": strings.Repeat("a", 43), "unicode": strings.Repeat("🐱", 128)} {
		b.Run(name, func(b *testing.B) {
			input := NewSecret(value)
			for b.Loop() {
				if _, err := NormalizePassword(input); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

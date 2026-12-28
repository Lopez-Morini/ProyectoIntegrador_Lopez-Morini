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

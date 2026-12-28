package domain

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

func NormalizePassword(p Secret) (string, error) {
	// Acotar antes de normalizar y reservar memoria, como en la entrada del legado.
	if len(p.value) > 1024 || !utf8.ValidString(p.value) || len(utf16.Encode([]rune(p.value))) > 256 {
		return "", ErrInvalid
	}
	return norm.NFC.String(p.value), nil
}

func ValidatePassword(username string, input Secret) (string, error) {
	value, err := NormalizePassword(input)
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

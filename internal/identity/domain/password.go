package domain

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

func NormalizePassword(p Secret) (string, error) {
	// Acotar antes de normalizar y reservar memoria, como en la entrada del legado.
	if !fitsUTF16(p.value, 256) {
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

// fitsUTF16 conserva los límites de entrada sin materializar dos copias del texto.
func fitsUTF16(s string, limit int) bool {
	if len(s) > limit*4 || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		limit -= utf16.RuneLen(r)
		if limit < 0 {
			return false
		}
	}
	return true
}

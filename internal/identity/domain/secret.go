package domain

import (
	"fmt"
	"io"
)

// Secret obliga a solicitar explícitamente el valor al entregarlo al destinatario.
// Su representación normal y la serialización JSON omiten el contenido.
type Secret struct{ value string }

func NewSecret(value string) Secret { return Secret{value} }

func (s Secret) Reveal() string { return s.value }

func (Secret) String() string { return "[REDACTED]" }

// Format impide que un verbo incompatible de fmt exponga campos internos.
func (s Secret) Format(state fmt.State, _ rune) {
	_, _ = io.WriteString(state, s.String())
}

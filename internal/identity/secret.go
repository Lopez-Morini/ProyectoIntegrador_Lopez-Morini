package identity

// Secret obliga a solicitar explícitamente el valor al entregarlo al destinatario.
// Su representación normal y la serialización JSON omiten el contenido.
type Secret struct{ value string }

func NewSecret(value string) Secret { return Secret{value} }

func (s Secret) Reveal() string { return s.value }

func (Secret) String() string { return "[REDACTED]" }

func (Secret) GoString() string { return "[REDACTED]" }

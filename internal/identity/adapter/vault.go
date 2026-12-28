package adapter

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
)

var (
	keyID = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")
)

type Vault struct {
	active string
	keys   map[string]cipher.AEAD
}

// LoadVault solo acepta un archivo externo privado. Nunca genera una clave de
// reemplazo si falta la clave necesaria para descifrar registros existentes.
func LoadVault(path string) (*Vault, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 65536 {
		return nil, domain.ErrVault
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, domain.ErrVault
	}
	defer f.Close()
	var config struct {
		Active string            `json:"active"`
		Keys   map[string]string `json:"keys"`
	}
	dec := json.NewDecoder(io.LimitReader(f, 65537))
	dec.DisallowUnknownFields()
	if dec.Decode(&config) != nil || dec.Decode(new(any)) != io.EOF {
		return nil, domain.ErrVault
	}
	v := &Vault{active: config.Active, keys: make(map[string]cipher.AEAD)}
	for id, text := range config.Keys {
		raw, err := base64.StdEncoding.Strict().DecodeString(text)
		if !keyID.MatchString(id) || err != nil || len(raw) != 32 {
			return nil, domain.ErrVault
		}
		block, err := aes.NewCipher(raw)
		clear(raw)
		if err != nil {
			return nil, domain.ErrVault
		}
		v.keys[id], err = cipher.NewGCMWithRandomNonce(block)
		if err != nil {
			return nil, domain.ErrVault
		}
	}
	if v.keys[v.active] == nil {
		return nil, domain.ErrVault
	}
	return v, nil
}

func aad(userID, key string) []byte {
	return []byte("password:v1:" + key + ":" + userID)
}

func (v *Vault) SealPassword(userID string, password domain.Secret) domain.Secret {
	// NewGCMWithRandomNonce antepone el nonce y agrega el tag.
	ciphertext := v.keys[v.active].Seal(nil, nil, []byte(password.Reveal()), aad(userID, v.active))
	return domain.NewSecret("1." + v.active + "." + encoding.EncodeToString(ciphertext))
}

func (v *Vault) OpenPassword(userID string, copy domain.Secret) (domain.Secret, error) {
	if len(copy.Reveal()) > 2048 {
		return domain.Secret{}, domain.ErrVault
	}
	parts := strings.Split(copy.Reveal(), ".")
	if len(parts) != 3 || parts[0] != "1" {
		return domain.Secret{}, domain.ErrVault
	}
	key := v.keys[parts[1]]
	raw, err := encoding.DecodeString(parts[2])
	if key == nil || err != nil || len(raw) <= key.Overhead() || encoding.EncodeToString(raw) != parts[2] {
		return domain.Secret{}, domain.ErrVault
	}
	plain, err := key.Open(nil, nil, raw, aad(userID, parts[1]))
	if err != nil {
		return domain.Secret{}, domain.ErrVault
	}
	defer clear(plain)
	return domain.NewSecret(string(plain)), nil
}

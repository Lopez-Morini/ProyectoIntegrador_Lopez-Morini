package identity

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"os"
	"regexp"
	"strings"
)

var (
	ErrVault = errors.New("no se pudo procesar la credencial cifrada")
	keyID    = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")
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
		return nil, ErrVault
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, ErrVault
	}
	defer f.Close()
	var config struct {
		Active string            `json:"active"`
		Keys   map[string]string `json:"keys"`
	}
	dec := json.NewDecoder(io.LimitReader(f, 65537))
	dec.DisallowUnknownFields()
	if dec.Decode(&config) != nil || dec.Decode(new(any)) != io.EOF {
		return nil, ErrVault
	}
	v := &Vault{active: config.Active, keys: make(map[string]cipher.AEAD)}
	for id, text := range config.Keys {
		raw, err := base64.StdEncoding.Strict().DecodeString(text)
		if !keyID.MatchString(id) || err != nil || len(raw) != 32 {
			return nil, ErrVault
		}
		block, err := aes.NewCipher(raw)
		clear(raw)
		if err != nil {
			return nil, ErrVault
		}
		v.keys[id], err = cipher.NewGCMWithRandomNonce(block)
		if err != nil {
			return nil, ErrVault
		}
	}
	if v.keys[v.active] == nil {
		return nil, ErrVault
	}
	return v, nil
}

func aad(userID, key string) []byte {
	return []byte("password:v1:" + key + ":" + userID)
}

func (v *Vault) seal(userID string, password Secret) Secret {
	// NewGCMWithRandomNonce antepone el nonce y agrega el tag.
	ciphertext := v.keys[v.active].Seal(nil, nil, []byte(password.value), aad(userID, v.active))
	return NewSecret("1." + v.active + "." + encoding.EncodeToString(ciphertext))
}

func (v *Vault) open(userID string, copy Secret) (Secret, error) {
	if len(copy.value) > 2048 {
		return Secret{}, ErrVault
	}
	parts := strings.Split(copy.value, ".")
	if len(parts) != 3 || parts[0] != "1" {
		return Secret{}, ErrVault
	}
	key := v.keys[parts[1]]
	raw, err := encoding.DecodeString(parts[2])
	if key == nil || err != nil || len(raw) <= key.Overhead() || encoding.EncodeToString(raw) != parts[2] {
		return Secret{}, ErrVault
	}
	plain, err := key.Open(nil, nil, raw, aad(userID, parts[1]))
	if err != nil {
		return Secret{}, ErrVault
	}
	defer clear(plain)
	return NewSecret(string(plain)), nil
}

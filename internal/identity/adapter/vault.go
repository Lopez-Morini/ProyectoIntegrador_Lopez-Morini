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

const maxKeyFileSize = 65536

var keyID = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")

type Vault struct {
	active string
	keys   map[string]cipher.AEAD
}

// LoadVault solo acepta un archivo externo privado. Nunca genera una clave de
// reemplazo si falta la clave necesaria para descifrar registros existentes.
func LoadVault(path string) (*Vault, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > maxKeyFileSize {
		return nil, domain.ErrVault
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, domain.ErrVault
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) || opened.Mode().Perm()&0077 != 0 {
		return nil, domain.ErrVault
	}
	limited := &io.LimitedReader{R: f, N: maxKeyFileSize + 1}
	dec := json.NewDecoder(limited)
	v := new(Vault)
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, domain.ErrVault
	}
	// No delegar en Unmarshal: reemplaza valores repetidos y combina mapas.
	for dec.More() {
		tok, err := dec.Token()
		field, ok := tok.(string)
		if err != nil || !ok {
			return nil, domain.ErrVault
		}
		switch {
		case strings.EqualFold(field, "active") && v.active == "":
			if dec.Decode(&v.active) != nil || !keyID.MatchString(v.active) {
				return nil, domain.ErrVault
			}
		case strings.EqualFold(field, "keys") && v.keys == nil:
			if err := v.readKeys(dec); err != nil {
				return nil, err
			}
		default:
			return nil, domain.ErrVault
		}
	}
	if tok, err := dec.Token(); err != nil || tok != json.Delim('}') || v.keys[v.active] == nil {
		return nil, domain.ErrVault
	}
	if _, err := dec.Token(); err != io.EOF || limited.N == 0 {
		return nil, domain.ErrVault
	}
	return v, nil
}

func (v *Vault) readKeys(dec *json.Decoder) error {
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return domain.ErrVault
	}
	v.keys = make(map[string]cipher.AEAD)
	for dec.More() {
		tok, err := dec.Token()
		id, ok := tok.(string)
		var text string
		if err != nil || !ok || !keyID.MatchString(id) || v.keys[id] != nil || dec.Decode(&text) != nil {
			return domain.ErrVault
		}
		raw, err := base64.StdEncoding.Strict().DecodeString(text)
		if err != nil || len(raw) != 32 {
			return domain.ErrVault
		}
		block, err := aes.NewCipher(raw)
		clear(raw)
		if err != nil {
			return domain.ErrVault
		}
		v.keys[id], err = cipher.NewGCMWithRandomNonce(block)
		if err != nil {
			return domain.ErrVault
		}
	}
	if tok, err := dec.Token(); err != nil || tok != json.Delim('}') {
		return domain.ErrVault
	}
	return nil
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

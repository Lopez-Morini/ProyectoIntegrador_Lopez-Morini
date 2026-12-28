package adapter

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
)

func key() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}

func vaultFile(t *testing.T, active string, keys map[string]string) string {
	t.Helper()
	data, err := json.Marshal(map[string]any{"active": active, "keys": keys})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "keys")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func testVault(t *testing.T, active string, keys map[string]string) *Vault {
	t.Helper()
	v, err := LoadVault(vaultFile(t, active, keys))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestVault(t *testing.T) {
	first := key()
	v := testVault(t, "k1", map[string]string{"k1": first})
	password := NewPasswords().GeneratePassword()
	copy := v.SealPassword("alice", password)
	if v.SealPassword("alice", password) == copy {
		t.Fatal("nonce reuse")
	}
	next := testVault(t, "k2", map[string]string{"k1": first, "k2": key()})
	got, err := next.OpenPassword("alice", copy)
	if err != nil || got != password {
		t.Fatal("read old key")
	}
	wrong := testVault(t, "k1", map[string]string{"k1": key()})
	if _, err = wrong.OpenPassword("alice", copy); !errors.Is(err, domain.ErrVault) {
		t.Fatal("accepted wrong key")
	}
	if _, err = v.OpenPassword("bob", copy); !errors.Is(err, domain.ErrVault) {
		t.Fatal("accepted wrong AAD")
	}
	mutated := []byte(copy.Reveal())
	mutated[12] ^= 1
	for _, value := range []string{string(mutated), "", "1.k1.AA", "2" + copy.Reveal()[1:], strings.Replace(copy.Reveal(), "k1", "unknown", 1), copy.Reveal() + ".extra"} {
		if _, err = v.OpenPassword("alice", domain.NewSecret(value)); !errors.Is(err, domain.ErrVault) {
			t.Fatal("accepted invalid envelope")
		}
	}
}

func TestKeyFile(t *testing.T) {
	for _, keys := range []map[string]string{{"other": key()}, {"k": "!"}, {"k": key(), "bad.id": key()}} {
		if _, err := LoadVault(vaultFile(t, "k", keys)); !errors.Is(err, domain.ErrVault) {
			t.Fatal("invalid key file")
		}
	}
	path := vaultFile(t, "k", map[string]string{"k": key()})
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadVault(path); !errors.Is(err, domain.ErrVault) {
		t.Fatal("insecure key file")
	}
}

func TestAmbiguousKeyFile(t *testing.T) {
	path := vaultFile(t, "k", map[string]string{"k": key()})
	for _, data := range []string{
		`{"active":"old","active":"k","keys":{"k":"` + key() + `"}}`,
		`{"active":"k","keys":{"k":"` + key() + `","\u006b":"` + key() + `"}}`,
		`{"active":"k","keys":{"k":"` + key() + `"},"keys":{}}`,
		`{"active":"k","keys":{"k":"` + key() + `"},"extra":0}`,
		`{"active":"k","keys":{"k":"` + key() + `"}} {}`,
		`{"active":"k","keys":{"k":"` + key() + `"}}` + strings.Repeat(" ", 65536),
	} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadVault(path); !errors.Is(err, domain.ErrVault) {
			t.Error("accepted ambiguous or invalid key file")
		}
	}
}

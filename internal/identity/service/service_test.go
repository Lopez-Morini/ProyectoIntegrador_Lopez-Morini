package service_test

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/adapter"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/service"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/sqlite"
)

// Doble del puerto pendiente de T08. No forma parte de la composición.
type factor struct{ code domain.Secret }

func (f factor) ConsumeTOTP(_ context.Context, id string, code domain.Secret) error {
	if id == "" || code != f.code {
		return domain.ErrDenied
	}
	return nil
}

func random() domain.Secret { return domain.NewSecret(rand.Text()) }

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func vault(t testing.TB, active string, keys map[string]string) *adapter.Vault {
	t.Helper()
	path := filepath.Join(t.TempDir(), "keys")
	data, err := json.Marshal(map[string]any{"active": active, "keys": keys})
	must(t, err)
	must(t, os.WriteFile(path, data, 0600))
	v, err := adapter.LoadVault(path)
	must(t, err)
	return v
}

func key() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}

type fixture struct {
	service *service.Service
	repo    service.Repository
	admin   service.Proof
	key     string
	now     time.Time
}

func setup(t testing.TB) *fixture {
	t.Helper()
	ctx := t.Context()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "private", "credentials.db"))
	must(t, err)
	t.Cleanup(func() { must(t, store.Close()) })
	f := &fixture{repo: store.Credentials(), key: key(), now: time.Now(), admin: service.Proof{Username: "root", Password: random(), Code: random()}}
	f.service = service.New(f.repo, adapter.NewPasswords(), vault(t, "v1", map[string]string{"v1": f.key}), factor{f.admin.Code}, func() time.Time { return f.now })
	var first domain.Secret
	must(t, f.service.CreateFirstAdmin(ctx, "root", "Admin", func(p domain.Secret) error { first = p; return nil }))
	account, err := f.repo.FindAccountByUsername(ctx, "root")
	must(t, err)
	if account.Copy.Reveal() != "" || account.SetupUntil != f.now.Add(24*time.Hour).UnixMilli() {
		t.Fatal("invalid bootstrap")
	}
	v, err := f.service.VerifyPassword(ctx, " ROOT ", first)
	must(t, err)
	if !v.MustChange() {
		t.Fatal("missing initial change")
	}
	must(t, f.service.ChangePassword(ctx, v, f.admin.Password, domain.Secret{}))
	return f
}

func TestIdentityLifecycle(t *testing.T) {
	ctx := t.Context()
	f := setup(t)
	s := f.service
	if err := s.CreateFirstAdmin(ctx, "other", "Other", func(domain.Secret) error { return nil }); !errors.Is(err, domain.ErrConflict) {
		t.Fatal(err)
	}
	chosen := random()
	returned, err := s.CreateMonitor(ctx, f.admin, "alice", "Alice", &chosen)
	must(t, err)
	if returned.Reveal() != "" {
		t.Fatal("returned explicit password")
	}
	if _, err = s.CreateMonitor(ctx, f.admin, "alice", "Duplicate", nil); !errors.Is(err, domain.ErrConflict) {
		t.Fatal(err)
	}
	all, err := f.repo.ListAccounts(ctx)
	must(t, err)
	if len(all) != 2 {
		t.Fatal("partial user")
	}
	for _, name := range []string{"alice", "unknown", "!"} {
		if _, err = s.VerifyPassword(ctx, name, random()); !errors.Is(err, domain.ErrDenied) {
			t.Fatal(err)
		}
	}
	v, err := s.VerifyPassword(ctx, "alice", chosen)
	must(t, err)
	for _, format := range []string{"%#v", "%+v", "%d", "%x"} {
		if fmt.Sprintf(format, v) != "[verified]" {
			t.Fatal("verified credential leaked", format)
		}
	}
	if v.MustChange() {
		t.Fatal("explicit password should be permanent")
	}
	plain, err := s.RevealPassword(ctx, f.admin, "alice")
	must(t, err)
	if plain != chosen {
		t.Fatal("wrong recovered value")
	}
	if err = s.ChangePassword(ctx, v, chosen, domain.Secret{}); !errors.Is(err, domain.ErrInvalid) {
		t.Fatal(err)
	}
	next := random()
	must(t, s.ChangePassword(ctx, v, next, domain.Secret{}))
	if err = s.ChangePassword(ctx, v, random(), domain.Secret{}); !errors.Is(err, domain.ErrConflict) {
		t.Fatal("stale proof")
	}
	plain, err = s.RevealPassword(ctx, f.admin, "alice")
	must(t, err)
	if plain != next {
		t.Fatal("stale copy")
	}
	tmp, err := s.ResetPassword(ctx, f.admin, "alice")
	must(t, err)
	if _, err = s.VerifyPassword(ctx, "alice", next); !errors.Is(err, domain.ErrDenied) {
		t.Fatal("reset ignored")
	}
	v, err = s.VerifyPassword(ctx, "alice", tmp)
	must(t, err)
	if !v.MustChange() {
		t.Fatal("missing reset change")
	}
	if _, err = s.VerifyPassword(ctx, "alice", tmp); !errors.Is(err, domain.ErrDenied) {
		t.Fatal("reused temporary")
	}
}

func TestAdminProofAndRotation(t *testing.T) {
	ctx := t.Context()
	f := setup(t)
	s := f.service
	temp, err := s.CreateMonitor(ctx, f.admin, "alice", "Alice", nil)
	must(t, err)
	for _, bad := range []service.Proof{
		{Username: "alice", Password: temp, Code: f.admin.Code},
		{Username: "root", Password: random(), Code: f.admin.Code},
		{Username: "root", Password: f.admin.Password, Code: random()},
	} {
		if v, err := s.RevealPassword(ctx, bad, "alice"); !errors.Is(err, domain.ErrDenied) || v.Reveal() != "" {
			t.Fatal("unauthorized reveal")
		}
		if _, err = s.ResetPassword(ctx, bad, "alice"); !errors.Is(err, domain.ErrDenied) {
			t.Fatal("unauthorized reset")
		}
	}
	if _, err = s.RevealPassword(ctx, f.admin, "root"); !errors.Is(err, domain.ErrDenied) {
		t.Fatal("self reveal")
	}
	if _, err = s.ResetPassword(ctx, f.admin, "root"); !errors.Is(err, domain.ErrDenied) {
		t.Fatal("self reset")
	}
	disabled := service.New(f.repo, adapter.NewPasswords(), nil, nil, time.Now)
	if _, err = disabled.RevealPassword(ctx, f.admin, "alice"); !errors.Is(err, domain.ErrDenied) {
		t.Fatal("no MFA")
	}
	newKey := key()
	newOnly := service.New(f.repo, adapter.NewPasswords(), vault(t, "v2", map[string]string{"v2": newKey}), factor{f.admin.Code}, time.Now)
	if err = newOnly.RotatePasswordKeys(ctx, f.admin); !errors.Is(err, domain.ErrVault) {
		t.Fatal("missing old key")
	}
	rotating := service.New(f.repo, adapter.NewPasswords(), vault(t, "v2", map[string]string{"v1": f.key, "v2": newKey}), factor{f.admin.Code}, time.Now)
	must(t, rotating.RotatePasswordKeys(ctx, f.admin))
	value, err := newOnly.RevealPassword(ctx, f.admin, "alice")
	must(t, err)
	if value != temp {
		t.Fatal("rotation changed password")
	}
	if _, err = s.RevealPassword(ctx, f.admin, "alice"); !errors.Is(err, domain.ErrVault) {
		t.Fatal("obsolete key worked")
	}
	a, err := f.repo.FindAccountByUsername(ctx, "alice")
	must(t, err)
	data, err := json.Marshal([]any{a, f.admin, temp})
	must(t, err)
	output := string(data) + fmt.Sprintf("%+v %#v", a, f.admin)
	for _, secret := range []domain.Secret{a.Copy, a.Hash, f.admin.Password, f.admin.Code, temp} {
		if strings.Contains(output, secret.Reveal()) {
			t.Fatal("secret in output")
		}
	}
	f.now = f.now.Add(24 * time.Hour)
	if _, err = s.VerifyPassword(ctx, "alice", temp); !errors.Is(err, domain.ErrDenied) {
		t.Fatal("expired password accepted")
	}
}

func TestConcurrentTemporary(t *testing.T) {
	f := setup(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	temp, err := f.service.CreateMonitor(ctx, f.admin, "alice", "Alice", nil)
	must(t, err)
	start := make(chan struct{})
	result := make(chan error, 2)
	for range 2 {
		go func() { <-start; _, err := f.service.VerifyPassword(ctx, "alice", temp); result <- err }()
	}
	close(start)
	a, b := <-result, <-result
	if (a == nil) == (b == nil) || ctx.Err() != nil {
		t.Fatalf("double consumption: %v %v", a, b)
	}
}

type duringMFA func(context.Context, string, domain.Secret) error

func (fn duringMFA) ConsumeTOTP(ctx context.Context, id string, code domain.Secret) error {
	return fn(ctx, id, code)
}

func TestAdminChangedDuringMFA(t *testing.T) {
	f := setup(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	// Simular que otra operación actualiza la credencial antes del commit.
	factor := duringMFA(func(ctx context.Context, _ string, _ domain.Secret) error {
		verified, err := f.service.VerifyPassword(ctx, f.admin.Username, f.admin.Password)
		if err != nil {
			return err
		}
		return f.service.ChangePassword(ctx, verified, random(), f.admin.Code)
	})
	s := service.New(f.repo, adapter.NewPasswords(), vault(t, "v1", map[string]string{"v1": f.key}), factor, time.Now)
	value, err := s.CreateMonitor(ctx, f.admin, "alice", "Alice", nil)
	if !errors.Is(err, domain.ErrConflict) || value.Reveal() != "" {
		t.Fatal("stale admin authorization")
	}
	if _, err = f.repo.FindAccountByUsername(ctx, "alice"); !errors.Is(err, domain.ErrDenied) {
		t.Fatal("unexpected insert")
	}
}

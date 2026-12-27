package identity_test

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

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/sqlite"
)

// Doble del puerto pendiente de T08. No forma parte de la composición.
type factor struct{ code identity.Secret }

func (f factor) Consume(_ context.Context, id string, code identity.Secret) error {
	if id == "" || code != f.code {
		return identity.ErrDenied
	}
	return nil
}

func random() identity.Secret { return identity.NewSecret(rand.Text()) }

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func vault(t *testing.T, active string, keys map[string]string) *identity.Vault {
	t.Helper()
	path := filepath.Join(t.TempDir(), "keys")
	data, err := json.Marshal(map[string]any{"active": active, "keys": keys})
	must(t, err)
	must(t, os.WriteFile(path, data, 0600))
	v, err := identity.LoadVault(path)
	must(t, err)
	return v
}

func key() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}

type fixture struct {
	service *identity.Service
	repo    identity.Repository
	admin   identity.Proof
	key     string
	now     time.Time
}

func setup(t *testing.T) *fixture {
	t.Helper()
	ctx := t.Context()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "private", "credentials.db"))
	must(t, err)
	t.Cleanup(func() { must(t, store.Close()) })
	f := &fixture{repo: store.Credentials(), key: key(), now: time.Now(), admin: identity.Proof{Username: "root", Password: random(), Code: random()}}
	f.service = identity.New(f.repo, vault(t, "v1", map[string]string{"v1": f.key}), factor{f.admin.Code}, func() time.Time { return f.now })
	var first identity.Secret
	must(t, f.service.Bootstrap(ctx, "root", "Admin", func(p identity.Secret) error { first = p; return nil }))
	account, err := f.repo.Lookup(ctx, "root")
	must(t, err)
	if account.Copy.Reveal() != "" || account.SetupUntil != f.now.Add(24*time.Hour).UnixMilli() {
		t.Fatal("invalid bootstrap")
	}
	v, err := f.service.Verify(ctx, " ROOT ", first)
	must(t, err)
	if !v.MustChange() {
		t.Fatal("missing initial change")
	}
	must(t, f.service.Change(ctx, v, f.admin.Password, identity.Secret{}))
	return f
}

func TestIdentityLifecycle(t *testing.T) {
	ctx := t.Context()
	f := setup(t)
	s := f.service
	if err := s.Bootstrap(ctx, "other", "Other", func(identity.Secret) error { return nil }); !errors.Is(err, identity.ErrConflict) {
		t.Fatal(err)
	}
	chosen := random()
	returned, err := s.ProvisionMonitor(ctx, f.admin, "alice", "Alice", &chosen)
	must(t, err)
	if returned.Reveal() != "" {
		t.Fatal("returned explicit password")
	}
	if _, err = s.ProvisionMonitor(ctx, f.admin, "alice", "Duplicate", nil); !errors.Is(err, identity.ErrConflict) {
		t.Fatal(err)
	}
	all, err := f.repo.Accounts(ctx)
	must(t, err)
	if len(all) != 2 {
		t.Fatal("partial user")
	}
	for _, name := range []string{"alice", "unknown", "!"} {
		if _, err = s.Verify(ctx, name, random()); !errors.Is(err, identity.ErrDenied) {
			t.Fatal(err)
		}
	}
	v, err := s.Verify(ctx, "alice", chosen)
	must(t, err)
	if v.MustChange() {
		t.Fatal("explicit password should be permanent")
	}
	plain, err := s.Reveal(ctx, f.admin, "alice")
	must(t, err)
	if plain != chosen {
		t.Fatal("wrong recovered value")
	}
	if err = s.Change(ctx, v, chosen, identity.Secret{}); !errors.Is(err, identity.ErrInvalid) {
		t.Fatal(err)
	}
	next := random()
	must(t, s.Change(ctx, v, next, identity.Secret{}))
	if err = s.Change(ctx, v, random(), identity.Secret{}); !errors.Is(err, identity.ErrConflict) {
		t.Fatal("stale proof")
	}
	plain, err = s.Reveal(ctx, f.admin, "alice")
	must(t, err)
	if plain != next {
		t.Fatal("stale copy")
	}
	tmp, err := s.Reset(ctx, f.admin, "alice")
	must(t, err)
	if _, err = s.Verify(ctx, "alice", next); !errors.Is(err, identity.ErrDenied) {
		t.Fatal("reset ignored")
	}
	v, err = s.Verify(ctx, "alice", tmp)
	must(t, err)
	if !v.MustChange() {
		t.Fatal("missing reset change")
	}
	if _, err = s.Verify(ctx, "alice", tmp); !errors.Is(err, identity.ErrDenied) {
		t.Fatal("reused temporary")
	}
}

func TestAdminProofAndRotation(t *testing.T) {
	ctx := t.Context()
	f := setup(t)
	s := f.service
	temp, err := s.ProvisionMonitor(ctx, f.admin, "alice", "Alice", nil)
	must(t, err)
	for _, bad := range []identity.Proof{
		{Username: "alice", Password: temp, Code: f.admin.Code},
		{Username: "root", Password: random(), Code: f.admin.Code},
		{Username: "root", Password: f.admin.Password, Code: random()},
	} {
		if v, err := s.Reveal(ctx, bad, "alice"); !errors.Is(err, identity.ErrDenied) || v.Reveal() != "" {
			t.Fatal("unauthorized reveal")
		}
		if _, err = s.Reset(ctx, bad, "alice"); !errors.Is(err, identity.ErrDenied) {
			t.Fatal("unauthorized reset")
		}
	}
	if _, err = s.Reveal(ctx, f.admin, "root"); !errors.Is(err, identity.ErrDenied) {
		t.Fatal("self reveal")
	}
	if _, err = s.Reset(ctx, f.admin, "root"); !errors.Is(err, identity.ErrDenied) {
		t.Fatal("self reset")
	}
	disabled := identity.New(f.repo, nil, nil, time.Now)
	if _, err = disabled.Reveal(ctx, f.admin, "alice"); !errors.Is(err, identity.ErrDenied) {
		t.Fatal("no MFA")
	}
	newKey := key()
	newOnly := identity.New(f.repo, vault(t, "v2", map[string]string{"v2": newKey}), factor{f.admin.Code}, time.Now)
	if err = newOnly.Rotate(ctx, f.admin); !errors.Is(err, identity.ErrVault) {
		t.Fatal("missing old key")
	}
	rotating := identity.New(f.repo, vault(t, "v2", map[string]string{"v1": f.key, "v2": newKey}), factor{f.admin.Code}, time.Now)
	must(t, rotating.Rotate(ctx, f.admin))
	value, err := newOnly.Reveal(ctx, f.admin, "alice")
	must(t, err)
	if value != temp {
		t.Fatal("rotation changed password")
	}
	if _, err = s.Reveal(ctx, f.admin, "alice"); !errors.Is(err, identity.ErrVault) {
		t.Fatal("obsolete key worked")
	}
	a, err := f.repo.Lookup(ctx, "alice")
	must(t, err)
	data, err := json.Marshal([]any{a, f.admin, temp})
	must(t, err)
	output := string(data) + fmt.Sprintf("%+v %#v", a, f.admin)
	for _, secret := range []identity.Secret{a.Copy, a.Hash, f.admin.Password, f.admin.Code, temp} {
		if strings.Contains(output, secret.Reveal()) {
			t.Fatal("secret in output")
		}
	}
	f.now = f.now.Add(24 * time.Hour)
	if _, err = s.Verify(ctx, "alice", temp); !errors.Is(err, identity.ErrDenied) {
		t.Fatal("expired password accepted")
	}
}

func TestConcurrentTemporary(t *testing.T) {
	f := setup(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	temp, err := f.service.ProvisionMonitor(ctx, f.admin, "alice", "Alice", nil)
	must(t, err)
	start := make(chan struct{})
	result := make(chan error, 2)
	for range 2 {
		go func() { <-start; _, err := f.service.Verify(ctx, "alice", temp); result <- err }()
	}
	close(start)
	a, b := <-result, <-result
	if (a == nil) == (b == nil) || ctx.Err() != nil {
		t.Fatalf("double consumption: %v %v", a, b)
	}
}

type duringMFA func(context.Context, string, identity.Secret) error

func (fn duringMFA) Consume(ctx context.Context, id string, code identity.Secret) error {
	return fn(ctx, id, code)
}

func TestAdminChangedDuringMFA(t *testing.T) {
	f := setup(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	// Simular que otra operación actualiza la credencial antes del commit.
	factor := duringMFA(func(ctx context.Context, _ string, _ identity.Secret) error {
		verified, err := f.service.Verify(ctx, f.admin.Username, f.admin.Password)
		if err != nil {
			return err
		}
		return f.service.Change(ctx, verified, random(), f.admin.Code)
	})
	s := identity.New(f.repo, vault(t, "v1", map[string]string{"v1": f.key}), factor, time.Now)
	value, err := s.ProvisionMonitor(ctx, f.admin, "alice", "Alice", nil)
	if !errors.Is(err, identity.ErrConflict) || value.Reveal() != "" {
		t.Fatal("stale admin authorization")
	}
	if _, err = f.repo.Lookup(ctx, "alice"); !errors.Is(err, identity.ErrDenied) {
		t.Fatal("unexpected insert")
	}
}

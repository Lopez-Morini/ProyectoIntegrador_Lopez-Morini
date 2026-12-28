package service_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/adapter"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/service"
)

// Intercala una escritura después de leer la cuenta y antes de revalidarla.
type verificationHook struct {
	service.Passwords
	run func() error
}

func (h verificationHook) VerifyPassword(context.Context, domain.Secret, domain.Secret) error {
	return h.run()
}

func TestPermanentPasswordRejectsConcurrentChange(t *testing.T) {
	ctx := t.Context()
	f := setup(t)
	verifier := verificationHook{run: func() error {
		v, err := f.service.VerifyPassword(ctx, f.admin.Username, f.admin.Password)
		if err != nil {
			return err
		}
		return f.service.ChangePassword(ctx, v, random(), f.admin.Code)
	}}
	s := service.New(f.repo, verifier, nil, nil, time.Now)
	v, err := s.VerifyPassword(ctx, f.admin.Username, f.admin.Password)
	if !errors.Is(err, domain.ErrConflict) || v.UserID() != "" {
		t.Fatal("accepted stale verification", err)
	}
}

type rotationHook struct {
	service.Repository
	beforeCommit func() error
}

func (h rotationHook) WithinTransaction(ctx context.Context, run func(service.Tx) error) error {
	if err := h.beforeCommit(); err != nil {
		return err
	}
	return h.Repository.WithinTransaction(ctx, run)
}

func TestRotationRejectsConcurrentChanges(t *testing.T) {
	ctx := t.Context()
	f := setup(t)
	_, err := f.service.CreateMonitor(ctx, f.admin, "alice", "Alice", nil)
	must(t, err)
	keys := vault(t, "v2", map[string]string{"v1": f.key, "v2": key()})
	for _, change := range []func() error{
		func() error {
			_, err := f.service.CreateMonitor(ctx, f.admin, "bob", "Bob", nil)
			return err
		},
		func() error {
			_, err := f.service.ResetPassword(ctx, f.admin, "alice")
			return err
		},
	} {
		repo := rotationHook{f.repo, change}
		s := service.New(repo, verificationHook{run: func() error { return nil }}, keys, factor{f.admin.Code}, time.Now)
		if err := s.RotatePasswordKeys(ctx, f.admin); !errors.Is(err, domain.ErrConflict) {
			t.Fatal("rotation with stale snapshot", err)
		}
		for _, name := range []string{"alice", "bob"} {
			_, err := f.service.RevealPassword(ctx, f.admin, name)
			must(t, err)
		}
	}
}

// Aísla SQL y orquestación de la derivación Argon2. La rotación usa el vault real.
func BenchmarkCredentialStorage(b *testing.B) {
	ctx := b.Context()
	f := setup(b)
	keys := vault(b, "v1", map[string]string{"v1": f.key})
	s := service.New(f.repo, verificationHook{run: func() error { return nil }}, keys, factor{f.admin.Code}, time.Now)
	admin, err := f.repo.FindAccountByUsername(ctx, f.admin.Username)
	must(b, err)
	must(b, f.repo.WithinTransaction(ctx, func(tx service.Tx) error {
		for i := range 128 {
			a, err := domain.NewAccount(fmt.Sprintf("monitor%d", i), "Monitor", "monitor")
			if err != nil {
				return err
			}
			a.Hash = admin.Hash
			a.Copy = keys.SealPassword(a.ID, f.admin.Password)
			if err := tx.CreateAccount(ctx, a, 1); err != nil {
				return err
			}
		}
		return nil
	}))
	b.Run("VerifyPermanent", func(b *testing.B) {
		for b.Loop() {
			if _, err := s.VerifyPassword(ctx, f.admin.Username, f.admin.Password); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Rotate128", func(b *testing.B) {
		for b.Loop() {
			if err := s.RotatePasswordKeys(ctx, f.admin); err != nil {
				b.Fatal(err)
			}
		}
	})
}

type auditFailure struct {
	service.Tx
	err error
}

func (tx auditFailure) RecordAuditEvent(context.Context, string, string, int64) error {
	return tx.err
}

type failingRepository struct {
	service.Repository
	err error
}

func (r failingRepository) WithinTransaction(ctx context.Context, run func(service.Tx) error) error {
	return r.Repository.WithinTransaction(ctx, func(tx service.Tx) error {
		return run(auditFailure{tx, r.err})
	})
}

func TestRecoveryRequiresAuditCommit(t *testing.T) {
	ctx := t.Context()
	f := setup(t)
	temp, err := f.service.CreateMonitor(ctx, f.admin, "alice", "Alice", nil)
	must(t, err)
	failure := errors.New("audit unavailable")
	keys := vault(t, "v2", map[string]string{"v1": f.key, "v2": key()})
	s := service.New(failingRepository{f.repo, failure}, adapter.NewPasswords(), keys, factor{f.admin.Code}, time.Now)
	for _, recovery := range []func(context.Context, service.Proof, string) (domain.Secret, error){s.RevealPassword, s.ResetPassword} {
		value, err := recovery(ctx, f.admin, "alice")
		if !errors.Is(err, failure) || value != (domain.Secret{}) {
			t.Fatal("returned password without committing audit event", err)
		}
	}
	if err := s.RotatePasswordKeys(ctx, f.admin); !errors.Is(err, failure) {
		t.Fatal("rotation without committing audit event", err)
	}
	got, err := f.service.RevealPassword(ctx, f.admin, "alice")
	must(t, err)
	if got != temp {
		t.Fatal("rollback failed")
	}
}

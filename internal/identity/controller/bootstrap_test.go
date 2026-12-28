package controller_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/adapter"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/controller"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/service"
)

type failingBootstrap struct {
	service.Repository
	checkDelivery func()
}

func (r failingBootstrap) WithinTransaction(context.Context, func(service.Tx) error) error {
	r.checkDelivery()
	return domain.ErrConflict
}

func TestDeliveryDirectoryRenamed(t *testing.T) {
	base := t.TempDir()
	dir, moved := filepath.Join(base, "private"), filepath.Join(base, "moved")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "admin.bootstrap")
	original := filepath.Join(moved, "admin.bootstrap")
	repo := failingBootstrap{checkDelivery: func() {
		if _, err := os.Stat(original); err != nil {
			t.Error("delivery left the validated directory")
		}
	}}
	// Simula un cambio de ruta entre la generación de la clave y la entrega.
	now := func() time.Time {
		if err := os.Rename(dir, moved); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		return time.Now()
	}
	s := service.New(repo, adapter.NewPasswords(), nil, nil, now)
	if err := controller.CreateFirstAdmin(t.Context(), s, path, "admin", "Admin"); !errors.Is(err, domain.ErrConflict) {
		t.Fatal(err)
	}
	for _, file := range []string{path, original} {
		if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("uncommitted secret")
		}
	}
}

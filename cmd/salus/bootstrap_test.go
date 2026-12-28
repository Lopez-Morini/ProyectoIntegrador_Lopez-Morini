package main

import (
	"bytes"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/sqlite"
)

func TestInitAdmin(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(dir, "private", "salus.db")
	t.Setenv("SALUS_ADDR", "127.0.0.1:0")
	t.Setenv("SALUS_DB", db)
	output := filepath.Join(dir, "admin.bootstrap")
	var log bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&log, nil))
	args := []string{"init-admin", "root", "Admin", output}
	if err := run(t.Context(), logger, args); err != nil {
		t.Fatal(err)
	}
	stat, err := os.Stat(output)
	if err != nil || stat.Mode().Perm() != 0600 || stat.Size() != 44 || log.Len() != 0 {
		t.Fatal("unsafe delivery")
	}
	if err := run(t.Context(), logger, args); !errors.Is(err, os.ErrExist) {
		t.Fatal("overwrote secret")
	}
	args[3] = output + ".bootstrap"
	if err := run(t.Context(), logger, args); !errors.Is(err, domain.ErrConflict) {
		t.Fatal(err)
	}
	if _, err := os.Stat(args[3]); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("uncommitted secret")
	}
	store, err := sqlite.Open(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err = store.Credentials().FindAccountByUsername(t.Context(), "root"); err != nil {
		t.Fatal(err)
	}
}

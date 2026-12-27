package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/sqlite"
)

func initAdmin(ctx context.Context, store *sqlite.Store, path, username, name string) error {
	// La entrega es explícita y exclusiva, nunca por stdout ni por el log.
	dir, err := os.Lstat(filepath.Dir(path))
	if err != nil || !dir.IsDir() || dir.Mode().Perm()&0077 != 0 || filepath.Ext(path) != ".bootstrap" {
		return errors.New("se requiere un directorio privado y un archivo nuevo .bootstrap")
	}
	service := identity.New(store.Credentials(), nil, nil, time.Now)
	created := false
	err = service.Bootstrap(ctx, username, name, func(password identity.Secret) error {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		created = true
		_, err = f.WriteString(password.Reveal() + "\n")
		return errors.Join(err, f.Sync(), f.Close())
	})
	if err != nil && created {
		return errors.Join(err, os.Remove(path))
	}
	return err
}

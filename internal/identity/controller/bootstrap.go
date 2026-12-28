package controller

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/domain"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/service"
)

func CreateFirstAdmin(ctx context.Context, credentials *service.Service, path, username, name string) error {
	// La entrega es explícita y exclusiva, nunca por stdout ni por el log.
	dir, err := os.Lstat(filepath.Dir(path))
	if err != nil || !dir.IsDir() || dir.Mode().Perm()&0077 != 0 || filepath.Ext(path) != ".bootstrap" {
		return errors.New("se requiere un directorio privado y un archivo nuevo .bootstrap")
	}

	created := false
	err = credentials.CreateFirstAdmin(ctx, username, name, func(password domain.Secret) error {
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

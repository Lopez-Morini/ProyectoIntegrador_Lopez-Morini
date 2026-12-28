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
	parent, file := filepath.Dir(path), filepath.Base(path)
	dir, err := os.Lstat(parent)
	if err != nil || !dir.IsDir() || dir.Mode().Perm()&0077 != 0 || filepath.Ext(path) != ".bootstrap" {
		return errors.New("se requiere un directorio privado y un archivo nuevo .bootstrap")
	}

	// La entrega y su compensación deben usar el mismo directorio validado,
	// incluso si su nombre cambia durante la preparación de la contraseña.
	root, err := os.OpenRoot(parent)
	if err != nil {
		return err
	}
	defer root.Close()
	opened, err := root.Stat(".")
	if err != nil || !os.SameFile(dir, opened) || opened.Mode().Perm()&0077 != 0 {
		return errors.New("directorio de entrega inválido")
	}
	created := false
	err = credentials.CreateFirstAdmin(ctx, username, name, func(password domain.Secret) error {
		f, err := root.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		created = true
		_, err = f.WriteString(password.Reveal() + "\n")
		return errors.Join(err, f.Sync(), f.Close())
	})
	if err != nil && created {
		return errors.Join(err, root.Remove(file))
	}
	return err
}

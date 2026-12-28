package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
)

// Backup crea una instantánea consistente, incluidos los cambios en WAL.
func (s *Store) Backup(ctx context.Context, dest string) error {
	return snapshot(ctx, s.db, dest)
}

// RestoreForTest solo admite una copia local de la versión actual.
// Nunca reemplaza una base, migra una copia antigua ni se invoca al arrancar.
func RestoreForTest(ctx context.Context, source, dest string) (err error) {
	path, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	exists, err := inspectFiles(path, false)
	if err != nil {
		return err
	}
	if !exists {
		return os.ErrNotExist
	}
	db, err := connect(path, true)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	if err = verifySnapshot(ctx, db); err != nil {
		return err
	}
	return snapshot(ctx, db, dest)
}

func snapshot(ctx context.Context, db *sql.DB, dest string) (err error) {
	path, err := privatePath(dest)
	if err != nil {
		return err
	}
	if _, err = inspectFiles(path, true); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".salus-*.tmp")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.Remove(tmp.Name())) }()
	if err = tmp.Close(); err != nil {
		return err
	}
	if _, err = db.ExecContext(ctx, "VACUUM INTO ?", tmp.Name()); err != nil {
		return err
	}
	copyDB, err := connect(tmp.Name(), true)
	if err != nil {
		return err
	}
	if err = errors.Join(verifySnapshot(ctx, copyDB), copyDB.Close()); err != nil {
		return err
	}
	if _, err = inspectFiles(path, true); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	// Publicar la copia cerrada sin reemplazar un destino creado en paralelo.
	return os.Link(tmp.Name(), path)
}

func verifySnapshot(ctx context.Context, db *sql.DB) error {
	s := Store{db}
	if err := s.Ready(ctx); err != nil {
		return err
	}
	if err := checkSchema(ctx, db, migrations); err != nil {
		return err
	}
	var result string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return errors.New("fallo de integridad SQLite")
	}
	var count int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM pragma_foreign_key_check").Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return errors.New("referencias inválidas en la copia")
	}
	return nil
}

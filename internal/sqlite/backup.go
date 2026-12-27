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
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
		return errors.New("backup inseguro")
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
	path, err := prepare(dest, true)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(path))
		}
	}()
	if _, err = db.ExecContext(ctx, "VACUUM INTO ?", path); err != nil {
		return err
	}
	copyDB, err := connect(path, true)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, copyDB.Close()) }()
	return verifySnapshot(ctx, copyDB)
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

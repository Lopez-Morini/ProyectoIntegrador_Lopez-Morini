// Package sqlite implementa la persistencia administrativa local.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

type Store struct{ db *sql.DB }

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Ready(ctx context.Context) error {
	var version int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version != len(migrations) {
		return ErrSchema
	}
	return nil
}

// El directorio es privado, también para los archivos auxiliares de SQLite.
func privatePath(path string) (string, error) {
	if strings.TrimSpace(path) == "" || path == ":memory:" || strings.HasPrefix(path, "file:") {
		return "", errors.New("se requiere un archivo SQLite local")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return "", errors.New("directorio SQLite no privado")
	}
	return path, nil
}

func inspectFiles(path string, exclusive bool) (bool, error) {
	var exists bool
	for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
		info, err := os.Lstat(path + suffix)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return false, err
		}
		if exclusive {
			return false, os.ErrExist
		}
		if suffix == "" {
			exists = true
		} else if !exists {
			return false, errors.New("archivos auxiliares SQLite sin base")
		}
		if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
			return false, errors.New("archivo SQLite inseguro, se requiere archivo regular 0600")
		}
	}
	return exists, nil
}

func prepare(path string, exclusive bool) (string, error) {
	path, err := privatePath(path)
	if err != nil {
		return "", err
	}
	exists, err := inspectFiles(path, exclusive)
	if err != nil {
		return "", err
	}
	flags := os.O_RDWR
	if !exists {
		flags |= os.O_CREATE | os.O_EXCL
	}
	f, err := os.OpenFile(path, flags, 0600)
	if err != nil {
		return "", err
	}
	return path, f.Close()
}

func connect(path string, readOnly bool) (*sql.DB, error) {
	q := url.Values{
		"mode":    {"rw"},
		"_txlock": {"immediate"},
		"_pragma": {"busy_timeout(3000)", "foreign_keys(ON)", "secure_delete(ON)", "synchronous(FULL)", "recursive_triggers(ON)"},
	}
	if readOnly {
		q.Set("mode", "ro")
	} else {
		q.Add("_pragma", "journal_mode(WAL)")
	}
	u := url.URL{Scheme: "file", Path: path, RawQuery: q.Encode()}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	return db, nil
}

func Open(ctx context.Context, path string) (*Store, error) {
	path, err := prepare(path, false)
	if err != nil {
		return nil, err
	}
	db, err := connect(path, false)
	if err != nil {
		return nil, err
	}
	if err = verifyPragmas(ctx, db); err == nil {
		err = migrate(ctx, db, migrations)
	}
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return &Store{db}, nil
}

func verifyPragmas(ctx context.Context, db *sql.DB) error {
	for name, want := range map[string]string{"journal_mode": "wal", "foreign_keys": "1", "busy_timeout": "3000", "synchronous": "2", "secure_delete": "1", "recursive_triggers": "1"} {
		var got string
		if err := db.QueryRowContext(ctx, "PRAGMA "+name).Scan(&got); err != nil {
			return fmt.Errorf("PRAGMA %s: %w", name, err)
		}
		if got != want {
			return fmt.Errorf("PRAGMA %s=%s, se esperaba %s", name, got, want)
		}
	}
	return nil
}

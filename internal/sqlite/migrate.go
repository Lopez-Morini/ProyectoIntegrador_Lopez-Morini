package sqlite

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"strings"
)

var (
	//go:embed migrations/001.sql
	accounts string
	//go:embed migrations/002.sql
	fleet string
	//go:embed migrations/003.sql
	credentials string

	migrations = []string{accounts, fleet, credentials}
	ErrSchema  = errors.New("esquema SQLite incompatible")
)

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// Estas migraciones son aditivas. Cada bloque DDL declara un objeto completo.
// Comprobar también el SQL impide aceptar una versión sin sus restricciones.
func checkSchema(ctx context.Context, q queryer, applied []string) error {
	expected := make(map[string]bool)
	for _, script := range applied {
		script = strings.ReplaceAll(script, "\r\n", "\n")
		for _, ddl := range strings.Split(strings.TrimSpace(script), "\n\n") {
			expected[strings.TrimSuffix(ddl, ";")] = true
		}
	}
	rows, err := q.QueryContext(ctx, "SELECT name,sql FROM sqlite_schema WHERE sql IS NOT NULL AND name NOT GLOB 'sqlite_*'")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name, ddl string
		if err = rows.Scan(&name, &ddl); err != nil {
			return err
		}
		ddl = strings.ReplaceAll(ddl, "\r\n", "\n")
		if !expected[ddl] {
			return fmt.Errorf("%w: objeto inesperado %s", ErrSchema, name)
		}
		delete(expected, ddl)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if len(expected) != 0 {
		return fmt.Errorf("%w: faltan objetos", ErrSchema)
	}
	return nil
}

func migrate(ctx context.Context, db *sql.DB, scripts []string) error {
	return transaction(ctx, db, func(tx *sql.Tx) error {
		var v int
		if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v); err != nil {
			return err
		}
		if v < 0 || v > len(scripts) {
			return fmt.Errorf("%w: user_version=%d", ErrSchema, v)
		}
		if err := checkSchema(ctx, tx, scripts[:v]); err != nil {
			return err
		}
		for i := v; i < len(scripts); i++ {
			if _, err := tx.ExecContext(ctx, scripts[i]); err != nil {
				return fmt.Errorf("migración %03d: %w", i+1, err)
			}
			if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version=%d", i+1)); err != nil {
				return err
			}
		}
		if v != len(scripts) {
			return checkSchema(ctx, tx, scripts)
		}
		return nil
	})
}

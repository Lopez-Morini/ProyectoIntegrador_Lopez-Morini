package sqlite

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBackupPublication(t *testing.T) {
	for _, action := range []string{"cancel", "conflict"} {
		t.Run(action, func(t *testing.T) {
			s := seeded(t, pathFor(t))
			dest := pathFor(t)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			// Mantener ocupada la única conexión hasta observar la espera.
			conn, err := s.db.Conn(ctx)
			must(t, err)
			defer conn.Close()
			waits := s.db.Stats().WaitCount
			done := make(chan error, 1)
			go func() { done <- s.Backup(ctx, dest) }()
			for s.db.Stats().WaitCount == waits {
				select {
				case err := <-done:
					t.Fatalf("unexpected early return: %v", err)
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				case <-time.After(time.Millisecond):
				}
			}
			if _, err := os.Lstat(dest); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("destination visible before VACUUM: %v", err)
			}
			wantErr, wantFiles := context.Canceled, 0
			if action == "cancel" {
				cancel()
			} else {
				must(t, os.WriteFile(dest+"-wal", nil, 0600))
				wantErr, wantFiles = os.ErrExist, 1
			}
			must(t, conn.Close())
			if err := <-done; !errors.Is(err, wantErr) {
				t.Errorf("backup returned %v, want %v", err, wantErr)
			}
			files, err := os.ReadDir(filepath.Dir(dest))
			must(t, err)
			if len(files) != wantFiles || (wantFiles == 1 && files[0].Name() != filepath.Base(dest)+"-wal") {
				t.Errorf("residual files: %v", files)
			}
		})
	}
}

func TestConcurrentBackupSamePath(t *testing.T) {
	s := seeded(t, pathFor(t))
	dest := pathFor(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 2)
	for range 2 {
		go func() { done <- s.Backup(ctx, dest) }()
	}
	first, second := <-done, <-done
	if first != nil {
		first, second = second, first
	}
	if first != nil || !errors.Is(second, os.ErrExist) {
		t.Fatalf("expected one backup, one conflict: %v, %v", first, second)
	}
	must(t, RestoreForTest(ctx, dest, pathFor(t)))
}

func TestRestoreRejectsUnsafeSidecar(t *testing.T) {
	s := seeded(t, pathFor(t))
	source, dest := pathFor(t), pathFor(t)
	must(t, s.Backup(t.Context(), source))
	must(t, os.Symlink(source, source+"-shm"))
	if err := RestoreForTest(t.Context(), source, dest); err == nil {
		t.Fatal("accepted symbolic link as SQLite sidecar")
	}
	if _, err := os.Lstat(dest); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("destination should remain absent: %v", err)
	}
}

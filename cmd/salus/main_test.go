package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/sqlite"
)

func TestLoadConfig(t *testing.T) {
	for _, tc := range []struct {
		addr, path string
		valid      bool
	}{
		{"127.0.0.1:8080", "data/salus.db", true},
		{"[::1]:0", "data/local.db", true},
		{"0.0.0.0:8080", "data/salus.db", false},
		{"bad", "data/salus.db", false},
		{"127.0.0.1:99999", "data/salus.db", false},
		{"127.0.0.1:80", "", false},
		{"127.0.0.1:80", ":memory:", false},
		{"127.0.0.1:80", "file:foo", false},
	} {
		t.Setenv("SALUS_ADDR", tc.addr)
		t.Setenv("SALUS_DB", tc.path)
		cfg, err := loadConfig()
		if (err == nil) != tc.valid || tc.valid && (cfg.Address.String() != tc.addr || cfg.Database != tc.path) {
			t.Errorf("%+v: %+v %v", tc, cfg, err)
		}
	}
}

func TestComposition(t *testing.T) {
	store, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "private", "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	handler := routes(store, func(mux *http.ServeMux) {
		mux.HandleFunc("GET /test", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(202) })
	})
	check := func(method, path string, want int) {
		t.Helper()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		if method == "GET" && (path == "/health" || path == "/ready") && rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s %d: falta no-store", path, rec.Code)
		}
		if rec.Code != want {
			t.Errorf("%s %s: %d", method, path, rec.Code)
		}
	}
	check("GET", "/health", 204)
	check("GET", "/ready", 204)
	check("GET", "/test", 202)
	check("GET", "/api/users", 404)
	check("POST", "/health", 405)
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	check("GET", "/ready", 503)
	check("GET", "/health", 204)
}

// La segunda aceptación falla mientras la primera solicitud sigue usando el servicio.
type failingListener struct {
	net.Conn
	active chan struct{}
}

func (l *failingListener) Addr() net.Addr { return &net.TCPAddr{} }
func (l *failingListener) Close() error   { return nil }
func (l *failingListener) Accept() (net.Conn, error) {
	if l.Conn != nil {
		c := l.Conn
		l.Conn = nil
		return c, nil
	}
	<-l.active
	return nil, net.ErrClosed
}

func TestServeDrainsAfterAcceptFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, server := net.Pipe()
		defer client.Close()
		active, release := make(chan struct{}), make(chan struct{})
		handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			close(active)
			<-release
			w.WriteHeader(http.StatusNoContent)
		})
		done := make(chan error, 1)
		go func() {
			done <- serve(t.Context(), &failingListener{server, active}, handler, slog.New(slog.DiscardHandler))
		}()
		if _, err := io.WriteString(client, "GET / HTTP/1.1\r\nHost: local\r\nConnection: close\r\n\r\n"); err != nil {
			t.Fatal(err)
		}
		<-active
		synctest.Wait()
		if len(done) != 0 {
			t.Error("serve terminó con una solicitud activa")
		}
		close(release)
		if _, err := io.Copy(io.Discard, client); err != nil {
			t.Fatal(err)
		}
		if err := <-done; !errors.Is(err, net.ErrClosed) {
			t.Fatalf("error de Accept perdido: %v", err)
		}
	})
}

func TestServeShutdown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- serve(ctx, listener, http.NotFoundHandler(), slog.New(slog.NewJSONHandler(io.Discard, nil)))
	}()
	client := http.Client{Timeout: 3 * time.Second}
	response, err := client.Get("http://" + listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(6 * time.Second):
		t.Fatal("shutdown timeout")
	}
	if _, err := listener.Accept(); err == nil {
		t.Fatal("listener remains open")
	}
}

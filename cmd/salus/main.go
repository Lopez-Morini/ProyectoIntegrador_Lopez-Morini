package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/sqlite"
)

type config struct {
	Address  netip.AddrPort
	Database string
}

func loadConfig() (config, error) {
	addr := "127.0.0.1:8080"
	if value, ok := os.LookupEnv("SALUS_ADDR"); ok {
		addr = value
	}
	ap, err := netip.ParseAddrPort(addr)
	if err != nil || !ap.Addr().IsLoopback() {
		return config{}, errors.New("SALUS_ADDR requiere IP de loopback y puerto")
	}
	db := "data/salus.db"
	if value, ok := os.LookupEnv("SALUS_DB"); ok {
		db = value
	}
	if strings.TrimSpace(db) == "" || db == ":memory:" || strings.HasPrefix(db, "file:") {
		return config{}, errors.New("SALUS_DB requiere una ruta local")
	}
	return config{ap, db}, nil
}

type readiness interface{ Ready(context.Context) error }

// La composición inyecta las rutas de las integraciones cuando estén disponibles.
type registerRoutes func(*http.ServeMux)

func routes(store readiness, integrations ...registerRoutes) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if store.Ready(ctx) != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	for _, register := range integrations {
		register(mux)
	}
	return mux
}

func serve(ctx context.Context, listener net.Listener, handler http.Handler, log *slog.Logger) error {
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: time.Minute, ErrorLog: slog.NewLogLogger(log.Handler(), slog.LevelError)}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	log.Info("servidor iniciado", "address", listener.Addr().String())
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(timeout); err != nil {
		return errors.Join(err, srv.Close())
	}
	if err := <-done; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	log.Info("servidor detenido")
	return nil
}

func run(ctx context.Context, log *slog.Logger, args []string) (err error) {
	if len(args) != 0 && (len(args) != 4 || args[0] != "init-admin") {
		return errors.New("uso: salus [init-admin usuario nombre archivo.bootstrap]")
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	store, err := sqlite.Open(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("abrir almacenamiento: %w", err)
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	if len(args) != 0 {
		return initAdmin(ctx, store, args[3], args[1], args[2])
	}
	listener, err := net.Listen("tcp", cfg.Address.String())
	if err != nil {
		return err
	}
	return serve(ctx, listener, routes(store), log)
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, log, os.Args[1:])
	stop()
	if err != nil {
		log.Error("fallo del servidor", "error", err)
		os.Exit(1)
	}
}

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

	health "github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/health/controller"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/adapter"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/controller"
	"github.com/franco2355/ProyectoIntegrador_Lopez-Morini/internal/identity/service"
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

type registerRoutes func(*http.ServeMux)

func routes(store *sqlite.Store, integrations ...registerRoutes) http.Handler {
	mux := http.NewServeMux()
	health.RegisterRoutes(mux, store)
	for _, register := range integrations {
		register(mux)
	}
	return mux
}

func serve(ctx context.Context, listener net.Listener, handler http.Handler, log *slog.Logger) error {
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelError),
	}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	log.Info("servidor iniciado", "address", listener.Addr().String())
	// Un error de Accept también deja solicitudes activas que dependen de SQLite.
	var serveErr error
	select {
	case serveErr = <-done:
	case <-ctx.Done():
	}
	timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	shutdownErr := srv.Shutdown(timeout)
	if shutdownErr != nil {
		shutdownErr = errors.Join(shutdownErr, srv.Close())
	}
	// Serve siempre devuelve un error, incluso durante un cierre normal.
	if serveErr == nil {
		serveErr = <-done
	}
	if errors.Is(serveErr, http.ErrServerClosed) {
		serveErr = nil
	}
	if err := errors.Join(serveErr, shutdownErr); err != nil {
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
		credentials := service.New(store.Credentials(), adapter.NewPasswords(), nil, nil, time.Now)
		return controller.CreateFirstAdmin(ctx, credentials, args[3], args[1], args[2])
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

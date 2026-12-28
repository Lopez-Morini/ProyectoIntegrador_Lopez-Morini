package controller

import (
	"context"
	"net/http"
	"time"
)

type readiness interface{ Ready(context.Context) error }

type Controller struct {
	store readiness
}

func RegisterRoutes(mux *http.ServeMux, store readiness) {
	c := Controller{store: store}
	mux.HandleFunc("GET /health", c.CheckHealth)
	mux.HandleFunc("GET /ready", c.CheckReadiness)
}

func (Controller) CheckHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (c Controller) CheckReadiness(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	if c.store.Ready(ctx) != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

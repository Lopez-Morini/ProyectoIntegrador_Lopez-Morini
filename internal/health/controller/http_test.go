package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

type busyStore struct{}

func (busyStore) Ready(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func TestReadinessRespectsDeadlineAndCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		mux := http.NewServeMux()
		RegisterRoutes(mux, busyStore{})
		for _, tc := range []struct {
			path     string
			canceled bool
			status   int
			elapsed  time.Duration
		}{
			{"/health", false, 204, 0},
			{"/ready", false, 503, time.Second},
			{"/ready", true, 503, 0},
		} {
			ctx, cancel := context.WithCancel(t.Context())
			if tc.canceled {
				cancel()
			}
			w := httptest.NewRecorder()
			start := time.Now()
			mux.ServeHTTP(w, httptest.NewRequestWithContext(ctx, "GET", tc.path, nil))
			cancel()
			if w.Code != tc.status || time.Since(start) != tc.elapsed || w.Body.Len() != 0 {
				t.Errorf("%+v: status=%d duration=%v body=%d", tc, w.Code, time.Since(start), w.Body.Len())
			}
		}
	})
}

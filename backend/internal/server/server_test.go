package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

func newTestServer(db fakeDB) http.Handler {
	return New(slog.New(slog.NewTextHandler(io.Discard, nil)), db)
}

func TestRoutes(t *testing.T) {
	h := newTestServer(fakeDB{})

	tests := []struct {
		method, path string
		want         int
	}{
		{"GET", "/health", http.StatusOK},
		{"GET", "/ready", http.StatusOK},
		{"GET", "/api/v1/ping", http.StatusOK},
		{"POST", "/health", http.StatusMethodNotAllowed},
		{"GET", "/nao-existe", http.StatusNotFound},
		{"OPTIONS", "/api/v1/ping", http.StatusNoContent},
	}

	for _, tt := range tests {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
		if rec.Code != tt.want {
			t.Errorf("%s %s: status = %d, esperado %d", tt.method, tt.path, rec.Code, tt.want)
		}
	}
}

func TestDBDown(t *testing.T) {
	h := newTestServer(fakeDB{err: errors.New("conexão recusada")})

	// /health continua 200: não depende do banco
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/health status = %d, esperado 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/ready", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("/ready status = %d, esperado 503", rec.Code)
	}
}

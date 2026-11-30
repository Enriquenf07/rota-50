package server

import (
	"log/slog"
	"net/http"

	"rota-50/backend/internal/handler"
	"rota-50/backend/internal/middleware"
)

// New monta o roteador com todas as rotas e middlewares.
func New(logger *slog.Logger, db handler.Pinger) http.Handler {
	h := handler.New(db)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("GET /ready", h.Ready)

	api := http.NewServeMux()
	api.HandleFunc("GET /ping", h.Ping)
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", api))

	return middleware.Chain(mux,
		middleware.Recover(logger),
		middleware.Logger(logger),
		middleware.CORS,
	)
}

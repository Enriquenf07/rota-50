package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

// Pinger é qualquer coisa que saiba verificar se o banco está de pé (ex.: *pgxpool.Pool).
type Pinger interface {
	Ping(ctx context.Context) error
}

type Handler struct {
	DB Pinger
}

func New(db Pinger) *Handler {
	return &Handler{DB: db}
}

// Health diz só se o processo está vivo. Não toca no banco de propósito:
// monitores chamam essa rota o tempo todo e isso impediria o Neon de suspender.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Ready verifica também o banco. Timeout folgado porque o Neon pode estar acordando.
func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err := h.DB.Ping(ctx); err != nil {
		slog.Error("ready: banco indisponível", "err", err)
		JSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded", "database": "down"})
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ok", "database": "up"})
}

func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]any{
		"message": "pong",
		"time":    time.Now().UTC(),
	})
}

// JSON escreve uma resposta JSON com o status informado.
func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("falha ao codificar resposta", "err", err)
	}
}

// Error escreve uma resposta de erro padronizada.
func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]string{"error": msg})
}

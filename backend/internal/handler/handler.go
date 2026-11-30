package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"rota-50/backend/internal/catalogo"
)

// Pinger é qualquer coisa que saiba verificar se o banco está de pé (ex.: *pgxpool.Pool).
type Pinger interface {
	Ping(ctx context.Context) error
}

// Catalogo são as consultas públicas do site (implementado por *catalogo.Store).
type Catalogo interface {
	ListarPublicadas(ctx context.Context, limite int) ([]catalogo.ViagemResumo, error)
	Viagem(ctx context.Context, slug string) (catalogo.ViagemDetalhe, error)
	Contato(ctx context.Context) (catalogo.Contato, error)
}

type Handler struct {
	DB       Pinger
	Catalogo Catalogo
}

func New(db Pinger, cat Catalogo) *Handler {
	return &Handler{DB: db, Catalogo: cat}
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

// ListarViagens: GET /api/v1/viagens?limite=6
func (h *Handler) ListarViagens(w http.ResponseWriter, r *http.Request) {
	limite := 12
	if v, err := strconv.Atoi(r.URL.Query().Get("limite")); err == nil && v > 0 && v <= 50 {
		limite = v
	}

	viagens, err := h.Catalogo.ListarPublicadas(r.Context(), limite)
	if err != nil {
		slog.Error("listando viagens", "err", err)
		Error(w, http.StatusInternalServerError, "não foi possível carregar as viagens")
		return
	}
	JSON(w, http.StatusOK, map[string]any{"viagens": viagens})
}

// Viagem: GET /api/v1/viagens/{slug} (só publicadas)
func (h *Handler) Viagem(w http.ResponseWriter, r *http.Request) {
	v, err := h.Catalogo.Viagem(r.Context(), chi.URLParam(r, "slug"))
	if errors.Is(err, catalogo.ErrNaoEncontrada) {
		Error(w, http.StatusNotFound, "viagem não encontrada")
		return
	}
	if err != nil {
		slog.Error("carregando viagem", "err", err)
		Error(w, http.StatusInternalServerError, "não foi possível carregar a viagem")
		return
	}
	JSON(w, http.StatusOK, v)
}

// Contato: GET /api/v1/contato
func (h *Handler) Contato(w http.ResponseWriter, r *http.Request) {
	c, err := h.Catalogo.Contato(r.Context())
	if err != nil {
		slog.Error("lendo contato", "err", err)
		Error(w, http.StatusInternalServerError, "não foi possível carregar o contato")
		return
	}
	JSON(w, http.StatusOK, c)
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

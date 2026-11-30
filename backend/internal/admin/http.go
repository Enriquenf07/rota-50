package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"rota-50/backend/internal/auth"
	"rota-50/backend/internal/handler"
)

// Cadastros é o que o Handler precisa do Store (interface para facilitar testes).
type Cadastros interface {
	Categorias(ctx context.Context) ([]Categoria, error)
	Viagens(ctx context.Context) ([]ViagemOpcao, error)
	Viagem(ctx context.Context, id string) (ViagemCompleta, error)
	CriarViagem(ctx context.Context, usuarioID string, v NovaViagem) (string, error)
	AtualizarViagem(ctx context.Context, usuarioID, id string, v NovaViagem) error
	Saida(ctx context.Context, id string) (SaidaCompleta, error)
	CriarSaida(ctx context.Context, usuarioID string, n NovaSaida) (string, error)
	AtualizarSaida(ctx context.Context, usuarioID, id string, n NovaSaida) error
}

type Handler struct {
	Store Cadastros
	// Agora permite fixar "hoje" nos testes.
	Agora func() time.Time
}

func NewHandler(s Cadastros) *Handler {
	return &Handler{Store: s, Agora: time.Now}
}

func (h *Handler) hoje() time.Time {
	t := h.Agora()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func erroValidacao(w http.ResponseWriter, e Erros) {
	handler.JSON(w, http.StatusUnprocessableEntity, map[string]any{
		"error":  "Revise os campos destacados.",
		"campos": e,
	})
}

func erroInterno(w http.ResponseWriter, msg string, err error) {
	slog.Error(msg, "err", err)
	handler.Error(w, http.StatusInternalServerError, "não foi possível concluir: "+msg)
}

// ------------------------------------------------------------------ listas

func (h *Handler) Categorias(w http.ResponseWriter, r *http.Request) {
	cs, err := h.Store.Categorias(r.Context())
	if err != nil {
		erroInterno(w, "carregar as categorias", err)
		return
	}
	handler.JSON(w, http.StatusOK, map[string]any{"categorias": cs})
}

func (h *Handler) Viagens(w http.ResponseWriter, r *http.Request) {
	vs, err := h.Store.Viagens(r.Context())
	if err != nil {
		erroInterno(w, "carregar as viagens", err)
		return
	}
	handler.JSON(w, http.StatusOK, map[string]any{"viagens": vs})
}

// ------------------------------------------------------------------ viagens

func lerViagem(w http.ResponseWriter, r *http.Request) (NovaViagem, bool) {
	var v NovaViagem
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		handler.Error(w, http.StatusBadRequest, "dados inválidos")
		return v, false
	}
	v.Normalizar()
	if e := v.Validar(); len(e) > 0 {
		erroValidacao(w, e)
		return v, false
	}
	return v, true
}

// responderErroViagem trata os erros comuns a criar e editar; devolve false se não tratou.
func responderErroViagem(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, ErrSlugEmUso):
		erroValidacao(w, Erros{"slug": "Já existe uma viagem com esse endereço. Escolha outro."})
	case errors.Is(err, ErrCategoriaInvalida):
		erroValidacao(w, Erros{"categoria": "Categoria não encontrada."})
	case errors.Is(err, ErrViagemInexistente):
		handler.Error(w, http.StatusNotFound, "viagem não encontrada")
	default:
		return false
	}
	return true
}

func (h *Handler) Viagem(w http.ResponseWriter, r *http.Request) {
	v, err := h.Store.Viagem(r.Context(), chi.URLParam(r, "id"))
	if errors.Is(err, ErrViagemInexistente) {
		handler.Error(w, http.StatusNotFound, "viagem não encontrada")
		return
	}
	if err != nil {
		erroInterno(w, "carregar a viagem", err)
		return
	}
	handler.JSON(w, http.StatusOK, v)
}

func (h *Handler) CriarViagem(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UsuarioDe(r.Context())
	v, ok := lerViagem(w, r)
	if !ok {
		return
	}
	id, err := h.Store.CriarViagem(r.Context(), u.ID, v)
	if err != nil {
		if !responderErroViagem(w, err) {
			erroInterno(w, "salvar a viagem", err)
		}
		return
	}
	handler.JSON(w, http.StatusCreated, map[string]string{"id": id, "slug": v.Slug})
}

func (h *Handler) AtualizarViagem(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UsuarioDe(r.Context())
	v, ok := lerViagem(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "id")
	if err := h.Store.AtualizarViagem(r.Context(), u.ID, id, v); err != nil {
		if !responderErroViagem(w, err) {
			erroInterno(w, "salvar a viagem", err)
		}
		return
	}
	handler.JSON(w, http.StatusOK, map[string]string{"id": id, "slug": v.Slug})
}

// ------------------------------------------------------------------ saídas

func lerSaida(w http.ResponseWriter, r *http.Request) (NovaSaida, bool) {
	var n NovaSaida
	if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
		handler.Error(w, http.StatusBadRequest, "dados inválidos")
		return n, false
	}
	n.Normalizar()
	return n, true
}

func (h *Handler) Saida(w http.ResponseWriter, r *http.Request) {
	s, err := h.Store.Saida(r.Context(), chi.URLParam(r, "id"))
	if errors.Is(err, ErrSaidaInexistente) {
		handler.Error(w, http.StatusNotFound, "saída não encontrada")
		return
	}
	if err != nil {
		erroInterno(w, "carregar a saída", err)
		return
	}
	handler.JSON(w, http.StatusOK, s)
}

func (h *Handler) CriarSaida(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UsuarioDe(r.Context())
	n, ok := lerSaida(w, r)
	if !ok {
		return
	}
	if e := n.Validar(h.hoje(), ""); len(e) > 0 {
		erroValidacao(w, e)
		return
	}

	id, err := h.Store.CriarSaida(r.Context(), u.ID, n)
	switch {
	case errors.Is(err, ErrViagemInexistente):
		erroValidacao(w, Erros{"viagem_id": "Viagem não encontrada."})
	case err != nil:
		erroInterno(w, "salvar a saída", err)
	default:
		handler.JSON(w, http.StatusCreated, map[string]string{"id": id})
	}
}

func (h *Handler) AtualizarSaida(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UsuarioDe(r.Context())
	id := chi.URLParam(r, "id")

	atual, err := h.Store.Saida(r.Context(), id)
	if errors.Is(err, ErrSaidaInexistente) {
		handler.Error(w, http.StatusNotFound, "saída não encontrada")
		return
	}
	if err != nil {
		erroInterno(w, "carregar a saída", err)
		return
	}

	n, ok := lerSaida(w, r)
	if !ok {
		return
	}
	n.ViagemID = atual.ViagemID // a viagem de uma saída não muda
	e := n.Validar(h.hoje(), atual.DataIda)
	if n.VagasTotal < atual.VagasOcupadas {
		e["vagas_total"] = vagasMsg(atual.VagasOcupadas)
	}
	if len(e) > 0 {
		erroValidacao(w, e)
		return
	}

	err = h.Store.AtualizarSaida(r.Context(), u.ID, id, n)
	var vagas ErrVagasInsuficientes
	switch {
	case errors.As(err, &vagas):
		// alguém reservou entre a leitura e a gravação
		erroValidacao(w, Erros{"vagas_total": vagasMsg(vagas.Ocupadas)})
	case errors.Is(err, ErrSaidaInexistente):
		handler.Error(w, http.StatusNotFound, "saída não encontrada")
	case err != nil:
		erroInterno(w, "salvar a saída", err)
	default:
		handler.JSON(w, http.StatusOK, map[string]string{"id": id})
	}
}

func vagasMsg(ocupadas int) string {
	return fmt.Sprintf("Já existem %d vagas reservadas; o total não pode ser menor que isso.", ocupadas)
}

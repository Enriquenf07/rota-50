package auth

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net/http"

	"rota-50/backend/internal/handler"
)

const CookieNome = "rota50_admin"

// Sessoes é o que o Handler precisa do Store (interface para facilitar testes).
type Sessoes interface {
	Login(ctx context.Context, email, senha, ip, userAgent string) (string, Usuario, error)
	Usuario(ctx context.Context, token string) (Usuario, error)
	Logout(ctx context.Context, token string) error
}

type Handler struct {
	Sessoes Sessoes
	// Secure liga a flag Secure do cookie (só HTTPS). Deve ser true em produção.
	Secure bool
	// CrossSite: site e API em domínios diferentes → SameSite=None (exige Secure).
	CrossSite bool
}

type ctxKey struct{}

// UsuarioDe devolve o admin logado (colocado no contexto pelo middleware Exigir).
func UsuarioDe(ctx context.Context) (Usuario, bool) {
	u, ok := ctx.Value(ctxKey{}).(Usuario)
	return u, ok
}

func (h *Handler) cookie(valor string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     CookieNome,
		Value:    valor,
		Path:     "/api/v1/admin",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.Secure,
		SameSite: sameSite(h.CrossSite),
	}
}

func sameSite(crossSite bool) http.SameSite {
	if crossSite {
		return http.SameSiteNoneMode
	}
	return http.SameSiteLaxMode
}

// Login: POST /api/v1/admin/login  {"email": "...", "senha": "..."}
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
		Senha string `json:"senha"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Email == "" || body.Senha == "" {
		handler.Error(w, http.StatusBadRequest, "informe e-mail e senha")
		return
	}

	token, u, err := h.Sessoes.Login(r.Context(), body.Email, body.Senha, r.RemoteAddr, r.UserAgent())
	switch {
	case errors.Is(err, ErrCredenciais):
		handler.Error(w, http.StatusUnauthorized, err.Error())
		return
	case errors.Is(err, ErrBloqueado):
		handler.Error(w, http.StatusTooManyRequests, err.Error())
		return
	case err != nil:
		slog.Error("login", "err", err)
		handler.Error(w, http.StatusInternalServerError, "não foi possível entrar agora")
		return
	}

	http.SetCookie(w, h.cookie(token, int(SessaoDuracao.Seconds())))
	handler.JSON(w, http.StatusOK, map[string]any{"usuario": u})
}

// Logout: POST /api/v1/admin/logout
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(CookieNome); err == nil && c.Value != "" {
		if err := h.Sessoes.Logout(r.Context(), c.Value); err != nil {
			slog.Error("logout", "err", err)
		}
	}
	http.SetCookie(w, h.cookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

// Me: GET /api/v1/admin/me (rota protegida)
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	u, _ := UsuarioDe(r.Context())
	handler.JSON(w, http.StatusOK, map[string]any{"usuario": u})
}

// Exigir bloqueia a rota para quem não tem sessão válida.
func (h *Handler) Exigir(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(CookieNome)
		if err != nil || c.Value == "" {
			handler.Error(w, http.StatusUnauthorized, "faça login para continuar")
			return
		}
		u, err := h.Sessoes.Usuario(r.Context(), c.Value)
		if errors.Is(err, ErrSemSessao) {
			http.SetCookie(w, h.cookie("", -1))
			handler.Error(w, http.StatusUnauthorized, "sua sessão expirou; entre novamente")
			return
		}
		if err != nil {
			slog.Error("validando sessão", "err", err)
			handler.Error(w, http.StatusInternalServerError, "erro ao validar a sessão")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
	})
}

// ExigirJSON recusa POST/PUT/PATCH/DELETE que não sejam JSON. Formulários HTML
// de outros sites não conseguem enviar application/json sem CORS, então isso
// (junto com SameSite=Lax) protege o painel contra CSRF. Também limita o corpo a 1 MB.
func ExigirJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if mt != "application/json" {
				handler.Error(w, http.StatusUnsupportedMediaType, "envie os dados como JSON")
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		}
		next.ServeHTTP(w, r)
	})
}

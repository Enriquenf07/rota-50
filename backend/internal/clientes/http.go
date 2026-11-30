package clientes

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"rota-50/backend/internal/email"
	"rota-50/backend/internal/handler"
)

const CookieNome = "rota50_cliente"

// Acessos é o que o Handler precisa do Store (interface para facilitar testes).
type Acessos interface {
	CriarLink(ctx context.Context, email, ip string) (string, error)
	Verificar(ctx context.Context, token, nome, ip, userAgent string) (string, Cliente, error)
	Cliente(ctx context.Context, sessao string) (Cliente, error)
	Logout(ctx context.Context, sessao string) error
}

type Handler struct {
	Store   Acessos
	Email   email.Enviador
	SiteURL string // ex.: https://rota50.com.br
	Secure  bool   // cookie só via HTTPS (produção)
	// CrossSite: site e API em domínios diferentes → SameSite=None (exige Secure).
	CrossSite bool
}

var reEmail = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func normalizarEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

// ipDe tira a porta do RemoteAddr ("1.2.3.4:51234" → "1.2.3.4"); sem isso o
// limite por IP nunca dispararia, porque cada conexão usa uma porta diferente.
func ipDe(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

type ctxKey struct{}

func ClienteDe(ctx context.Context) (Cliente, bool) {
	c, ok := ctx.Value(ctxKey{}).(Cliente)
	return c, ok
}

func (h *Handler) cookie(valor string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     CookieNome,
		Value:    valor,
		Path:     "/api/v1/cliente",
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

// PedirLink: POST /api/v1/cliente/link {"email": "..."}
// Responde igual para qualquer e-mail (cadastrado ou não), para não revelar quem é cliente.
func (h *Handler) PedirLink(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		handler.Error(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	addr := normalizarEmail(body.Email)
	if len(addr) > 254 || !reEmail.MatchString(addr) {
		handler.JSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error":  "Confira o e-mail digitado.",
			"campos": map[string]string{"email": "Informe um e-mail válido, como nome@exemplo.com."},
		})
		return
	}

	token, err := h.Store.CriarLink(r.Context(), addr, ipDe(r))
	if errors.Is(err, ErrMuitosPedidos) {
		handler.Error(w, http.StatusTooManyRequests,
			"Você já pediu alguns links agora há pouco. Confira sua caixa de entrada (e o spam) ou tente de novo em alguns minutos.")
		return
	}
	if err != nil {
		slog.Error("criando link de acesso", "err", err)
		handler.Error(w, http.StatusInternalServerError, "Não foi possível gerar o link agora. Tente novamente.")
		return
	}

	link := h.SiteURL + "/entrar/verificar?token=" + url.QueryEscape(token)
	if err := h.Email.Enviar(r.Context(), emailLinkAcesso(addr, link)); err != nil {
		slog.Error("enviando link de acesso", "err", err)
		handler.Error(w, http.StatusBadGateway, "Não conseguimos enviar o e-mail agora. Tente novamente em instantes.")
		return
	}
	handler.JSON(w, http.StatusAccepted, map[string]bool{"ok": true})
}

// Verificar: POST /api/v1/cliente/verificar {"token": "...", "nome": "..."}
func (h *Handler) Verificar(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token string `json:"token"`
		Nome  string `json:"nome"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Token == "" {
		handler.Error(w, http.StatusBadRequest, "link inválido")
		return
	}
	nome := strings.Join(strings.Fields(body.Nome), " ")
	if body.Nome != "" && (utf8.RuneCountInString(nome) < 2 || utf8.RuneCountInString(nome) > 100) {
		handler.JSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error":        "Confira o nome.",
			"precisa_nome": true,
			"campos":       map[string]string{"nome": "Informe seu nome (entre 2 e 100 letras)."},
		})
		return
	}

	sessao, c, err := h.Store.Verificar(r.Context(), body.Token, nome, ipDe(r), r.UserAgent())
	switch {
	case errors.Is(err, ErrLinkInvalido):
		handler.JSON(w, http.StatusGone, map[string]any{
			"error":  "Este link expirou ou já foi usado. Peça um novo para entrar.",
			"codigo": "link_invalido",
		})
		return
	case errors.Is(err, ErrPrecisaNome):
		handler.JSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error":        "Falta só seu nome para criarmos sua conta.",
			"precisa_nome": true,
		})
		return
	case err != nil:
		slog.Error("verificando link de acesso", "err", err)
		handler.Error(w, http.StatusInternalServerError, "Não foi possível entrar agora. Tente novamente.")
		return
	}

	http.SetCookie(w, h.cookie(sessao, int(SessaoDuracao.Seconds())))
	handler.JSON(w, http.StatusOK, map[string]any{"cliente": c})
}

// Me: GET /api/v1/cliente/me (protegida)
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	c, _ := ClienteDe(r.Context())
	handler.JSON(w, http.StatusOK, map[string]any{"cliente": c})
}

// Logout: POST /api/v1/cliente/logout
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(CookieNome); err == nil && c.Value != "" {
		if err := h.Store.Logout(r.Context(), c.Value); err != nil {
			slog.Error("logout cliente", "err", err)
		}
	}
	http.SetCookie(w, h.cookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

// Exigir bloqueia a rota para quem não está logado como cliente.
func (h *Handler) Exigir(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ck, err := r.Cookie(CookieNome)
		if err != nil || ck.Value == "" {
			handler.Error(w, http.StatusUnauthorized, "Entre na sua conta para continuar.")
			return
		}
		c, err := h.Store.Cliente(r.Context(), ck.Value)
		if errors.Is(err, ErrSemSessao) {
			http.SetCookie(w, h.cookie("", -1))
			handler.Error(w, http.StatusUnauthorized, "Sua sessão expirou. Entre novamente.")
			return
		}
		if err != nil {
			slog.Error("validando sessão de cliente", "err", err)
			handler.Error(w, http.StatusInternalServerError, "erro ao validar a sessão")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, c)))
	})
}

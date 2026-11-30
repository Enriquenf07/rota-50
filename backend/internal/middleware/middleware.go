package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	chimw "github.com/go-chi/chi/v5/middleware"
)

// Logger registra cada requisição em JSON via slog, com o request id do chi.
func Logger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := chimw.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)

			status := ww.Status()
			if status == 0 {
				status = http.StatusOK
			}
			logger.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", status,
				"bytes", ww.BytesWritten(),
				"duration", time.Since(start).String(),
				"ip", r.RemoteAddr,
				"request_id", chimw.GetReqID(r.Context()),
			)
		})
	}
}

// Recover transforma panics em 500 com corpo JSON e registra o stack no log.
func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					if err == http.ErrAbortHandler {
						panic(err)
					}
					logger.Error("panic",
						"err", err,
						"request_id", chimw.GetReqID(r.Context()),
						"stack", string(debug.Stack()),
					)
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte(`{"error":"erro interno"}`))
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// NoStore impede que navegadores e proxies guardem respostas do painel em cache.
func NoStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// CORS libera o navegador a chamar a API (com cookies) só a partir das origens
// da lista. "*" não serve aqui: navegadores recusam "*" em requisições com cookie.
// Origens fora da lista não recebem os cabeçalhos e o navegador bloqueia a
// resposta — isso também impede outros sites de usarem a sessão do painel.
//
// Aceita curinga de subdomínio, útil para os previews do Cloudflare Pages:
// "https://*.rota50.pages.dev" libera "https://abc123.rota50.pages.dev".
func CORS(origens []string) func(http.Handler) http.Handler {
	permitidas := make(map[string]bool, len(origens))
	type curinga struct{ esquema, sufixo string }
	var curingas []curinga
	for _, o := range origens {
		if esquema, resto, ok := strings.Cut(o, "://*."); ok {
			curingas = append(curingas, curinga{esquema + "://", "." + resto})
			continue
		}
		permitidas[o] = true
	}
	permitida := func(origem string) bool {
		if permitidas[origem] {
			return true
		}
		for _, c := range curingas {
			if host, ok := strings.CutPrefix(origem, c.esquema); ok &&
				strings.HasSuffix(host, c.sufixo) && !strings.ContainsAny(strings.TrimSuffix(host, c.sufixo), "/:@") {
				return true
			}
		}
		return false
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origem := r.Header.Get("Origin")
			w.Header().Add("Vary", "Origin")
			if origem != "" && !permitida(origem) {
				// aparece no log do Render: mostra exatamente o que falta em CORS_ORIGINS
				slog.Warn("CORS: origem bloqueada (adicione em CORS_ORIGINS se for o site)",
					"origem", origem, "path", r.URL.Path)
			}
			if origem != "" && permitida(origem) {
				h := w.Header()
				h.Set("Access-Control-Allow-Origin", origem)
				h.Set("Access-Control-Allow-Credentials", "true")
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				h.Set("Access-Control-Allow-Headers", "Content-Type, Idempotency-Key")
				h.Set("Access-Control-Max-Age", "600")
			}
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

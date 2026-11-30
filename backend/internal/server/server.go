package server

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"rota-50/backend/internal/admin"
	"rota-50/backend/internal/auth"
	"rota-50/backend/internal/clientes"
	"rota-50/backend/internal/handler"
	"rota-50/backend/internal/middleware"
	"rota-50/backend/internal/uploads"
)

type Deps struct {
	Logger   *slog.Logger
	DB       handler.Pinger
	Catalogo handler.Catalogo
	Auth     *auth.Handler
	Admin    *admin.Handler
	Clientes *clientes.Handler
	Uploads  *uploads.Handler
	// origens que podem chamar a API pelo navegador (ver middleware.CORS)
	CORSOrigins []string
}

// New monta o roteador com todas as rotas e middlewares.
func New(d Deps) http.Handler {
	h := handler.New(d.DB, d.Catalogo)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(middleware.Recover(d.Logger))
	r.Use(middleware.Logger(d.Logger))
	r.Use(middleware.CORS(d.CORSOrigins))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		handler.Error(w, http.StatusNotFound, "rota não encontrada")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		handler.Error(w, http.StatusMethodNotAllowed, "método não permitido")
	})

	r.Get("/health", h.Health)
	r.Get("/ready", h.Ready)

	r.Route("/api/v1", func(r chi.Router) {
		// públicas
		r.Get("/ping", h.Ping)
		r.Get("/viagens", h.ListarViagens)
		r.Get("/viagens/{slug}", h.Viagem)
		r.Get("/contato", h.Contato)

		// área do cliente (login por link no e-mail)
		r.Route("/cliente", func(r chi.Router) {
			r.Use(auth.ExigirJSON)
			r.Use(middleware.NoStore)

			r.Post("/link", d.Clientes.PedirLink)
			r.Post("/verificar", d.Clientes.Verificar)
			r.Post("/logout", d.Clientes.Logout)

			r.Group(func(r chi.Router) {
				r.Use(d.Clientes.Exigir)
				r.Get("/me", d.Clientes.Me)
			})
		})

		// painel administrativo
		r.Route("/admin", func(r chi.Router) {
			r.Use(auth.ExigirJSON)
			r.Use(middleware.NoStore)

			r.Post("/login", d.Auth.Login)
			r.Post("/logout", d.Auth.Logout)

			r.Group(func(r chi.Router) {
				r.Use(d.Auth.Exigir)
				r.Get("/me", d.Auth.Me)
				r.Get("/categorias", d.Admin.Categorias)
				r.Get("/viagens", d.Admin.Viagens)
				r.Post("/viagens", d.Admin.CriarViagem)
				r.Get("/viagens/{id}", d.Admin.Viagem)
				r.Put("/viagens/{id}", d.Admin.AtualizarViagem)
				r.Post("/saidas", d.Admin.CriarSaida)
				r.Get("/saidas/{id}", d.Admin.Saida)
				r.Put("/saidas/{id}", d.Admin.AtualizarSaida)
				r.Get("/uploads", d.Uploads.Status)
				r.Post("/uploads", d.Uploads.Assinar)
			})
		})
	})

	return r
}

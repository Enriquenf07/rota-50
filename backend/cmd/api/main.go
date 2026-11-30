package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rota-50/backend/internal/admin"
	"rota-50/backend/internal/auth"
	"rota-50/backend/internal/catalogo"
	"rota-50/backend/internal/clientes"
	"rota-50/backend/internal/config"
	"rota-50/backend/internal/database"
	"rota-50/backend/internal/email"
	"rota-50/backend/internal/server"
	"rota-50/backend/internal/uploads"
)

func main() {
	cfg, err := config.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)

	if err != nil {
		logger.Error("configuração inválida", "err", err)
		os.Exit(1)
	}

	pool, err := database.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		logger.Error("falha ao conectar no Postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := database.Migrate(context.Background(), pool, logger); err != nil {
		logger.Error("falha nas migrações", "err", err)
		os.Exit(1)
	}

	var enviador email.Enviador
	switch {
	case cfg.ResendAPIKey != "":
		enviador = email.NewResend(cfg.ResendAPIKey, cfg.EmailFrom)
	case cfg.Producao():
		enviador = email.Indisponivel{}
		logger.Error("RESEND_API_KEY não definida: o login de clientes por e-mail está indisponível")
	default:
		enviador = email.Console{Logger: logger}
		logger.Warn("RESEND_API_KEY não definida: e-mails serão mostrados no log, não enviados")
	}

	if cfg.R2AccessKeyID == "" {
		logger.Warn("R2 não configurado: o painel aceita só o endereço (URL) das fotos")
	}
	logger.Info("origens liberadas no CORS", "origens", cfg.CORSOrigins)

	srv := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: server.New(server.Deps{
			Logger:   logger,
			DB:       pool,
			Catalogo: catalogo.NewStore(pool),
			Auth:     &auth.Handler{Sessoes: auth.NewStore(pool), Secure: cfg.Producao(), CrossSite: cfg.CookieCrossSite},
			Admin:    admin.NewHandler(admin.NewStore(pool)),
			Clientes: &clientes.Handler{
				Store:     clientes.NewStore(pool),
				Email:     enviador,
				SiteURL:   cfg.SiteURL,
				Secure:    cfg.Producao(),
				CrossSite: cfg.CookieCrossSite,
			},
			Uploads: uploads.NewHandler(uploads.Config{
				AccountID:       cfg.R2AccountID,
				AccessKeyID:     cfg.R2AccessKeyID,
				SecretAccessKey: cfg.R2SecretAccessKey,
				Bucket:          cfg.R2Bucket,
				PublicURL:       cfg.R2PublicURL,
				Endpoint:        cfg.R2Endpoint,
			}),
			CORSOrigins: cfg.CORSOrigins,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("servidor iniciado", "addr", srv.Addr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("falha no servidor", "err", err)
			os.Exit(1)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	logger.Info("encerrando servidor...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("erro no shutdown", "err", err)
		os.Exit(1)
	}
	logger.Info("servidor encerrado")
}

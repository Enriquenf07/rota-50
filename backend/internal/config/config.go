package config

import (
	"errors"
	"log/slog"
	"os"
	"strings"
)

type Config struct {
	Port        string
	Env         string
	LogLevel    slog.Level
	DatabaseURL string

	// Endereço público do site, usado nos links enviados por e-mail.
	SiteURL string
	// Resend (envio de e-mails). Sem a chave, em desenvolvimento os e-mails
	// aparecem no log em vez de serem enviados.
	ResendAPIKey string
	EmailFrom    string

	// Origens (sites) que podem chamar a API pelo navegador com cookies.
	// Padrão: só o SITE_URL. Ex.: "https://rota50.com.br,https://www.rota50.com.br"
	CORSOrigins []string
	// true quando o site e a API ficam em domínios DIFERENTES (ex.: site em
	// rota50.pages.dev e API em rota50-api.fly.dev). Aí o cookie de login
	// precisa de SameSite=None. Com rota50.com.br + api.rota50.com.br, deixe false.
	CookieCrossSite bool

	// Cloudflare R2 (fotos). Sem isso, o painel aceita só o endereço da imagem.
	R2AccountID       string
	R2AccessKeyID     string
	R2SecretAccessKey string
	R2Bucket          string
	R2PublicURL       string
	R2Endpoint        string // só para testes (ex.: MinIO local)
}

func (c Config) Producao() bool { return c.Env == "production" }

func Load() (Config, error) {
	cfg := Config{
		Port:         getEnv("PORT", "8080"),
		Env:          getEnv("APP_ENV", "development"),
		LogLevel:     parseLevel(getEnv("LOG_LEVEL", "info")),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		SiteURL:      strings.TrimRight(getEnv("SITE_URL", "http://localhost:5173"), "/"),
		ResendAPIKey: os.Getenv("RESEND_API_KEY"),
		EmailFrom:    getEnv("EMAIL_FROM", "Rota 50 Travel <onboarding@resend.dev>"),

		CookieCrossSite: os.Getenv("COOKIE_CROSS_SITE") == "true",

		R2AccountID:       os.Getenv("R2_ACCOUNT_ID"),
		R2AccessKeyID:     os.Getenv("R2_ACCESS_KEY_ID"),
		R2SecretAccessKey: os.Getenv("R2_SECRET_ACCESS_KEY"),
		R2Bucket:          os.Getenv("R2_BUCKET"),
		R2PublicURL:       strings.TrimRight(os.Getenv("R2_PUBLIC_URL"), "/"),
		R2Endpoint:        os.Getenv("R2_ENDPOINT"),
	}
	for _, o := range strings.Split(getEnv("CORS_ORIGINS", cfg.SiteURL), ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			cfg.CORSOrigins = append(cfg.CORSOrigins, o)
		}
	}
	if cfg.CookieCrossSite && !cfg.Producao() {
		return cfg, errors.New("COOKIE_CROSS_SITE=true exige HTTPS (APP_ENV=production)")
	}
	if cfg.Producao() && cfg.ResendAPIKey == "" {
		return cfg, errors.New("RESEND_API_KEY é obrigatória em produção (os clientes entram por link enviado por e-mail)")
	}
	if cfg.Producao() && !strings.HasPrefix(cfg.SiteURL, "https://") {
		return cfg, errors.New("SITE_URL deve ser o endereço https:// do site em produção")
	}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL não definida (copie .env.example para .env e cole a connection string do Neon)")
	}
	if strings.Contains(cfg.DatabaseURL, "ep-xxxx") || strings.Contains(cfg.DatabaseURL, "USUARIO:SENHA") {
		return cfg, errors.New("DATABASE_URL ainda está com o valor de exemplo: cole no .env a connection string real do Neon (Dashboard > Connect)")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func parseLevel(s string) slog.Level {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

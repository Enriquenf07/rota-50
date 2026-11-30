// Package email envia e-mails transacionais pelo Resend (https://resend.com).
package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

type Mensagem struct {
	Para    string
	Assunto string
	HTML    string
	Texto   string
}

type Enviador interface {
	Enviar(ctx context.Context, m Mensagem) error
}

// Resend envia pela API do Resend.
type Resend struct {
	APIKey  string
	De      string // ex.: "Rota 50 Travel <acesso@rota50.com.br>" (domínio verificado no Resend)
	BaseURL string // padrão https://api.resend.com (trocável nos testes)
	HTTP    *http.Client
}

func NewResend(apiKey, de string) *Resend {
	return &Resend{
		APIKey:  apiKey,
		De:      de,
		BaseURL: "https://api.resend.com",
		HTTP:    &http.Client{Timeout: 10 * time.Second},
	}
}

func (r *Resend) Enviar(ctx context.Context, m Mensagem) error {
	body, err := json.Marshal(map[string]any{
		"from":    r.De,
		"to":      []string{m.Para},
		"subject": m.Assunto,
		"html":    m.HTML,
		"text":    m.Texto,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.BaseURL+"/emails", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+r.APIKey)
	req.Header.Set("Content-Type", "application/json")

	res, err := r.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("resend: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		detalhe, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return fmt.Errorf("resend: status %d: %s", res.StatusCode, detalhe)
	}
	return nil
}

// Console só registra o e-mail no log. Usado em desenvolvimento, sem chave do Resend.
type Console struct {
	Logger *slog.Logger
}

func (c Console) Enviar(_ context.Context, m Mensagem) error {
	c.Logger.Warn("E-MAIL NÃO ENVIADO (sem RESEND_API_KEY) — conteúdo abaixo",
		"para", m.Para, "assunto", m.Assunto, "texto", m.Texto)
	return nil
}

// Indisponivel recusa todo envio. Usado em produção sem RESEND_API_KEY: o site
// funciona, só o login de clientes (que depende de e-mail) fica fora do ar.
// (Não usamos o Console em produção: ele escreveria links de acesso no log.)
type Indisponivel struct{}

func (Indisponivel) Enviar(context.Context, Mensagem) error {
	return fmt.Errorf("envio de e-mail não configurado (RESEND_API_KEY)")
}

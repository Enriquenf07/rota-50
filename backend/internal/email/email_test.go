package email

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Confere o formato da chamada à API do Resend (sem enviar e-mail de verdade).
func TestResendEnviar(t *testing.T) {
	var recebido map[string]any
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/emails" {
			t.Errorf("chamada inesperada: %s %s", r.Method, r.URL.Path)
		}
		auth = r.Header.Get("Authorization")
		json.NewDecoder(r.Body).Decode(&recebido)
		w.Write([]byte(`{"id":"abc"}`))
	}))
	defer srv.Close()

	r := NewResend("re_teste", "Rota 50 <acesso@rota50.com.br>")
	r.BaseURL = srv.URL
	err := r.Enviar(context.Background(), Mensagem{Para: "maria@exemplo.com", Assunto: "Oi", HTML: "<p>oi</p>", Texto: "oi"})
	if err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer re_teste" {
		t.Errorf("Authorization = %q", auth)
	}
	to, _ := recebido["to"].([]any)
	if recebido["from"] != "Rota 50 <acesso@rota50.com.br>" || len(to) != 1 || to[0] != "maria@exemplo.com" ||
		recebido["subject"] != "Oi" || recebido["html"] != "<p>oi</p>" || recebido["text"] != "oi" {
		t.Errorf("corpo inesperado: %v", recebido)
	}
}

func TestResendErro(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"message":"domain not verified"}`))
	}))
	defer srv.Close()

	r := NewResend("re_teste", "x@y.com")
	r.BaseURL = srv.URL
	err := r.Enviar(context.Background(), Mensagem{Para: "a@b.com"})
	if err == nil || !strings.Contains(err.Error(), "403") || !strings.Contains(err.Error(), "domain not verified") {
		t.Fatalf("esperava erro com status e motivo, veio: %v", err)
	}
}

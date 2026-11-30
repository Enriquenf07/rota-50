package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSCuringa(t *testing.T) {
	h := CORS([]string{"https://rota50.com.br", "https://*.rota-50.pages.dev"})(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	casos := map[string]bool{
		"https://rota50.com.br":               true,
		"https://abc123.rota-50.pages.dev":    true,
		"https://rota-50.pages.dev":           false, // curinga é só para subdomínios
		"http://abc123.rota-50.pages.dev":     false, // esquema diferente
		"https://evil.com/.rota-50.pages.dev": false,
		"https://x.evilrota-50.pages.dev":     false,
		"https://site-malicioso.com":          false,
	}
	for origem, esperado := range casos {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Origin", origem)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if got := w.Header().Get("Access-Control-Allow-Origin") == origem; got != esperado {
			t.Errorf("%s: liberada = %v, esperado %v", origem, got, esperado)
		}
	}
}

package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"rota-50/backend/internal/admin"
	"rota-50/backend/internal/auth"
	"rota-50/backend/internal/catalogo"
	"rota-50/backend/internal/clientes"
	"rota-50/backend/internal/email"
	"rota-50/backend/internal/uploads"
)

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

type fakeCatalogo struct{}

func (fakeCatalogo) ListarPublicadas(context.Context, int) ([]catalogo.ViagemResumo, error) {
	return []catalogo.ViagemResumo{}, nil
}
func (fakeCatalogo) Contato(context.Context) (catalogo.Contato, error) {
	return catalogo.Contato{}, nil
}
func (fakeCatalogo) Viagem(_ context.Context, slug string) (catalogo.ViagemDetalhe, error) {
	if slug != "japao-outono" {
		return catalogo.ViagemDetalhe{}, catalogo.ErrNaoEncontrada
	}
	return catalogo.ViagemDetalhe{Slug: slug, Titulo: "Japão no Outono"}, nil
}

// fakeSessoes aceita admin@rota50.com / senha-correta e o token "tok".
type fakeSessoes struct{}

var usuarioTeste = auth.Usuario{ID: "u1", Nome: "Admin", Email: "admin@rota50.com"}

func (fakeSessoes) Login(_ context.Context, email, senha, _, _ string) (string, auth.Usuario, error) {
	if email == "bloqueado@rota50.com" {
		return "", auth.Usuario{}, auth.ErrBloqueado
	}
	if email == usuarioTeste.Email && senha == "senha-correta" {
		return "tok", usuarioTeste, nil
	}
	return "", auth.Usuario{}, auth.ErrCredenciais
}
func (fakeSessoes) Usuario(_ context.Context, token string) (auth.Usuario, error) {
	if token == "tok" {
		return usuarioTeste, nil
	}
	return auth.Usuario{}, auth.ErrSemSessao
}
func (fakeSessoes) Logout(context.Context, string) error { return nil }

type fakeCadastros struct {
	ultimaViagem admin.NovaViagem
	ultimaSaida  admin.NovaSaida
	usuario      string
}

func (f *fakeCadastros) Categorias(context.Context) ([]admin.Categoria, error) {
	return []admin.Categoria{{ID: "c1", Nome: "Cultura"}}, nil
}
func (f *fakeCadastros) Viagens(context.Context) ([]admin.ViagemOpcao, error) {
	return []admin.ViagemOpcao{}, nil
}
func (f *fakeCadastros) CriarViagem(_ context.Context, uid string, v admin.NovaViagem) (string, error) {
	if v.Slug == "ja-existe" {
		return "", admin.ErrSlugEmUso
	}
	f.usuario, f.ultimaViagem = uid, v
	return "v1", nil
}
func (f *fakeCadastros) CriarSaida(_ context.Context, uid string, n admin.NovaSaida) (string, error) {
	f.usuario, f.ultimaSaida = uid, n
	return "s1", nil
}
func (f *fakeCadastros) Viagem(_ context.Context, id string) (admin.ViagemCompleta, error) {
	if id != "v1" {
		return admin.ViagemCompleta{}, admin.ErrViagemInexistente
	}
	return admin.ViagemCompleta{ID: "v1", NovaViagem: admin.NovaViagem{Titulo: "Japão", Slug: "japao", Pais: "Japão"}}, nil
}
func (f *fakeCadastros) AtualizarViagem(_ context.Context, uid, id string, v admin.NovaViagem) error {
	if id != "v1" {
		return admin.ErrViagemInexistente
	}
	f.usuario, f.ultimaViagem = uid, v
	return nil
}

// s1: saída antiga (ida 2026-10-01, já passou) com 8 vagas ocupadas
func (f *fakeCadastros) Saida(_ context.Context, id string) (admin.SaidaCompleta, error) {
	if id != "s1" {
		return admin.SaidaCompleta{}, admin.ErrSaidaInexistente
	}
	return admin.SaidaCompleta{
		ID: "s1", VagasOcupadas: 8,
		NovaSaida: admin.NovaSaida{ViagemID: "v1", DataIda: "2026-10-01", DataVolta: "2026-10-10"},
	}, nil
}
func (f *fakeCadastros) AtualizarSaida(_ context.Context, uid, id string, n admin.NovaSaida) error {
	f.usuario, f.ultimaSaida = uid, n
	return nil
}

// fakeAcessos: token "link-ok" é de quem já é cliente; "link-novo" é primeiro acesso
type fakeAcessos struct{ pedidos []string }

func (f *fakeAcessos) CriarLink(_ context.Context, e, _ string) (string, error) {
	if e == "spam@exemplo.com" {
		return "", clientes.ErrMuitosPedidos
	}
	f.pedidos = append(f.pedidos, e)
	return "tok/com+caracteres", nil
}
func (f *fakeAcessos) Verificar(_ context.Context, token, nome, _, _ string) (string, clientes.Cliente, error) {
	switch {
	case token == "link-ok":
		return "sess", clientes.Cliente{ID: "c1", Nome: "Maria", Email: "maria@exemplo.com"}, nil
	case token == "link-novo" && nome == "":
		return "", clientes.Cliente{}, clientes.ErrPrecisaNome
	case token == "link-novo":
		return "sess", clientes.Cliente{ID: "c2", Nome: nome, Email: "novo@exemplo.com"}, nil
	}
	return "", clientes.Cliente{}, clientes.ErrLinkInvalido
}
func (f *fakeAcessos) Cliente(_ context.Context, s string) (clientes.Cliente, error) {
	if s == "sess" {
		return clientes.Cliente{ID: "c1", Nome: "Maria", Email: "maria@exemplo.com"}, nil
	}
	return clientes.Cliente{}, clientes.ErrSemSessao
}
func (f *fakeAcessos) Logout(context.Context, string) error { return nil }

type fakeEmail struct{ enviados []email.Mensagem }

func (f *fakeEmail) Enviar(_ context.Context, m email.Mensagem) error {
	f.enviados = append(f.enviados, m)
	return nil
}

type fakeAssinador struct{ chave, tipo string }

func (f *fakeAssinador) Assinar(_ context.Context, chave, tipo string, _ int64) (string, map[string]string, error) {
	f.chave, f.tipo = chave, tipo
	return "https://conta.r2.cloudflarestorage.com/fotos/" + chave + "?X-Amz-Signature=abc",
		map[string]string{"Content-Type": tipo}, nil
}

var assinador *fakeAssinador

func newTestServer(db fakeDB) http.Handler {
	h, _ := newTestServerCom(db)
	return h
}

var ultimoEmail *fakeEmail

func newTestServerCom(db fakeDB) (http.Handler, *fakeCadastros) {
	cad := &fakeCadastros{}
	ultimoEmail = &fakeEmail{}
	assinador = &fakeAssinador{}
	up := uploads.NewHandler(uploads.Config{PublicURL: "https://img.rota50.com.br/"})
	up.Assinador = assinador
	adm := admin.NewHandler(cad)
	adm.Agora = func() time.Time { return time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC) }
	return New(Deps{
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		DB:          db,
		Catalogo:    fakeCatalogo{},
		Auth:        &auth.Handler{Sessoes: fakeSessoes{}},
		Admin:       adm,
		Clientes:    &clientes.Handler{Store: &fakeAcessos{}, Email: ultimoEmail, SiteURL: "https://rota50.com.br"},
		Uploads:     up,
		CORSOrigins: []string{"https://rota50.com.br"},
	}), cad
}

func req(h http.Handler, method, path, body string, cookie bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if cookie {
		r.AddCookie(&http.Cookie{Name: auth.CookieNome, Value: "tok"})
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestRoutes(t *testing.T) {
	h := newTestServer(fakeDB{})

	tests := []struct {
		method, path string
		want         int
	}{
		{"GET", "/health", http.StatusOK},
		{"GET", "/ready", http.StatusOK},
		{"GET", "/api/v1/ping", http.StatusOK},
		{"GET", "/api/v1/viagens", http.StatusOK},
		{"GET", "/api/v1/contato", http.StatusOK},
		{"GET", "/api/v1/viagens/japao-outono", http.StatusOK},
		{"GET", "/api/v1/viagens/nao-existe", http.StatusNotFound},
		{"POST", "/health", http.StatusMethodNotAllowed},
		{"GET", "/nao-existe", http.StatusNotFound},
	}

	for _, tt := range tests {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
		if rec.Code != tt.want {
			t.Errorf("%s %s: status = %d, esperado %d", tt.method, tt.path, rec.Code, tt.want)
		}
	}
}

func TestPanicVira500(t *testing.T) {
	r := newTestServer(fakeDB{}).(*chi.Mux)
	r.Get("/boom", func(http.ResponseWriter, *http.Request) { panic("boom") })

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/boom", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, esperado 500", rec.Code)
	}
}

func TestDBDown(t *testing.T) {
	h := newTestServer(fakeDB{err: errors.New("conexão recusada")})

	if rec := req(h, "GET", "/health", "", false); rec.Code != http.StatusOK {
		t.Fatalf("/health status = %d, esperado 200", rec.Code)
	}
	if rec := req(h, "GET", "/ready", "", false); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("/ready status = %d, esperado 503", rec.Code)
	}
}

func TestLogin(t *testing.T) {
	h := newTestServer(fakeDB{})

	// senha errada
	rec := req(h, "POST", "/api/v1/admin/login", `{"email":"admin@rota50.com","senha":"errada"}`, false)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("senha errada: status = %d, esperado 401", rec.Code)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Fatal("senha errada não deveria criar cookie")
	}

	// bloqueado
	rec = req(h, "POST", "/api/v1/admin/login", `{"email":"bloqueado@rota50.com","senha":"x"}`, false)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("bloqueado: status = %d, esperado 429", rec.Code)
	}

	// certo
	rec = req(h, "POST", "/api/v1/admin/login", `{"email":"admin@rota50.com","senha":"senha-correta"}`, false)
	if rec.Code != http.StatusOK {
		t.Fatalf("login: status = %d, esperado 200", rec.Code)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != auth.CookieNome || cookies[0].Value != "tok" {
		t.Fatalf("cookie inesperado: %+v", cookies)
	}
	c := cookies[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/api/v1/admin" {
		t.Fatalf("cookie sem as proteções esperadas: %+v", c)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("respostas do admin deveriam ter Cache-Control: no-store")
	}
}

func TestLoginExigeJSON(t *testing.T) {
	h := newTestServer(fakeDB{})
	r := httptest.NewRequest("POST", "/api/v1/admin/login", strings.NewReader("email=a&senha=b"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("form HTML: status = %d, esperado 415", rec.Code)
	}
}

func TestRotasProtegidas(t *testing.T) {
	h := newTestServer(fakeDB{})

	for _, rt := range []struct{ method, path string }{
		{"GET", "/api/v1/admin/me"},
		{"GET", "/api/v1/admin/categorias"},
		{"GET", "/api/v1/admin/viagens"},
		{"POST", "/api/v1/admin/viagens"},
		{"POST", "/api/v1/admin/saidas"},
		{"GET", "/api/v1/admin/viagens/v1"},
		{"PUT", "/api/v1/admin/viagens/v1"},
		{"GET", "/api/v1/admin/saidas/s1"},
		{"PUT", "/api/v1/admin/saidas/s1"},
	} {
		body := ""
		if rt.method == "POST" || rt.method == "PUT" {
			body = "{}"
		}
		if rec := req(h, rt.method, rt.path, body, false); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sem login: status = %d, esperado 401", rt.method, rt.path, rec.Code)
		}
	}

	if rec := req(h, "GET", "/api/v1/admin/me", "", true); rec.Code != http.StatusOK {
		t.Fatalf("/me com login: status = %d, esperado 200", rec.Code)
	}
}

func TestCriarViagem(t *testing.T) {
	h, cad := newTestServerCom(fakeDB{})

	// inválida
	rec := req(h, "POST", "/api/v1/admin/viagens", `{"titulo":"","slug":"Japão Outono"}`, true)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("inválida: status = %d, esperado 422", rec.Code)
	}
	for _, campo := range []string{`"titulo"`, `"slug"`, `"pais"`} {
		if !strings.Contains(rec.Body.String(), campo) {
			t.Errorf("esperava erro no campo %s: %s", campo, rec.Body.String())
		}
	}

	// slug duplicado
	rec = req(h, "POST", "/api/v1/admin/viagens", `{"titulo":"X","slug":"ja-existe","pais":"Japão"}`, true)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "slug") {
		t.Fatalf("slug duplicado: status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// válida
	rec = req(h, "POST", "/api/v1/admin/viagens", `{
		"titulo":" Japão no Outono ","slug":"japao-outono","pais":"Japão",
		"incluso":["Hotel", "  ", "Guia"],
		"roteiro":[{"dia":1,"titulo":"Chegada"},{"dia":2,"titulo":"","descricao":""}]
	}`, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("válida: status = %d, body = %s", rec.Code, rec.Body.String())
	}
	v := cad.ultimaViagem
	if cad.usuario != usuarioTeste.ID {
		t.Errorf("criado_por = %q, esperado %q", cad.usuario, usuarioTeste.ID)
	}
	if v.Titulo != "Japão no Outono" || v.Status != "rascunho" || len(v.Incluso) != 2 || len(v.Roteiro) != 1 {
		t.Errorf("normalização inesperada: %+v", v)
	}
}

func TestCriarSaida(t *testing.T) {
	h, cad := newTestServerCom(fakeDB{})

	casos := []struct {
		nome, body, campo string
	}{
		{"ida no passado", `{"viagem_id":"v1","data_ida":"2026-11-01","data_volta":"2026-11-10","preco_centavos":100,"vagas_total":10,"permite_integral":true}`, "data_ida"},
		{"volta antes da ida", `{"viagem_id":"v1","data_ida":"2027-04-10","data_volta":"2027-04-01","preco_centavos":100,"vagas_total":10,"permite_integral":true}`, "data_volta"},
		{"sem forma de pagamento", `{"viagem_id":"v1","data_ida":"2027-04-10","data_volta":"2027-04-20","preco_centavos":100,"vagas_total":10}`, "pagamento"},
		{"sinal sem percentual", `{"viagem_id":"v1","data_ida":"2027-04-10","data_volta":"2027-04-20","preco_centavos":100,"vagas_total":10,"permite_sinal":true,"prazo_saldo_dias":30}`, "sinal_percentual"},
	}
	for _, c := range casos {
		rec := req(h, "POST", "/api/v1/admin/saidas", c.body, true)
		if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), c.campo) {
			t.Errorf("%s: status = %d, body = %s", c.nome, rec.Code, rec.Body.String())
		}
	}

	rec := req(h, "POST", "/api/v1/admin/saidas", `{"viagem_id":"v1","data_ida":"2027-04-10","data_volta":"2027-04-24",
		"preco_centavos":2490000,"vagas_total":12,"permite_integral":true,"permite_sinal":true,
		"sinal_percentual":30,"prazo_saldo_dias":45,"parcelas_max":10}`, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("válida: status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if cad.ultimaSaida.Status != "aberta" || *cad.ultimaSaida.SinalPercentual != 30 {
		t.Errorf("saída gravada inesperada: %+v", cad.ultimaSaida)
	}
}

func TestEditarViagem(t *testing.T) {
	h, cad := newTestServerCom(fakeDB{})

	if rec := req(h, "GET", "/api/v1/admin/viagens/v1", "", true); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `"slug":"japao"`) {
		t.Fatalf("GET viagem: status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := req(h, "GET", "/api/v1/admin/viagens/nao-existe", "", true); rec.Code != http.StatusNotFound {
		t.Fatalf("GET viagem inexistente: status = %d, esperado 404", rec.Code)
	}

	rec := req(h, "PUT", "/api/v1/admin/viagens/v1", `{"titulo":"Japão no Inverno","slug":"japao-inverno","pais":"Japão","status":"publicada"}`, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT viagem: status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if cad.ultimaViagem.Titulo != "Japão no Inverno" || cad.usuario != usuarioTeste.ID {
		t.Errorf("atualização inesperada: %+v", cad.ultimaViagem)
	}

	if rec := req(h, "PUT", "/api/v1/admin/viagens/v1", `{"titulo":"","slug":"x","pais":"y"}`, true); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("PUT inválido: status = %d, esperado 422", rec.Code)
	}
	if rec := req(h, "PUT", "/api/v1/admin/viagens/v9", `{"titulo":"a","slug":"a","pais":"b"}`, true); rec.Code != http.StatusNotFound {
		t.Fatalf("PUT inexistente: status = %d, esperado 404", rec.Code)
	}
}

func TestEditarSaida(t *testing.T) {
	h, cad := newTestServerCom(fakeDB{})
	base := `"data_volta":"2026-10-10","preco_centavos":100,"permite_integral":true`

	if rec := req(h, "GET", "/api/v1/admin/saidas/s1", "", true); rec.Code != http.StatusOK {
		t.Fatalf("GET saída: status = %d", rec.Code)
	}
	if rec := req(h, "GET", "/api/v1/admin/saidas/x", "", true); rec.Code != http.StatusNotFound {
		t.Fatalf("GET saída inexistente: status = %d, esperado 404", rec.Code)
	}

	// data de ida antiga, sem mudar: pode salvar (ex.: corrigir o preço de uma viagem passada)
	rec := req(h, "PUT", "/api/v1/admin/saidas/s1", `{"viagem_id":"OUTRA","data_ida":"2026-10-01",`+base+`,"vagas_total":10}`, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("ida antiga inalterada: status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if cad.ultimaSaida.ViagemID != "v1" {
		t.Errorf("a viagem da saída não deveria mudar: %q", cad.ultimaSaida.ViagemID)
	}

	// mudar a ida para outra data no passado: não pode
	rec = req(h, "PUT", "/api/v1/admin/saidas/s1", `{"data_ida":"2026-09-01",`+base+`,"vagas_total":10}`, true)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "data_ida") {
		t.Fatalf("ida nova no passado: status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// menos vagas do que as já reservadas (8)
	rec = req(h, "PUT", "/api/v1/admin/saidas/s1", `{"data_ida":"2026-10-01",`+base+`,"vagas_total":5}`, true)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "8 vagas") {
		t.Fatalf("vagas abaixo das ocupadas: status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestLinkCliente(t *testing.T) {
	h := newTestServer(fakeDB{})

	if rec := req(h, "POST", "/api/v1/cliente/link", `{"email":"sem-arroba"}`, false); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("e-mail inválido: status = %d, esperado 422", rec.Code)
	}
	if rec := req(h, "POST", "/api/v1/cliente/link", `{"email":"spam@exemplo.com"}`, false); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("muitos pedidos: status = %d, esperado 429", rec.Code)
	}

	rec := req(h, "POST", "/api/v1/cliente/link", `{"email":"  Maria@Exemplo.com "}`, false)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("pedir link: status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if len(ultimoEmail.enviados) != 1 {
		t.Fatalf("esperava 1 e-mail, foram %d", len(ultimoEmail.enviados))
	}
	m := ultimoEmail.enviados[0]
	if m.Para != "maria@exemplo.com" {
		t.Errorf("e-mail não normalizado: %q", m.Para)
	}
	// token com caracteres especiais precisa ir escapado no link
	link := "https://rota50.com.br/entrar/verificar?token=tok%2Fcom%2Bcaracteres"
	if !strings.Contains(m.Texto, link) || !strings.Contains(m.HTML, link) {
		t.Errorf("link ausente ou mal formado no e-mail:\n%s", m.Texto)
	}
}

func TestVerificarCliente(t *testing.T) {
	h := newTestServer(fakeDB{})

	rec := req(h, "POST", "/api/v1/cliente/verificar", `{"token":"vencido"}`, false)
	if rec.Code != http.StatusGone {
		t.Fatalf("link inválido: status = %d, esperado 410", rec.Code)
	}

	// primeiro acesso sem nome: pede o nome
	rec = req(h, "POST", "/api/v1/cliente/verificar", `{"token":"link-novo"}`, false)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), `"precisa_nome":true`) {
		t.Fatalf("sem nome: status = %d, body = %s", rec.Code, rec.Body.String())
	}
	// nome curto demais
	rec = req(h, "POST", "/api/v1/cliente/verificar", `{"token":"link-novo","nome":"A"}`, false)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), `"nome"`) {
		t.Fatalf("nome curto: status = %d, body = %s", rec.Code, rec.Body.String())
	}
	// com nome: cria e entra (espaços extras são limpos)
	rec = req(h, "POST", "/api/v1/cliente/verificar", `{"token":"link-novo","nome":"  Ana   Lima "}`, false)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"nome":"Ana Lima"`) {
		t.Fatalf("com nome: status = %d, body = %s", rec.Code, rec.Body.String())
	}
	c := rec.Result().Cookies()
	if len(c) != 1 || c[0].Name != clientes.CookieNome || !c[0].HttpOnly || c[0].Path != "/api/v1/cliente" {
		t.Fatalf("cookie inesperado: %+v", c)
	}

	// cookie de cliente não abre o painel, e vice-versa
	r := httptest.NewRequest("GET", "/api/v1/admin/me", nil)
	r.AddCookie(&http.Cookie{Name: clientes.CookieNome, Value: "sess"})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("cookie de cliente no painel: status = %d, esperado 401", w.Code)
	}
	r = httptest.NewRequest("GET", "/api/v1/cliente/me", nil)
	r.AddCookie(&http.Cookie{Name: auth.CookieNome, Value: "tok"})
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("cookie de admin na área do cliente: status = %d, esperado 401", w.Code)
	}

	r = httptest.NewRequest("GET", "/api/v1/cliente/me", nil)
	r.AddCookie(&http.Cookie{Name: clientes.CookieNome, Value: "sess"})
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Maria") {
		t.Fatalf("/cliente/me: status = %d, body = %s", w.Code, w.Body.String())
	}
}

func TestCORS(t *testing.T) {
	h := newTestServer(fakeDB{})

	preflight := func(origem string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("OPTIONS", "/api/v1/admin/login", nil)
		r.Header.Set("Origin", origem)
		r.Header.Set("Access-Control-Request-Method", "POST")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	w := preflight("https://rota50.com.br")
	if w.Code != http.StatusNoContent ||
		w.Header().Get("Access-Control-Allow-Origin") != "https://rota50.com.br" ||
		w.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("origem permitida: status = %d, headers = %v", w.Code, w.Header())
	}

	w = preflight("https://site-malicioso.com")
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("origem desconhecida não deveria ser liberada: %v", w.Header())
	}
	if strings.Contains(w.Header().Get("Access-Control-Allow-Origin"), "*") {
		t.Fatal("nunca usar * com cookies")
	}
}

func TestUploads(t *testing.T) {
	h := newTestServer(fakeDB{})

	if rec := req(h, "POST", "/api/v1/admin/uploads", `{"content_type":"image/jpeg","tamanho":1000}`, false); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem login: status = %d, esperado 401", rec.Code)
	}
	if rec := req(h, "POST", "/api/v1/admin/uploads", `{"content_type":"application/pdf","tamanho":1000}`, true); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("pdf: status = %d, esperado 422", rec.Code)
	}
	if rec := req(h, "POST", "/api/v1/admin/uploads", `{"content_type":"image/jpeg","tamanho":20000000}`, true); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("20 MB: status = %d, esperado 422", rec.Code)
	}

	rec := req(h, "POST", "/api/v1/admin/uploads", `{"content_type":"image/webp","tamanho":300000}`, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("válido: status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.HasPrefix(assinador.chave, "viagens/") || !strings.HasSuffix(assinador.chave, ".webp") || assinador.tipo != "image/webp" {
		t.Errorf("chave/tipo inesperados: %q %q", assinador.chave, assinador.tipo)
	}
	if !strings.Contains(rec.Body.String(), `"public_url":"https://img.rota50.com.br/`+assinador.chave+`"`) {
		t.Errorf("URL pública inesperada: %s", rec.Body.String())
	}

	// sem R2 configurado: 503 e o painel cai para o campo de URL
	semR2 := uploads.NewHandler(uploads.Config{})
	w := httptest.NewRecorder()
	semR2.Assinar(w, httptest.NewRequest("POST", "/", strings.NewReader(`{}`)))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("sem R2: status = %d, esperado 503", w.Code)
	}
}

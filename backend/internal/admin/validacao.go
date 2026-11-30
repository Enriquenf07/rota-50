// Package admin tem os cadastros do painel (viagens e saídas).
package admin

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Erros de validação: campo -> mensagem, para o formulário mostrar ao lado de cada campo.
type Erros map[string]string

var reSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type DiaRoteiro struct {
	Dia       int    `json:"dia"`
	Titulo    string `json:"titulo"`
	Descricao string `json:"descricao"`
}

type NovaViagem struct {
	Titulo        string       `json:"titulo"`
	Slug          string       `json:"slug"`
	Pais          string       `json:"pais"`
	Regiao        string       `json:"regiao"`
	CategoriaID   string       `json:"categoria_id"`
	CategoriaNova string       `json:"categoria_nova"`
	Descricao     string       `json:"descricao"`
	Hospedagem    string       `json:"hospedagem"`
	Transporte    string       `json:"transporte"`
	Incluso       []string     `json:"incluso"`
	NaoIncluso    []string     `json:"nao_incluso"`
	Roteiro       []DiaRoteiro `json:"roteiro"`
	CapaURL       string       `json:"capa_url"`
	CapaAlt       string       `json:"capa_alt"`
	Status        string       `json:"status"`
}

func limparLista(itens []string) []string {
	out := []string{}
	for _, i := range itens {
		if i = strings.TrimSpace(i); i != "" {
			out = append(out, i)
		}
	}
	return out
}

// Normalizar tira espaços e itens vazios antes de validar e gravar.
func (v *NovaViagem) Normalizar() {
	for _, p := range []*string{&v.Titulo, &v.Slug, &v.Pais, &v.Regiao, &v.CategoriaID,
		&v.CategoriaNova, &v.Descricao, &v.Hospedagem, &v.Transporte, &v.CapaURL, &v.CapaAlt, &v.Status} {
		*p = strings.TrimSpace(*p)
	}
	v.Slug = strings.ToLower(v.Slug)
	v.Incluso = limparLista(v.Incluso)
	v.NaoIncluso = limparLista(v.NaoIncluso)

	dias := []DiaRoteiro{}
	for _, d := range v.Roteiro {
		d.Titulo = strings.TrimSpace(d.Titulo)
		d.Descricao = strings.TrimSpace(d.Descricao)
		if d.Titulo == "" && d.Descricao == "" {
			continue
		}
		dias = append(dias, d)
	}
	v.Roteiro = dias
	if v.Status == "" {
		v.Status = "rascunho"
	}
}

func (v *NovaViagem) Validar() Erros {
	e := Erros{}
	if v.Titulo == "" {
		e["titulo"] = "Informe o título da viagem."
	}
	switch {
	case v.Slug == "":
		e["slug"] = "Informe o endereço da página."
	case !reSlug.MatchString(v.Slug):
		e["slug"] = "Use só letras minúsculas sem acento, números e hífens (ex.: japao-outono)."
	}
	if v.Pais == "" {
		e["pais"] = "Informe o país."
	}
	if v.Status != "rascunho" && v.Status != "publicada" {
		e["status"] = "Status inválido."
	}
	if v.CategoriaID != "" && v.CategoriaNova != "" {
		e["categoria"] = "Escolha uma categoria existente ou crie uma nova, não as duas."
	}
	if v.CapaURL != "" && !strings.HasPrefix(v.CapaURL, "https://") {
		e["capa_url"] = "O endereço da foto deve começar com https://"
	}
	if v.CapaURL != "" && v.CapaAlt == "" {
		e["capa_alt"] = "Descreva a foto (importante para acessibilidade)."
	}
	vistos := map[int]bool{}
	for _, d := range v.Roteiro {
		if d.Dia < 1 {
			e["roteiro"] = "Os dias do roteiro devem começar em 1."
			break
		}
		if vistos[d.Dia] {
			e["roteiro"] = "Há dias repetidos no roteiro."
			break
		}
		vistos[d.Dia] = true
		if d.Titulo == "" {
			e["roteiro"] = "Todo dia do roteiro precisa de um título (dia " + strconv.Itoa(d.Dia) + ")."
			break
		}
	}
	return e
}

type NovaSaida struct {
	ViagemID        string `json:"viagem_id"`
	DataIda         string `json:"data_ida"`
	DataVolta       string `json:"data_volta"`
	PrecoCentavos   int64  `json:"preco_centavos"`
	VagasTotal      int    `json:"vagas_total"`
	PermiteIntegral bool   `json:"permite_integral"`
	PermiteSinal    bool   `json:"permite_sinal"`
	SinalPercentual *int   `json:"sinal_percentual"`
	PrazoSaldoDias  *int   `json:"prazo_saldo_dias"`
	ParcelasMax     int    `json:"parcelas_max"`
	Status          string `json:"status"`
}

func (s *NovaSaida) Normalizar() {
	s.ViagemID = strings.TrimSpace(s.ViagemID)
	s.Status = strings.TrimSpace(s.Status)
	if s.Status == "" {
		s.Status = "aberta"
	}
	if s.ParcelasMax == 0 {
		s.ParcelasMax = 1
	}
	if !s.PermiteSinal {
		s.SinalPercentual = nil
		s.PrazoSaldoDias = nil
	}
}

// Validar confere a saída. idaAtual é a data de ida já gravada (na edição):
// se ela não mudou, a saída pode continuar com data passada (ex.: corrigir uma
// viagem que já aconteceu); só datas novas precisam ser no futuro.
func (s *NovaSaida) Validar(hoje time.Time, idaAtual string) Erros {
	e := Erros{}
	if s.ViagemID == "" {
		e["viagem_id"] = "Escolha a viagem."
	}

	ida, errIda := time.Parse(time.DateOnly, s.DataIda)
	volta, errVolta := time.Parse(time.DateOnly, s.DataVolta)
	if errIda != nil {
		e["data_ida"] = "Informe a data de ida."
	} else if s.DataIda != idaAtual && !ida.After(hoje) {
		e["data_ida"] = "A data de ida precisa ser no futuro."
	}
	if errVolta != nil {
		e["data_volta"] = "Informe a data de volta."
	} else if errIda == nil && volta.Before(ida) {
		e["data_volta"] = "A volta não pode ser antes da ida."
	}

	if s.PrecoCentavos <= 0 {
		e["preco_centavos"] = "Informe o preço por pessoa."
	}
	if s.VagasTotal < 1 {
		e["vagas_total"] = "Informe quantas vagas a saída terá."
	}
	if !s.PermiteIntegral && !s.PermiteSinal {
		e["pagamento"] = "Permita pelo menos uma forma de pagamento."
	}
	if s.PermiteSinal {
		if s.SinalPercentual == nil || *s.SinalPercentual < 1 || *s.SinalPercentual > 99 {
			e["sinal_percentual"] = "O sinal deve ser entre 1% e 99%."
		}
		if s.PrazoSaldoDias == nil || *s.PrazoSaldoDias < 0 {
			e["prazo_saldo_dias"] = "Informe com quantos dias de antecedência o saldo vence."
		}
	}
	if s.ParcelasMax < 1 || s.ParcelasMax > 24 {
		e["parcelas_max"] = "Parcelas entre 1 e 24."
	}
	switch s.Status {
	case "aberta", "esgotada", "encerrada":
	default:
		e["status"] = "Status inválido."
	}
	return e
}

// Package catalogo faz as consultas públicas do site: viagens publicadas e
// dados de contato da agência.
package catalogo

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNaoEncontrada = errors.New("viagem não encontrada")

type Saida struct {
	DataIda        string `json:"data_ida"`
	DataVolta      string `json:"data_volta"`
	PrecoCentavos  int64  `json:"preco_centavos"`
	VagasRestantes int    `json:"vagas_restantes"`
}

type ViagemResumo struct {
	Slug         string  `json:"slug"`
	Titulo       string  `json:"titulo"`
	Pais         string  `json:"pais"`
	Regiao       *string `json:"regiao"`
	Categoria    *string `json:"categoria"`
	CapaURL      *string `json:"capa_url"`
	CapaAlt      *string `json:"capa_alt"`
	ProximaSaida *Saida  `json:"proxima_saida"`
	// menor preço entre as saídas abertas (para o "a partir de")
	PrecoMinCentavos *int64 `json:"preco_min_centavos"`
	// meses ("2027-04") com saída aberta — usado pelo filtro por mês
	MesesSaida []string `json:"meses_saida"`
}

type SaidaPublica struct {
	ID              string `json:"id"`
	DataIda         string `json:"data_ida"`
	DataVolta       string `json:"data_volta"`
	PrecoCentavos   int64  `json:"preco_centavos"`
	VagasRestantes  int    `json:"vagas_restantes"`
	PermiteIntegral bool   `json:"permite_integral"`
	PermiteSinal    bool   `json:"permite_sinal"`
	SinalPercentual *int   `json:"sinal_percentual"`
	PrazoSaldoDias  *int   `json:"prazo_saldo_dias"`
	ParcelasMax     int    `json:"parcelas_max"`
	Status          string `json:"status"` // aberta | esgotada
}

type DiaRoteiro struct {
	Dia       int     `json:"dia"`
	Titulo    string  `json:"titulo"`
	Descricao *string `json:"descricao"`
}

type ViagemDetalhe struct {
	Slug       string         `json:"slug"`
	Titulo     string         `json:"titulo"`
	Pais       string         `json:"pais"`
	Regiao     *string        `json:"regiao"`
	Categoria  *string        `json:"categoria"`
	Descricao  *string        `json:"descricao"`
	Hospedagem *string        `json:"hospedagem"`
	Transporte *string        `json:"transporte"`
	Incluso    []string       `json:"incluso"`
	NaoIncluso []string       `json:"nao_incluso"`
	CapaURL    *string        `json:"capa_url"`
	CapaAlt    *string        `json:"capa_alt"`
	Roteiro    []DiaRoteiro   `json:"roteiro"`
	Saidas     []SaidaPublica `json:"saidas"`
}

type Contato struct {
	Whatsapp     *string `json:"whatsapp"`
	EmailContato *string `json:"email_contato"`
	Instagram    *string `json:"instagram"`
}

type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

// ListarPublicadas devolve as viagens publicadas, com a foto de capa, a
// próxima saída aberta, o menor preço e os meses com saída.
// Viagens com saída mais próxima vêm primeiro.
func (s *Store) ListarPublicadas(ctx context.Context, limite int) ([]ViagemResumo, error) {
	rows, err := s.db.Query(ctx, `
		SELECT v.slug, v.titulo, v.pais, v.regiao, c.nome, m.url, m.alt,
		       ps.data_ida, ps.data_volta, ps.preco_centavos,
		       ps.vagas_total - ps.vagas_ocupadas,
		       ag.preco_min, coalesce(ag.meses, '{}')
		FROM viagens v
		LEFT JOIN categorias c    ON c.id = v.categoria_id
		LEFT JOIN viagem_fotos vf ON vf.viagem_id = v.id AND vf.capa
		LEFT JOIN midias m        ON m.id = vf.midia_id
		LEFT JOIN LATERAL (
			SELECT * FROM saidas s
			WHERE s.viagem_id = v.id AND s.status = 'aberta' AND s.data_ida > current_date
			ORDER BY s.data_ida
			LIMIT 1
		) ps ON true
		LEFT JOIN LATERAL (
			SELECT min(s.preco_centavos) AS preco_min,
			       array_agg(DISTINCT to_char(s.data_ida, 'YYYY-MM')) AS meses
			FROM saidas s
			WHERE s.viagem_id = v.id AND s.status = 'aberta' AND s.data_ida > current_date
		) ag ON true
		WHERE v.status = 'publicada'
		ORDER BY ps.data_ida NULLS LAST, v.titulo
		LIMIT $1`, limite)
	if err != nil {
		return nil, err
	}

	viagens := []ViagemResumo{}
	for rows.Next() {
		var v ViagemResumo
		var ida, volta *time.Time
		var preco *int64
		var vagas *int
		if err := rows.Scan(&v.Slug, &v.Titulo, &v.Pais, &v.Regiao, &v.Categoria,
			&v.CapaURL, &v.CapaAlt, &ida, &volta, &preco, &vagas,
			&v.PrecoMinCentavos, &v.MesesSaida); err != nil {
			rows.Close()
			return nil, err
		}
		if ida != nil {
			v.ProximaSaida = &Saida{
				DataIda:        ida.Format(time.DateOnly),
				DataVolta:      volta.Format(time.DateOnly),
				PrecoCentavos:  *preco,
				VagasRestantes: *vagas,
			}
		}
		viagens = append(viagens, v)
	}
	return viagens, rows.Err()
}

// Viagem devolve uma viagem publicada pelo endereço (slug), com roteiro e as
// saídas futuras abertas ou esgotadas.
func (s *Store) Viagem(ctx context.Context, slug string) (ViagemDetalhe, error) {
	v := ViagemDetalhe{Roteiro: []DiaRoteiro{}, Saidas: []SaidaPublica{}}
	var id string
	err := s.db.QueryRow(ctx, `
		SELECT v.id, v.slug, v.titulo, v.pais, v.regiao, c.nome, v.descricao, v.hospedagem,
		       v.transporte, v.incluso, v.nao_incluso, m.url, m.alt
		FROM viagens v
		LEFT JOIN categorias c    ON c.id = v.categoria_id
		LEFT JOIN viagem_fotos vf ON vf.viagem_id = v.id AND vf.capa
		LEFT JOIN midias m        ON m.id = vf.midia_id
		WHERE v.slug = $1 AND v.status = 'publicada'`, slug,
	).Scan(&id, &v.Slug, &v.Titulo, &v.Pais, &v.Regiao, &v.Categoria, &v.Descricao, &v.Hospedagem,
		&v.Transporte, &v.Incluso, &v.NaoIncluso, &v.CapaURL, &v.CapaAlt)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, ErrNaoEncontrada
	}
	if err != nil {
		return v, err
	}

	rows, err := s.db.Query(ctx,
		`SELECT dia, titulo, descricao FROM roteiro_dias WHERE viagem_id = $1 ORDER BY dia`, id)
	if err != nil {
		return v, err
	}
	v.Roteiro, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (DiaRoteiro, error) {
		var d DiaRoteiro
		return d, r.Scan(&d.Dia, &d.Titulo, &d.Descricao)
	})
	if err != nil {
		return v, err
	}

	rows, err = s.db.Query(ctx, `
		SELECT id, data_ida, data_volta, preco_centavos, vagas_total - vagas_ocupadas,
		       permite_integral, permite_sinal, sinal_percentual, prazo_saldo_dias, parcelas_max, status
		FROM saidas
		WHERE viagem_id = $1 AND status IN ('aberta', 'esgotada') AND data_ida > current_date
		ORDER BY data_ida`, id)
	if err != nil {
		return v, err
	}
	v.Saidas, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (SaidaPublica, error) {
		var sp SaidaPublica
		var ida, volta time.Time
		err := r.Scan(&sp.ID, &ida, &volta, &sp.PrecoCentavos, &sp.VagasRestantes, &sp.PermiteIntegral,
			&sp.PermiteSinal, &sp.SinalPercentual, &sp.PrazoSaldoDias, &sp.ParcelasMax, &sp.Status)
		sp.DataIda, sp.DataVolta = ida.Format(time.DateOnly), volta.Format(time.DateOnly)
		if sp.VagasRestantes <= 0 {
			sp.Status = "esgotada"
		}
		return sp, err
	})
	return v, err
}

// Contato devolve só os dados públicos da tabela configuracoes.
func (s *Store) Contato(ctx context.Context) (Contato, error) {
	var c Contato
	err := s.db.QueryRow(ctx,
		`SELECT whatsapp, email_contato, instagram FROM configuracoes LIMIT 1`,
	).Scan(&c.Whatsapp, &c.EmailContato, &c.Instagram)
	if err == pgx.ErrNoRows {
		return Contato{}, nil
	}
	return c, err
}

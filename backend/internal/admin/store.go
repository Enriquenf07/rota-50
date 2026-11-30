package admin

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrSlugEmUso         = errors.New("já existe uma viagem com esse endereço")
	ErrCategoriaInvalida = errors.New("categoria não encontrada")
	ErrViagemInexistente = errors.New("viagem não encontrada")
	ErrSaidaInexistente  = errors.New("saída não encontrada")
)

// ErrVagasInsuficientes: tentou reduzir as vagas abaixo das já ocupadas por reservas.
type ErrVagasInsuficientes struct{ Ocupadas int }

func (e ErrVagasInsuficientes) Error() string {
	return fmt.Sprintf("já existem %d vagas ocupadas", e.Ocupadas)
}

type Categoria struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

type ViagemOpcao struct {
	ID           string  `json:"id"`
	Titulo       string  `json:"titulo"`
	Slug         string  `json:"slug"`
	Pais         string  `json:"pais"`
	Status       string  `json:"status"`
	Saidas       int     `json:"saidas"`
	ProximaSaida *string `json:"proxima_saida"`
	AtualizadoEm string  `json:"atualizado_em"`
}

type SaidaResumo struct {
	ID            string `json:"id"`
	DataIda       string `json:"data_ida"`
	DataVolta     string `json:"data_volta"`
	PrecoCentavos int64  `json:"preco_centavos"`
	VagasTotal    int    `json:"vagas_total"`
	VagasOcupadas int    `json:"vagas_ocupadas"`
	Status        string `json:"status"`
}

// ViagemCompleta é a viagem como o formulário de edição precisa.
type ViagemCompleta struct {
	ID string `json:"id"`
	NovaViagem
	Saidas []SaidaResumo `json:"saidas"`
}

// SaidaCompleta é a saída como o formulário de edição precisa.
type SaidaCompleta struct {
	ID string `json:"id"`
	NovaSaida
	VagasOcupadas int    `json:"vagas_ocupadas"`
	ViagemTitulo  string `json:"viagem_titulo"`
	ViagemStatus  string `json:"viagem_status"`
}

type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

func nulo(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func data(t time.Time) string { return t.Format(time.DateOnly) }

// id malformado na URL (ex.: /viagens/abc) é tratado como "não encontrado"
func uuidInvalido(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "22P02"
}

func registrar(ctx context.Context, tx pgx.Tx, usuarioID, acao, entidade, id string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO log_acessos (usuario_id, acao, entidade, entidade_id) VALUES ($1, $2, $3, $4)`,
		usuarioID, acao, entidade, id)
	return err
}

// ------------------------------------------------------------------ listas

func (s *Store) Categorias(ctx context.Context) ([]Categoria, error) {
	rows, err := s.db.Query(ctx, `SELECT id, nome FROM categorias ORDER BY nome`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Categoria, error) {
		var c Categoria
		return c, r.Scan(&c.ID, &c.Nome)
	})
}

func (s *Store) Viagens(ctx context.Context) ([]ViagemOpcao, error) {
	rows, err := s.db.Query(ctx, `
		SELECT v.id, v.titulo, v.slug, v.pais, v.status, count(s.id),
		       min(s.data_ida) FILTER (WHERE s.data_ida > current_date),
		       v.atualizado_em
		FROM viagens v LEFT JOIN saidas s ON s.viagem_id = v.id
		GROUP BY v.id
		ORDER BY v.atualizado_em DESC`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (ViagemOpcao, error) {
		var v ViagemOpcao
		var proxima *time.Time
		var atualizado time.Time
		err := r.Scan(&v.ID, &v.Titulo, &v.Slug, &v.Pais, &v.Status, &v.Saidas, &proxima, &atualizado)
		if proxima != nil {
			p := data(*proxima)
			v.ProximaSaida = &p
		}
		v.AtualizadoEm = atualizado.Format(time.RFC3339)
		return v, err
	})
}

// ------------------------------------------------------------------ viagens

func (s *Store) Viagem(ctx context.Context, id string) (ViagemCompleta, error) {
	v := ViagemCompleta{ID: id, Saidas: []SaidaResumo{}}
	v.Roteiro = []DiaRoteiro{}

	err := s.db.QueryRow(ctx, `
		SELECT titulo, slug, pais, coalesce(regiao, ''), coalesce(categoria_id::text, ''),
		       coalesce(descricao, ''), coalesce(hospedagem, ''), coalesce(transporte, ''),
		       incluso, nao_incluso, status
		FROM viagens WHERE id = $1`, id,
	).Scan(&v.Titulo, &v.Slug, &v.Pais, &v.Regiao, &v.CategoriaID, &v.Descricao, &v.Hospedagem,
		&v.Transporte, &v.Incluso, &v.NaoIncluso, &v.Status)
	if errors.Is(err, pgx.ErrNoRows) || uuidInvalido(err) {
		return v, ErrViagemInexistente
	}
	if err != nil {
		return v, err
	}

	rows, err := s.db.Query(ctx, `
		SELECT dia, titulo, coalesce(descricao, '') FROM roteiro_dias WHERE viagem_id = $1 ORDER BY dia`, id)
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

	err = s.db.QueryRow(ctx, `
		SELECT m.url, m.alt FROM viagem_fotos vf JOIN midias m ON m.id = vf.midia_id
		WHERE vf.viagem_id = $1 AND vf.capa`, id).Scan(&v.CapaURL, &v.CapaAlt)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return v, err
	}

	rows, err = s.db.Query(ctx, `
		SELECT id, data_ida, data_volta, preco_centavos, vagas_total, vagas_ocupadas, status
		FROM saidas WHERE viagem_id = $1 ORDER BY data_ida`, id)
	if err != nil {
		return v, err
	}
	v.Saidas, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (SaidaResumo, error) {
		var sr SaidaResumo
		var ida, volta time.Time
		err := r.Scan(&sr.ID, &ida, &volta, &sr.PrecoCentavos, &sr.VagasTotal, &sr.VagasOcupadas, &sr.Status)
		sr.DataIda, sr.DataVolta = data(ida), data(volta)
		return sr, err
	})
	return v, err
}

func erroViagem(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch {
		case pgErr.Code == "23505" && pgErr.ConstraintName == "viagens_slug_key":
			return ErrSlugEmUso
		case pgErr.Code == "23503" && pgErr.ConstraintName == "viagens_categoria_id_fkey",
			pgErr.Code == "22P02":
			return ErrCategoriaInvalida
		}
	}
	return err
}

// categoria devolve o id a gravar, criando a categoria nova se for o caso
// (reaproveita uma existente com o mesmo nome, sem diferenciar maiúsculas).
func categoria(ctx context.Context, tx pgx.Tx, v NovaViagem) (*string, error) {
	if v.CategoriaNova == "" {
		return nulo(v.CategoriaID), nil
	}
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO categorias (nome) VALUES ($1)
		ON CONFLICT ((lower(nome))) DO UPDATE SET nome = categorias.nome
		RETURNING id`, v.CategoriaNova).Scan(&id)
	return &id, err
}

func gravarRoteiro(ctx context.Context, tx pgx.Tx, viagemID string, dias []DiaRoteiro) error {
	if _, err := tx.Exec(ctx, `DELETE FROM roteiro_dias WHERE viagem_id = $1`, viagemID); err != nil {
		return err
	}
	for _, d := range dias {
		if _, err := tx.Exec(ctx, `
			INSERT INTO roteiro_dias (viagem_id, dia, titulo, descricao) VALUES ($1, $2, $3, $4)`,
			viagemID, d.Dia, d.Titulo, nulo(d.Descricao)); err != nil {
			return err
		}
	}
	return nil
}

// gravarCapa troca (ou remove) a foto de capa, apagando a mídia antiga se
// nenhuma outra viagem a usa.
func gravarCapa(ctx context.Context, tx pgx.Tx, viagemID, url, alt string) error {
	var midiaID, urlAtual string
	err := tx.QueryRow(ctx, `
		SELECT m.id, m.url FROM viagem_fotos vf JOIN midias m ON m.id = vf.midia_id
		WHERE vf.viagem_id = $1 AND vf.capa`, viagemID).Scan(&midiaID, &urlAtual)
	temCapa := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	if temCapa && url == urlAtual {
		_, err := tx.Exec(ctx, `UPDATE midias SET alt = $2 WHERE id = $1`, midiaID, alt)
		return err
	}

	if temCapa {
		if _, err := tx.Exec(ctx,
			`DELETE FROM viagem_fotos WHERE viagem_id = $1 AND midia_id = $2`, viagemID, midiaID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			DELETE FROM midias WHERE id = $1
			AND NOT EXISTS (SELECT 1 FROM viagem_fotos WHERE midia_id = $1)`, midiaID); err != nil {
			return err
		}
	}

	if url == "" {
		return nil
	}
	_, err = tx.Exec(ctx, `
		WITH m AS (INSERT INTO midias (url, alt) VALUES ($2, $3) RETURNING id)
		INSERT INTO viagem_fotos (viagem_id, midia_id, ordem, capa) SELECT $1, m.id, 0, true FROM m`,
		viagemID, url, alt)
	return err
}

// CriarViagem grava a viagem, o roteiro e a foto de capa numa única transação.
func (s *Store) CriarViagem(ctx context.Context, usuarioID string, v NovaViagem) (string, error) {
	var id string
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		catID, err := categoria(ctx, tx, v)
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO viagens (slug, titulo, pais, regiao, categoria_id, descricao, hospedagem,
			                     transporte, incluso, nao_incluso, status, criado_por)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			RETURNING id`,
			v.Slug, v.Titulo, v.Pais, nulo(v.Regiao), catID, nulo(v.Descricao),
			nulo(v.Hospedagem), nulo(v.Transporte), v.Incluso, v.NaoIncluso, v.Status, usuarioID,
		).Scan(&id)
		if err != nil {
			return err
		}
		if err := gravarRoteiro(ctx, tx, id, v.Roteiro); err != nil {
			return err
		}
		if err := gravarCapa(ctx, tx, id, v.CapaURL, v.CapaAlt); err != nil {
			return err
		}
		return registrar(ctx, tx, usuarioID, "criar", "viagem", id)
	})
	return id, erroViagem(err)
}

func (s *Store) AtualizarViagem(ctx context.Context, usuarioID, id string, v NovaViagem) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		catID, err := categoria(ctx, tx, v)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE viagens SET slug = $2, titulo = $3, pais = $4, regiao = $5, categoria_id = $6,
			       descricao = $7, hospedagem = $8, transporte = $9, incluso = $10,
			       nao_incluso = $11, status = $12
			WHERE id = $1`,
			id, v.Slug, v.Titulo, v.Pais, nulo(v.Regiao), catID, nulo(v.Descricao),
			nulo(v.Hospedagem), nulo(v.Transporte), v.Incluso, v.NaoIncluso, v.Status)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrViagemInexistente
		}
		if err := gravarRoteiro(ctx, tx, id, v.Roteiro); err != nil {
			return err
		}
		if err := gravarCapa(ctx, tx, id, v.CapaURL, v.CapaAlt); err != nil {
			return err
		}
		return registrar(ctx, tx, usuarioID, "editar", "viagem", id)
	})
	if uuidInvalido(err) {
		// pode ser o id da viagem ou o da categoria; confere qual
		if _, e := s.Viagem(ctx, id); errors.Is(e, ErrViagemInexistente) {
			return ErrViagemInexistente
		}
	}
	return erroViagem(err)
}

// ------------------------------------------------------------------ saídas

func (s *Store) Saida(ctx context.Context, id string) (SaidaCompleta, error) {
	var sc SaidaCompleta
	var ida, volta time.Time
	err := s.db.QueryRow(ctx, `
		SELECT s.id, s.viagem_id, s.data_ida, s.data_volta, s.preco_centavos, s.vagas_total,
		       s.vagas_ocupadas, s.permite_integral, s.permite_sinal, s.sinal_percentual,
		       s.prazo_saldo_dias, s.parcelas_max, s.status, v.titulo, v.status
		FROM saidas s JOIN viagens v ON v.id = s.viagem_id
		WHERE s.id = $1`, id,
	).Scan(&sc.ID, &sc.ViagemID, &ida, &volta, &sc.PrecoCentavos, &sc.VagasTotal, &sc.VagasOcupadas,
		&sc.PermiteIntegral, &sc.PermiteSinal, &sc.SinalPercentual, &sc.PrazoSaldoDias,
		&sc.ParcelasMax, &sc.Status, &sc.ViagemTitulo, &sc.ViagemStatus)
	if errors.Is(err, pgx.ErrNoRows) || uuidInvalido(err) {
		return sc, ErrSaidaInexistente
	}
	sc.DataIda, sc.DataVolta = data(ida), data(volta)
	return sc, err
}

func (s *Store) CriarSaida(ctx context.Context, usuarioID string, n NovaSaida) (string, error) {
	var id string
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO saidas (viagem_id, data_ida, data_volta, preco_centavos, vagas_total,
			                    permite_integral, permite_sinal, sinal_percentual, prazo_saldo_dias,
			                    parcelas_max, status)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			RETURNING id`,
			n.ViagemID, n.DataIda, n.DataVolta, n.PrecoCentavos, n.VagasTotal, n.PermiteIntegral,
			n.PermiteSinal, n.SinalPercentual, n.PrazoSaldoDias, n.ParcelasMax, n.Status,
		).Scan(&id)
		if err != nil {
			return err
		}
		return registrar(ctx, tx, usuarioID, "criar", "saida", id)
	})

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "23503" || pgErr.Code == "22P02") {
		return "", ErrViagemInexistente
	}
	return id, err
}

// AtualizarSaida altera tudo menos a viagem e as vagas já ocupadas.
func (s *Store) AtualizarSaida(ctx context.Context, usuarioID, id string, n NovaSaida) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		// trava a linha: uma reserva simultânea não pode ocupar vagas no meio da edição
		var ocupadas int
		err := tx.QueryRow(ctx,
			`SELECT vagas_ocupadas FROM saidas WHERE id = $1 FOR UPDATE`, id).Scan(&ocupadas)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSaidaInexistente
		}
		if err != nil {
			return err
		}
		if n.VagasTotal < ocupadas {
			return ErrVagasInsuficientes{Ocupadas: ocupadas}
		}

		if _, err := tx.Exec(ctx, `
			UPDATE saidas SET data_ida = $2, data_volta = $3, preco_centavos = $4, vagas_total = $5,
			       permite_integral = $6, permite_sinal = $7, sinal_percentual = $8,
			       prazo_saldo_dias = $9, parcelas_max = $10, status = $11
			WHERE id = $1`,
			id, n.DataIda, n.DataVolta, n.PrecoCentavos, n.VagasTotal, n.PermiteIntegral,
			n.PermiteSinal, n.SinalPercentual, n.PrazoSaldoDias, n.ParcelasMax, n.Status); err != nil {
			return err
		}
		return registrar(ctx, tx, usuarioID, "editar", "saida", id)
	})
	if uuidInvalido(err) {
		return ErrSaidaInexistente
	}
	return err
}

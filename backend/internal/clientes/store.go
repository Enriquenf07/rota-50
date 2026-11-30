// Package clientes cuida do acesso dos clientes ao site (login por link no e-mail).
package clientes

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"rota-50/backend/internal/auth"
)

const (
	LinkDuracao   = 15 * time.Minute
	SessaoDuracao = 30 * 24 * time.Hour

	// limites de pedidos de link numa janela de 15 minutos
	janelaLimite = 15 * time.Minute
	maxPorEmail  = 3
	maxPorIP     = 10
)

var (
	ErrLinkInvalido  = errors.New("este link expirou ou já foi usado")
	ErrPrecisaNome   = errors.New("primeiro acesso: informe seu nome")
	ErrMuitosPedidos = errors.New("muitos pedidos de link; aguarde alguns minutos")
	ErrSemSessao     = errors.New("sessão inválida ou expirada")
)

type Cliente struct {
	ID    string `json:"id"`
	Nome  string `json:"nome"`
	Email string `json:"email"`
}

type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

// CriarLink gera um token de acesso para o e-mail (que pode ainda não ser cliente).
func (s *Store) CriarLink(ctx context.Context, email, ip string) (string, error) {
	token, err := auth.NovoToken()
	if err != nil {
		return "", err
	}

	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var porEmail, porIP int
		desde := time.Now().Add(-janelaLimite)
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FILTER (WHERE lower(email) = lower($1)),
			       count(*) FILTER (WHERE ip = $2)
			FROM links_acesso_cliente
			WHERE criado_em > $3 AND (lower(email) = lower($1) OR ip = $2)`,
			email, ip, desde).Scan(&porEmail, &porIP); err != nil {
			return err
		}
		if porEmail >= maxPorEmail || porIP >= maxPorIP {
			return ErrMuitosPedidos
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO links_acesso_cliente (token_hash, email, expira_em, ip) VALUES ($1, $2, $3, $4)`,
			auth.HashToken(token), email, time.Now().Add(LinkDuracao), ip); err != nil {
			return err
		}
		// limpeza oportunista
		_, err := tx.Exec(ctx, `DELETE FROM links_acesso_cliente WHERE criado_em < now() - interval '1 day'`)
		return err
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

// Verificar confere o link e abre a sessão. No primeiro acesso (cliente ainda
// não existe) exige o nome: sem ele devolve ErrPrecisaNome SEM gastar o link,
// para a pessoa informar o nome e tentar de novo.
func (s *Store) Verificar(ctx context.Context, token, nome, ip, userAgent string) (string, Cliente, error) {
	var c Cliente
	sessao, err := auth.NovoToken()
	if err != nil {
		return "", c, err
	}

	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var email string
		err := tx.QueryRow(ctx, `
			SELECT email FROM links_acesso_cliente
			WHERE token_hash = $1 AND usado_em IS NULL AND expira_em > now()
			FOR UPDATE`, auth.HashToken(token)).Scan(&email)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrLinkInvalido
		}
		if err != nil {
			return err
		}

		err = tx.QueryRow(ctx,
			`SELECT id, nome, email FROM clientes WHERE lower(email) = lower($1)`, email,
		).Scan(&c.ID, &c.Nome, &c.Email)
		if errors.Is(err, pgx.ErrNoRows) {
			if nome == "" {
				return ErrPrecisaNome
			}
			err = tx.QueryRow(ctx,
				`INSERT INTO clientes (nome, email) VALUES ($1, $2) RETURNING id, nome, email`,
				nome, email).Scan(&c.ID, &c.Nome, &c.Email)
		}
		if err != nil {
			return err
		}

		// gasta este link e qualquer outro ainda válido do mesmo e-mail
		if _, err := tx.Exec(ctx, `
			UPDATE links_acesso_cliente SET usado_em = now()
			WHERE lower(email) = lower($1) AND usado_em IS NULL`, email); err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO sessoes_cliente (token_hash, cliente_id, expira_em, ip, user_agent)
			VALUES ($1, $2, $3, $4, $5)`,
			auth.HashToken(sessao), c.ID, time.Now().Add(SessaoDuracao), ip, auth.Truncar(userAgent, 300)); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM sessoes_cliente WHERE expira_em < now()`)
		return err
	})
	if err != nil {
		return "", Cliente{}, err
	}
	return sessao, c, nil
}

func (s *Store) Cliente(ctx context.Context, sessao string) (Cliente, error) {
	var c Cliente
	err := s.db.QueryRow(ctx, `
		SELECT c.id, c.nome, c.email
		FROM sessoes_cliente s JOIN clientes c ON c.id = s.cliente_id
		WHERE s.token_hash = $1 AND s.expira_em > now()`, auth.HashToken(sessao),
	).Scan(&c.ID, &c.Nome, &c.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrSemSessao
	}
	return c, err
}

func (s *Store) Logout(ctx context.Context, sessao string) error {
	_, err := s.db.Exec(ctx, `DELETE FROM sessoes_cliente WHERE token_hash = $1`, auth.HashToken(sessao))
	return err
}

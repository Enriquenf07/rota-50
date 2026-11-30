// Package auth cuida do login dos administradores (tabela usuarios) e das
// sessões do painel.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	SessaoDuracao  = 12 * time.Hour
	maxTentativas  = 5
	bloqueioMinuto = 15
	custoBcrypt    = 12
	SenhaMinima    = 10
)

var (
	ErrCredenciais  = errors.New("e-mail ou senha incorretos")
	ErrBloqueado    = errors.New("muitas tentativas seguidas; aguarde alguns minutos e tente novamente")
	ErrSemSessao    = errors.New("sessão inválida ou expirada")
	ErrEmailEmUso   = errors.New("já existe um usuário com esse e-mail")
	ErrSenhaCurta   = fmt.Errorf("a senha precisa ter pelo menos %d caracteres", SenhaMinima)
	ErrSemPermissao = errors.New("não autorizado")
)

type Usuario struct {
	ID    string `json:"id"`
	Nome  string `json:"nome"`
	Email string `json:"email"`
}

// hash usado quando o e-mail não existe, para a resposta demorar o mesmo
// tempo e não revelar quais e-mails estão cadastrados.
var hashFalso, _ = bcrypt.GenerateFromPassword([]byte("senha-que-nao-existe"), custoBcrypt)

type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func novoToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Login confere e-mail e senha e, se estiverem certos, abre uma sessão.
func (s *Store) Login(ctx context.Context, email, senha, ip, userAgent string) (string, Usuario, error) {
	var u Usuario
	var hash string
	var bloqueadoAte *time.Time

	err := s.db.QueryRow(ctx, `
		SELECT id, nome, email, senha_hash, bloqueado_ate
		FROM usuarios WHERE lower(email) = lower($1)`, strings.TrimSpace(email),
	).Scan(&u.ID, &u.Nome, &u.Email, &hash, &bloqueadoAte)
	if errors.Is(err, pgx.ErrNoRows) {
		bcrypt.CompareHashAndPassword(hashFalso, []byte(senha))
		return "", Usuario{}, ErrCredenciais
	}
	if err != nil {
		return "", Usuario{}, err
	}

	if bloqueadoAte != nil && bloqueadoAte.After(time.Now()) {
		return "", Usuario{}, ErrBloqueado
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(senha)) != nil {
		// No UPDATE, as expressões do SET enxergam os valores antigos da linha.
		_, err := s.db.Exec(ctx, `
			UPDATE usuarios SET
				tentativas_login = CASE WHEN tentativas_login + 1 >= $2 THEN 0 ELSE tentativas_login + 1 END,
				bloqueado_ate    = CASE WHEN tentativas_login + 1 >= $2
				                        THEN now() + make_interval(mins => $3) ELSE NULL END
			WHERE id = $1`, u.ID, maxTentativas, bloqueioMinuto)
		if err != nil {
			return "", Usuario{}, err
		}
		return "", Usuario{}, ErrCredenciais
	}

	token, err := novoToken()
	if err != nil {
		return "", Usuario{}, err
	}

	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`UPDATE usuarios SET tentativas_login = 0, bloqueado_ate = NULL WHERE id = $1`, u.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO sessoes_admin (token_hash, usuario_id, expira_em, ip, user_agent)
			VALUES ($1, $2, $3, $4, $5)`,
			hashToken(token), u.ID, time.Now().Add(SessaoDuracao), ip, truncar(userAgent, 300)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO log_acessos (usuario_id, acao, entidade, entidade_id)
			VALUES ($1, 'login', 'usuario', $1)`, u.ID); err != nil {
			return err
		}
		// limpeza oportunista de sessões vencidas
		_, err := tx.Exec(ctx, `DELETE FROM sessoes_admin WHERE expira_em < now()`)
		return err
	})
	if err != nil {
		return "", Usuario{}, err
	}
	return token, u, nil
}

// Usuario devolve o dono de uma sessão válida.
func (s *Store) Usuario(ctx context.Context, token string) (Usuario, error) {
	var u Usuario
	err := s.db.QueryRow(ctx, `
		SELECT u.id, u.nome, u.email
		FROM sessoes_admin s JOIN usuarios u ON u.id = s.usuario_id
		WHERE s.token_hash = $1 AND s.expira_em > now()`, hashToken(token),
	).Scan(&u.ID, &u.Nome, &u.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return Usuario{}, ErrSemSessao
	}
	return u, err
}

func (s *Store) Logout(ctx context.Context, token string) error {
	_, err := s.db.Exec(ctx, `DELETE FROM sessoes_admin WHERE token_hash = $1`, hashToken(token))
	return err
}

// CriarUsuario cadastra um admin. Com atualizar=true, redefine a senha (e o
// nome) de um usuário que já existe e derruba as sessões abertas dele.
func (s *Store) CriarUsuario(ctx context.Context, nome, email, senha string, atualizar bool) error {
	if len(senha) < SenhaMinima {
		return ErrSenhaCurta
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(senha), custoBcrypt)
	if err != nil {
		return err
	}
	email = strings.TrimSpace(email)

	if atualizar {
		return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
			var id string
			err := tx.QueryRow(ctx, `
				UPDATE usuarios SET nome = $1, senha_hash = $2, tentativas_login = 0, bloqueado_ate = NULL
				WHERE lower(email) = lower($3) RETURNING id`, nome, string(hash), email).Scan(&id)
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("nenhum usuário com o e-mail %s", email)
			}
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `DELETE FROM sessoes_admin WHERE usuario_id = $1`, id)
			return err
		})
	}

	_, err = s.db.Exec(ctx,
		`INSERT INTO usuarios (nome, email, senha_hash) VALUES ($1, $2, $3)`, nome, email, string(hash))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrEmailEmUso
	}
	return err
}

// HashToken e NovoToken são reaproveitados pelo login de clientes.
func HashToken(token string) string  { return hashToken(token) }
func NovoToken() (string, error)     { return novoToken() }
func Truncar(s string, n int) string { return truncar(s, n) }

func truncar(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// create-admin cadastra (ou redefine a senha de) um usuário do painel.
//
//	go run ./cmd/create-admin -nome "Daniella" -email daniella@exemplo.com
//	go run ./cmd/create-admin -email daniella@exemplo.com -redefinir
//
// A senha é pedida no terminal, sem aparecer na tela.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"golang.org/x/term"

	"rota-50/backend/internal/auth"
	"rota-50/backend/internal/config"
	"rota-50/backend/internal/database"
)

func main() {
	nome := flag.String("nome", "", "nome do usuário")
	email := flag.String("email", "", "e-mail usado no login")
	redefinir := flag.Bool("redefinir", false, "redefine a senha de um usuário existente")
	flag.Parse()

	if *email == "" || (*nome == "" && !*redefinir) {
		fmt.Fprintln(os.Stderr, "uso: create-admin -nome \"Nome\" -email email@exemplo.com [-redefinir]")
		os.Exit(2)
	}

	cfg, err := config.Load()
	if err != nil {
		falhar(err)
	}

	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		falhar(err)
	}
	defer pool.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := database.Migrate(ctx, pool, logger); err != nil {
		falhar(err)
	}

	if *redefinir && *nome == "" {
		if err := pool.QueryRow(ctx,
			`SELECT nome FROM usuarios WHERE lower(email) = lower($1)`, *email).Scan(nome); err != nil {
			falhar(fmt.Errorf("nenhum usuário com o e-mail %s", *email))
		}
	}

	senha := lerSenha(fmt.Sprintf("Senha (mínimo %d caracteres): ", auth.SenhaMinima))
	if len(senha) < auth.SenhaMinima {
		falhar(auth.ErrSenhaCurta)
	}
	if lerSenha("Repita a senha: ") != senha {
		falhar(fmt.Errorf("as senhas não conferem"))
	}

	if err := auth.NewStore(pool).CriarUsuario(ctx, *nome, *email, senha, *redefinir); err != nil {
		if err == auth.ErrEmailEmUso {
			falhar(fmt.Errorf("%w (use -redefinir para trocar a senha)", err))
		}
		falhar(err)
	}

	if *redefinir {
		fmt.Printf("Senha de %s redefinida. Sessões abertas foram encerradas.\n", *email)
	} else {
		fmt.Printf("Usuário %s <%s> criado. Já pode entrar em /admin.\n", *nome, *email)
	}
}

var stdin = bufio.NewReader(os.Stdin)

func lerSenha(prompt string) string {
	fmt.Fprint(os.Stderr, prompt)
	if term.IsTerminal(int(os.Stdin.Fd())) {
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			falhar(err)
		}
		return string(b)
	}
	// stdin redirecionado (scripts)
	linha, _ := stdin.ReadString('\n')
	return strings.TrimRight(linha, "\r\n")
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

package database

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// lockID identifica o advisory lock que impede duas instâncias de migrarem ao mesmo tempo.
const lockID = 5050505050

// Migrate aplica, em ordem alfabética, os arquivos .sql de migrations/ que ainda
// não foram aplicados. Cada arquivo roda numa transação própria.
//
// Usa pg_advisory_xact_lock (preso à transação, não à sessão) para funcionar
// também atrás do PgBouncer em modo transaction, como no pooler do Neon.
func Migrate(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger) error {
	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`); err != nil {
		return fmt.Errorf("criando schema_migrations: %w", err)
	}

	files, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)

	for _, file := range files {
		version := file[len("migrations/"):]

		sql, err := migrationsFS.ReadFile(file)
		if err != nil {
			return err
		}

		applied := false
		err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", lockID); err != nil {
				return fmt.Errorf("obtendo lock de migração: %w", err)
			}

			// confere de novo já com o lock: outra instância pode ter aplicado antes
			var exists bool
			if err := tx.QueryRow(ctx,
				"SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)", version,
			).Scan(&exists); err != nil {
				return err
			}
			if exists {
				return nil
			}

			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", version); err != nil {
				return err
			}
			applied = true
			return nil
		})
		if err != nil {
			return fmt.Errorf("migração %s: %w", version, err)
		}
		if applied {
			logger.Info("migração aplicada", "version", version)
		}
	}
	return nil
}

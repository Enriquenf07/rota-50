-- Login do painel administrativo.

-- Bloqueio temporário após várias senhas erradas seguidas.
ALTER TABLE usuarios ADD COLUMN bloqueado_ate timestamptz;

-- Sessões dos admins. O token puro só existe no cookie do navegador;
-- aqui guardamos apenas o SHA-256 dele (se o banco vazar, as sessões não vazam).
-- Tabela separada da futura sessão de clientes, de propósito.
CREATE TABLE sessoes_admin (
    token_hash  text        PRIMARY KEY,
    usuario_id  uuid        NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    criado_em   timestamptz NOT NULL DEFAULT now(),
    expira_em   timestamptz NOT NULL,
    ip          text,
    user_agent  text
);
CREATE INDEX sessoes_admin_usuario_idx ON sessoes_admin (usuario_id);
CREATE INDEX sessoes_admin_expira_idx  ON sessoes_admin (expira_em);

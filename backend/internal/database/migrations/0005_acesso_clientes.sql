-- Login de clientes por link mágico (enviado por e-mail).

-- Links de acesso. Guardamos só o SHA-256 do token; o token puro vai no e-mail.
-- O link é ligado ao e-mail (e não ao cliente) porque no primeiro acesso o
-- cliente ainda não existe: ele é criado quando o link é confirmado.
CREATE TABLE links_acesso_cliente (
    token_hash  text        PRIMARY KEY,
    email       text        NOT NULL,
    criado_em   timestamptz NOT NULL DEFAULT now(),
    expira_em   timestamptz NOT NULL,
    usado_em    timestamptz,
    ip          text
);
-- usados pelo limite de pedidos (por e-mail e por IP)
CREATE INDEX links_acesso_cliente_email_idx ON links_acesso_cliente (lower(email), criado_em DESC);
CREATE INDEX links_acesso_cliente_ip_idx    ON links_acesso_cliente (ip, criado_em DESC);

-- Sessões de clientes. Separadas das sessões do painel (sessoes_admin) de propósito.
CREATE TABLE sessoes_cliente (
    token_hash  text        PRIMARY KEY,
    cliente_id  uuid        NOT NULL REFERENCES clientes (id) ON DELETE CASCADE,
    criado_em   timestamptz NOT NULL DEFAULT now(),
    expira_em   timestamptz NOT NULL,
    ip          text,
    user_agent  text
);
CREATE INDEX sessoes_cliente_cliente_idx ON sessoes_cliente (cliente_id);
CREATE INDEX sessoes_cliente_expira_idx  ON sessoes_cliente (expira_em);

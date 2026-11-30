-- Clientes (quem compra). Tabela separada de `usuarios` (a equipe) de propósito:
-- cliente nunca tem acesso ao painel.

CREATE TABLE clientes (
    id             uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    nome           text        NOT NULL CHECK (btrim(nome) <> ''),
    email          text        NOT NULL CHECK (email ~ '^[^@\s]+@[^@\s]+\.[^@\s]+$'),
    criado_em      timestamptz NOT NULL DEFAULT now(),
    atualizado_em  timestamptz NOT NULL DEFAULT now()
);

-- um cliente por e-mail, sem diferenciar maiúsculas/minúsculas
CREATE UNIQUE INDEX clientes_email_uk ON clientes (lower(email));

CREATE TRIGGER clientes_atualizado_em BEFORE UPDATE ON clientes
    FOR EACH ROW EXECUTE FUNCTION set_atualizado_em();

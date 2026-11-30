-- Rota 50 Travel - modelo inicial do banco
-- Convenções:
--   * Dinheiro em centavos (BIGINT).
--   * Campos de "status"/"tipo" com valores fixos usam TEXT + CHECK
--     (mais fácil de evoluir que ENUM do Postgres).
--   * Nenhum dado de cartão é armazenado.
--   * criado_em / atualizado_em em todas as tabelas principais;
--     atualizado_em é mantido pelo trigger set_atualizado_em().

-- ----------------------------------------------------------------
-- Utilitário: atualiza atualizado_em em todo UPDATE
-- ----------------------------------------------------------------
CREATE OR REPLACE FUNCTION set_atualizado_em() RETURNS trigger AS $$
BEGIN
    NEW.atualizado_em = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;


-- ================================================================
-- BLOCO 3 (parte) - USUÁRIOS
-- Vem primeiro porque VIAGENS referencia USUARIOS.
-- ================================================================

CREATE TABLE usuarios (
    id                uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    nome              text        NOT NULL,
    email             text        NOT NULL,
    senha_hash        text        NOT NULL,
    reset_token       text,       -- guardar o HASH do token, nunca o token puro
    reset_expira_em   timestamptz,
    tentativas_login  integer     NOT NULL DEFAULT 0 CHECK (tentativas_login >= 0),
    criado_em         timestamptz NOT NULL DEFAULT now(),
    atualizado_em     timestamptz NOT NULL DEFAULT now()
);
-- e-mail único sem diferenciar maiúsculas/minúsculas
CREATE UNIQUE INDEX usuarios_email_uk ON usuarios (lower(email));
CREATE UNIQUE INDEX usuarios_reset_token_uk ON usuarios (reset_token) WHERE reset_token IS NOT NULL;
CREATE TRIGGER usuarios_atualizado_em BEFORE UPDATE ON usuarios
    FOR EACH ROW EXECUTE FUNCTION set_atualizado_em();


-- ================================================================
-- BLOCO 1 - CATÁLOGO DE VIAGENS
-- ================================================================

CREATE TABLE categorias (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    nome       text        NOT NULL,
    criado_em  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX categorias_nome_uk ON categorias (lower(nome));


CREATE TABLE viagens (
    id             uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    slug           text        NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    titulo         text        NOT NULL,
    pais           text        NOT NULL,
    regiao         text,
    categoria_id   uuid        REFERENCES categorias (id) ON DELETE RESTRICT,
    descricao      text,
    hospedagem     text,
    transporte     text,
    incluso        jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(incluso) = 'array'),
    nao_incluso    jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(nao_incluso) = 'array'),
    status         text        NOT NULL DEFAULT 'rascunho' CHECK (status IN ('rascunho', 'publicada')),
    criado_por     uuid        REFERENCES usuarios (id) ON DELETE SET NULL,
    criado_em      timestamptz NOT NULL DEFAULT now(),
    atualizado_em  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX viagens_categoria_idx ON viagens (categoria_id);
CREATE INDEX viagens_status_idx    ON viagens (status);
CREATE TRIGGER viagens_atualizado_em BEFORE UPDATE ON viagens
    FOR EACH ROW EXECUTE FUNCTION set_atualizado_em();


CREATE TABLE roteiro_dias (
    id         uuid    PRIMARY KEY DEFAULT gen_random_uuid(),
    viagem_id  uuid    NOT NULL REFERENCES viagens (id) ON DELETE CASCADE,
    dia        integer NOT NULL CHECK (dia >= 1),
    titulo     text    NOT NULL,
    descricao  text,
    UNIQUE (viagem_id, dia)
);


CREATE TABLE midias (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    url        text        NOT NULL,
    alt        text        NOT NULL DEFAULT '',
    criado_em  timestamptz NOT NULL DEFAULT now()
);


CREATE TABLE viagem_fotos (
    viagem_id  uuid    NOT NULL REFERENCES viagens (id) ON DELETE CASCADE,
    midia_id   uuid    NOT NULL REFERENCES midias (id)  ON DELETE CASCADE,
    ordem      integer NOT NULL DEFAULT 0,
    capa       boolean NOT NULL DEFAULT false,
    PRIMARY KEY (viagem_id, midia_id)
);
CREATE INDEX viagem_fotos_midia_idx ON viagem_fotos (midia_id);
-- no máximo uma capa por viagem
CREATE UNIQUE INDEX viagem_fotos_capa_uk ON viagem_fotos (viagem_id) WHERE capa;


CREATE TABLE saidas (
    id                uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    viagem_id         uuid        NOT NULL REFERENCES viagens (id) ON DELETE RESTRICT,
    data_ida          date        NOT NULL,
    data_volta        date        NOT NULL,
    preco_centavos    bigint      NOT NULL CHECK (preco_centavos >= 0),  -- por pessoa
    vagas_total       integer     NOT NULL CHECK (vagas_total > 0),
    vagas_ocupadas    integer     NOT NULL DEFAULT 0,
    permite_integral  boolean     NOT NULL DEFAULT true,
    permite_sinal     boolean     NOT NULL DEFAULT false,
    sinal_percentual  integer,
    prazo_saldo_dias  integer     CHECK (prazo_saldo_dias >= 0),         -- dias antes da partida
    parcelas_max      integer     NOT NULL DEFAULT 1 CHECK (parcelas_max >= 1),
    status            text        NOT NULL DEFAULT 'aberta' CHECK (status IN ('aberta', 'esgotada', 'encerrada')),
    criado_em         timestamptz NOT NULL DEFAULT now(),
    atualizado_em     timestamptz NOT NULL DEFAULT now(),

    CHECK (data_volta >= data_ida),
    CHECK (vagas_ocupadas BETWEEN 0 AND vagas_total),
    CHECK (permite_integral OR permite_sinal),
    -- se aceita sinal, precisa de percentual (1-99) e prazo para o saldo
    CHECK (NOT permite_sinal OR (sinal_percentual BETWEEN 1 AND 99 AND prazo_saldo_dias IS NOT NULL))
);
CREATE INDEX saidas_viagem_data_idx ON saidas (viagem_id, data_ida);
CREATE TRIGGER saidas_atualizado_em BEFORE UPDATE ON saidas
    FOR EACH ROW EXECUTE FUNCTION set_atualizado_em();


-- ================================================================
-- BLOCO 2 - RESERVAS E PAGAMENTOS
-- ================================================================

CREATE TABLE reservas (
    id                    uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    codigo                text        NOT NULL UNIQUE,
    saida_id              uuid        NOT NULL REFERENCES saidas (id) ON DELETE RESTRICT,
    comprador_nome        text        NOT NULL,
    comprador_email       text        NOT NULL,
    comprador_telefone    text        NOT NULL,
    qtd_viajantes         integer     NOT NULL CHECK (qtd_viajantes > 0),
    valor_total_centavos  bigint      NOT NULL CHECK (valor_total_centavos >= 0),
    modalidade            text        NOT NULL CHECK (modalidade IN ('integral', 'sinal')),
    status                text        NOT NULL DEFAULT 'pendente'
                                      CHECK (status IN ('pendente', 'confirmada', 'quitada', 'expirada', 'cancelada')),
    vagas_expiram_em      timestamptz,             -- fim do prazo para pagar
    termos_aceitos_em     timestamptz NOT NULL,
    idempotency_key       text        UNIQUE,      -- evita reserva duplicada
    criado_em             timestamptz NOT NULL DEFAULT now(),
    atualizado_em         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX reservas_saida_idx  ON reservas (saida_id);
CREATE INDEX reservas_email_idx  ON reservas (lower(comprador_email));
-- usado pelo job que expira reservas pendentes
CREATE INDEX reservas_pendentes_expiracao_idx ON reservas (vagas_expiram_em) WHERE status = 'pendente';
CREATE TRIGGER reservas_atualizado_em BEFORE UPDATE ON reservas
    FOR EACH ROW EXECUTE FUNCTION set_atualizado_em();


CREATE TABLE passageiros (
    id                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    reserva_id          uuid        NOT NULL REFERENCES reservas (id) ON DELETE CASCADE,
    nome                text        NOT NULL,
    cpf                 text        CHECK (cpf ~ '^[0-9]{11}$'),  -- só dígitos
    nascimento          date,
    email               text,
    telefone            text,
    contato_emergencia  text,
    criado_em           timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX passageiros_reserva_idx ON passageiros (reserva_id);


CREATE TABLE pagamentos (
    id                uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    reserva_id        uuid        NOT NULL REFERENCES reservas (id) ON DELETE RESTRICT,
    tipo              text        NOT NULL CHECK (tipo IN ('integral', 'sinal', 'saldo')),
    valor_centavos    bigint      NOT NULL CHECK (valor_centavos > 0),
    mp_preference_id  text,
    mp_payment_id     text        UNIQUE,
    status            text        NOT NULL DEFAULT 'pendente'
                                  CHECK (status IN ('pendente', 'aprovado', 'recusado', 'estornado')),
    metodo            text,       -- pix, cartao, boleto
    vence_em          date,
    pago_em           timestamptz,
    criado_em         timestamptz NOT NULL DEFAULT now(),
    atualizado_em     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX pagamentos_reserva_idx    ON pagamentos (reserva_id);
CREATE INDEX pagamentos_preference_idx ON pagamentos (mp_preference_id);
CREATE TRIGGER pagamentos_atualizado_em BEFORE UPDATE ON pagamentos
    FOR EACH ROW EXECUTE FUNCTION set_atualizado_em();


CREATE TABLE eventos_pagamento (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    -- opcional: o aviso pode chegar antes de conseguirmos ligá-lo a um pagamento
    pagamento_id  uuid        REFERENCES pagamentos (id) ON DELETE RESTRICT,
    mp_event_id   text        NOT NULL UNIQUE,  -- evita processar o mesmo aviso duas vezes
    tipo          text        NOT NULL,
    payload       jsonb       NOT NULL,
    recebido_em   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX eventos_pagamento_pagamento_idx ON eventos_pagamento (pagamento_id);


-- ================================================================
-- BLOCO 3 - ADMINISTRAÇÃO E CONTEÚDO
-- ================================================================

CREATE TABLE log_acessos (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    -- RESTRICT: o histórico da LGPD não pode sumir ao apagar um usuário
    usuario_id   uuid        NOT NULL REFERENCES usuarios (id) ON DELETE RESTRICT,
    acao         text        NOT NULL,
    entidade     text        NOT NULL,
    entidade_id  uuid,
    criado_em    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX log_acessos_usuario_idx  ON log_acessos (usuario_id, criado_em DESC);
CREATE INDEX log_acessos_entidade_idx ON log_acessos (entidade, entidade_id);


CREATE TABLE interesses (
    id                uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    viagem_id         uuid        REFERENCES viagens (id) ON DELETE SET NULL,
    nome              text        NOT NULL,
    email             text        NOT NULL,
    telefone          text,
    destino           text,
    periodo           text,
    qtd_viajantes     integer     CHECK (qtd_viajantes > 0),
    mensagem          text,
    consentimento_em  timestamptz NOT NULL,  -- LGPD: sem consentimento, sem registro
    criado_em         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX interesses_viagem_idx ON interesses (viagem_id);
CREATE INDEX interesses_criado_idx ON interesses (criado_em DESC);


-- Registro único: a PK é sempre TRUE, então só cabe uma linha.
CREATE TABLE configuracoes (
    id                     boolean     PRIMARY KEY DEFAULT true CHECK (id),
    whatsapp               text,
    email_contato          text,
    instagram              text,
    textos_institucionais  jsonb       NOT NULL DEFAULT '{}',
    perfil_daniella        jsonb       NOT NULL DEFAULT '{}',
    atualizado_em          timestamptz NOT NULL DEFAULT now()
);
CREATE TRIGGER configuracoes_atualizado_em BEFORE UPDATE ON configuracoes
    FOR EACH ROW EXECUTE FUNCTION set_atualizado_em();

INSERT INTO configuracoes DEFAULT VALUES;

import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'
import { api, ApiError, post } from '../lib/api'
import { useAdminAuth } from './auth'
import Campo from './Campo'
import { amanha, diasAntes, focarPrimeiroErro, formatarCentavos, parsePreco, reais, semErros } from './util'

type ViagemOpcao = { id: string; titulo: string; slug: string; status: string; saidas: number }
type SaidaAPI = {
  id: string
  viagem_id: string
  data_ida: string
  data_volta: string
  preco_centavos: number
  vagas_total: number
  vagas_ocupadas: number
  permite_integral: boolean
  permite_sinal: boolean
  sinal_percentual: number | null
  prazo_saldo_dias: number | null
  parcelas_max: number
  status: string
  viagem_titulo: string
  viagem_status: string
}

const inicial = {
  dataIda: '',
  dataVolta: '',
  preco: '',
  vagas: '',
  parcelas: '1',
  integral: true,
  sinal: false,
  sinalPct: '30',
  prazo: '30',
  status: 'aberta',
}

// nome do campo no formulário → chave(s) de erro devolvida(s) pelo backend
const chaveErro: Record<keyof typeof inicial, string[]> = {
  dataIda: ['data_ida', 'data_volta'],
  dataVolta: ['data_volta'],
  preco: ['preco_centavos'],
  vagas: ['vagas_total'],
  parcelas: ['parcelas_max'],
  integral: ['pagamento'],
  sinal: ['pagamento', 'sinal_percentual', 'prazo_saldo_dias'],
  sinalPct: ['sinal_percentual'],
  prazo: ['prazo_saldo_dias'],
  status: ['status'],
}

export default function CadastroSaida() {
  const { id } = useParams()
  const editando = Boolean(id)
  const { expirou } = useAdminAuth()
  const [params] = useSearchParams()

  const [viagens, setViagens] = useState<ViagemOpcao[] | null>(null)
  const [viagemId, setViagemId] = useState(params.get('viagem') ?? '')
  const [f, setF] = useState(inicial)
  // dados que só existem na edição
  const [original, setOriginal] = useState<SaidaAPI | null>(null)
  const [carregando, setCarregando] = useState(editando)
  const [naoEncontrada, setNaoEncontrada] = useState(false)

  const [erros, setErros] = useState<Record<string, string>>({})
  const [erroGeral, setErroGeral] = useState('')
  const [salvo, setSalvo] = useState('')
  const [enviando, setEnviando] = useState(false)
  const [criada, setCriada] = useState(false)
  const topo = useRef<HTMLHeadingElement>(null)

  // depois de um envio com erros, leva o foco ao primeiro campo com problema
  const [tentativa, setTentativa] = useState(0)
  useEffect(() => {
    if (tentativa > 0) focarPrimeiroErro()
  }, [tentativa])

  useEffect(() => {
    document.title = `${editando ? 'Editar saída' : 'Nova saída'} · Painel Rota 50`
  }, [editando])

  // cadastro: lista de viagens para escolher
  useEffect(() => {
    if (editando) return
    api<{ viagens: ViagemOpcao[] }>('/api/v1/admin/viagens')
      .then((r) => setViagens(r.viagens))
      .catch((e) => {
        if (e instanceof ApiError && e.status === 401) expirou()
        else setViagens([])
      })
  }, [editando, expirou])

  // edição: carrega a saída
  useEffect(() => {
    if (!id) return
    setCarregando(true)
    api<SaidaAPI>(`/api/v1/admin/saidas/${id}`)
      .then((s) => {
        setOriginal(s)
        setViagemId(s.viagem_id)
        setF({
          dataIda: s.data_ida,
          dataVolta: s.data_volta,
          preco: formatarCentavos(s.preco_centavos),
          vagas: String(s.vagas_total),
          parcelas: String(s.parcelas_max),
          integral: s.permite_integral,
          sinal: s.permite_sinal,
          sinalPct: String(s.sinal_percentual ?? 30),
          prazo: String(s.prazo_saldo_dias ?? 30),
          status: s.status,
        })
      })
      .catch((e) => {
        if (e instanceof ApiError && e.status === 401) expirou()
        else setNaoEncontrada(true)
      })
      .finally(() => setCarregando(false))
  }, [id, expirou])

  const set = <K extends keyof typeof inicial>(campo: K, valor: (typeof inicial)[K]) => {
    setSalvo('')
    setF((a) => ({ ...a, [campo]: valor }))
    setErros((e) => semErros(e, ...chaveErro[campo]))
  }

  const viagem = editando
    ? original && { id: original.viagem_id, titulo: original.viagem_titulo, status: original.viagem_status }
    : viagens?.find((v) => v.id === viagemId)
  const precoCentavos = parsePreco(f.preco)
  const pct = Number(f.sinalPct)
  const prazo = Number(f.prazo)
  // na edição, uma saída antiga pode manter a data; só uma data nova precisa ser futura
  const minIda = editando && f.dataIda === original?.data_ida ? undefined : amanha()

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setErros({})
    setErroGeral('')
    setSalvo('')

    if (f.preco && precoCentavos === null) {
      setErros({ preco_centavos: 'Valor inválido. Use o formato 24.900,00.' })
      setTentativa((t) => t + 1)
      return
    }

    const dados = {
      viagem_id: viagemId,
      data_ida: f.dataIda,
      data_volta: f.dataVolta,
      preco_centavos: precoCentavos ?? 0,
      vagas_total: Number(f.vagas) || 0,
      parcelas_max: Number(f.parcelas) || 1,
      permite_integral: f.integral,
      permite_sinal: f.sinal,
      sinal_percentual: f.sinal ? pct : null,
      prazo_saldo_dias: f.sinal ? prazo : null,
      status: f.status,
    }

    setEnviando(true)
    try {
      if (editando) {
        await api(`/api/v1/admin/saidas/${id}`, { method: 'PUT', body: JSON.stringify(dados) })
        setOriginal((o) => o && { ...o, data_ida: f.dataIda })
        setSalvo(
          original?.viagem_status === 'publicada'
            ? 'Alterações salvas. O site já mostra os dados novos.'
            : 'Alterações salvas.',
        )
        topo.current?.focus()
      } else {
        await post('/api/v1/admin/saidas', dados)
        setCriada(true)
        setViagens((vs) => vs?.map((v) => (v.id === viagemId ? { ...v, saidas: v.saidas + 1 } : v)) ?? null)
      }
      window.scrollTo({ top: 0 })
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) return expirou()
      if (err instanceof ApiError && err.status === 422) {
        setErros(err.campos)
        setTentativa((t) => t + 1)
      } else {
        setErroGeral(err instanceof ApiError ? err.message : 'Não foi possível salvar. Tente novamente.')
        topo.current?.focus()
      }
    } finally {
      setEnviando(false)
    }
  }

  if (carregando) return <p className="adm-carregando">Carregando saída…</p>

  if (naoEncontrada) {
    return (
      <section className="adm-pagina">
        <div className="adm-alerta">
          <p>Saída não encontrada. Ela pode ter sido removida ou o link está incorreto.</p>
          <Link className="btn btn-navy" to="/cadastro/viagens">
            Ver todas as viagens
          </Link>
        </div>
      </section>
    )
  }

  if (criada && viagem) {
    return (
      <section className="adm-pagina">
        <div className="adm-sucesso" role="status">
          <p className="eyebrow">Saída cadastrada</p>
          <h1>{viagem.titulo}</h1>
          <p>
            {viagem.status === 'publicada'
              ? 'A nova data já aparece no site.'
              : 'Esta viagem ainda está como rascunho, então a data não aparece no site até a viagem ser publicada.'}
          </p>
          <div className="adm-acoes">
            <button
              type="button"
              className="btn btn-navy"
              onClick={() => {
                setF({ ...inicial, preco: f.preco, vagas: f.vagas, parcelas: f.parcelas })
                setCriada(false)
              }}
            >
              Cadastrar outra data desta viagem
            </button>
            <Link className="btn btn-contorno-escuro" to={`/cadastro/viagem/${viagem.id}`}>
              Voltar para a viagem
            </Link>
          </div>
        </div>
      </section>
    )
  }

  return (
    <section className="adm-pagina">
      <header className="adm-pagina-cabecalho">
        {editando && original && (
          <Link className="adm-voltar" to={`/cadastro/viagem/${original.viagem_id}`}>
            ← {original.viagem_titulo}
          </Link>
        )}
        <h1 ref={topo} tabIndex={-1}>
          {editando ? 'Editar saída' : 'Nova saída'}
        </h1>
        <p>Cada saída é uma data de uma viagem, com preço, vagas e condições de pagamento próprias.</p>
      </header>

      {salvo && (
        <p className="adm-alerta adm-alerta-ok" role="status">
          {salvo}
        </p>
      )}
      {(erroGeral || Object.keys(erros).length > 0) && (
        <p className="adm-alerta adm-alerta-erro" role="alert">
          {erroGeral || 'Revise os campos destacados.'}
        </p>
      )}

      {!editando && viagens && viagens.length === 0 ? (
        <div className="adm-alerta">
          <p>Nenhuma viagem cadastrada ainda.</p>
          <Link className="btn btn-navy" to="/cadastro">
            Cadastrar a primeira viagem
          </Link>
        </div>
      ) : (
        <form onSubmit={onSubmit} noValidate className="adm-form">
          <fieldset className="adm-bloco">
            <legend>Viagem e datas</legend>

            {editando ? (
              <div className="adm-campo">
                <span className="adm-rotulo">Viagem</span>
                <p className="adm-valor">{original?.viagem_titulo}</p>
              </div>
            ) : (
              <Campo rotulo="Viagem" erro={erros.viagem_id}>
                <select
                  value={viagemId}
                  onChange={(e) => {
                    setViagemId(e.target.value)
                    setErros((er) => semErros(er, 'viagem_id'))
                  }}
                  required
                >
                  <option value="">{viagens ? 'Escolha a viagem' : 'Carregando…'}</option>
                  {viagens?.map((v) => (
                    <option key={v.id} value={v.id}>
                      {v.titulo}
                      {v.status === 'rascunho' ? ' (rascunho)' : ''}
                      {v.saidas > 0 ? ` · ${v.saidas} ${v.saidas === 1 ? 'saída' : 'saídas'}` : ''}
                    </option>
                  ))}
                </select>
              </Campo>
            )}
            {viagem?.status === 'rascunho' && (
              <p className="adm-aviso">Esta viagem está como rascunho: a saída só aparece no site quando ela for publicada.</p>
            )}

            <div className="adm-linha">
              <Campo rotulo="Data de ida" erro={erros.data_ida}>
                <input
                  type="date"
                  min={minIda}
                  value={f.dataIda}
                  onChange={(e) => set('dataIda', e.target.value)}
                  required
                />
              </Campo>
              <Campo rotulo="Data de volta" erro={erros.data_volta}>
                <input
                  type="date"
                  min={f.dataIda || amanha()}
                  value={f.dataVolta}
                  onChange={(e) => set('dataVolta', e.target.value)}
                  required
                />
              </Campo>
            </div>
          </fieldset>

          <fieldset className="adm-bloco">
            <legend>Preço e vagas</legend>
            {editando && original && original.vagas_ocupadas > 0 && (
              <p className="adm-aviso">
                {original.vagas_ocupadas} {original.vagas_ocupadas === 1 ? 'vaga já está reservada' : 'vagas já estão reservadas'}.
                Mudar o preço não altera o valor de reservas já feitas.
              </p>
            )}
            <div className="adm-linha adm-linha-3">
              <Campo rotulo="Preço por pessoa (R$)" erro={erros.preco_centavos}>
                <input
                  inputMode="decimal"
                  value={f.preco}
                  onChange={(e) => set('preco', e.target.value)}
                  onBlur={() => precoCentavos !== null && set('preco', formatarCentavos(precoCentavos))}
                  placeholder="24.900,00"
                  required
                />
              </Campo>
              <Campo
                rotulo="Total de vagas"
                erro={erros.vagas_total}
                dica={editando && original?.vagas_ocupadas ? `Mínimo: ${original.vagas_ocupadas}` : undefined}
              >
                <input
                  type="number"
                  min={Math.max(1, original?.vagas_ocupadas ?? 0)}
                  inputMode="numeric"
                  value={f.vagas}
                  onChange={(e) => set('vagas', e.target.value)}
                  required
                />
              </Campo>
              <Campo rotulo="Parcelas no cartão (máx.)" erro={erros.parcelas_max}>
                <input
                  type="number"
                  min={1}
                  max={24}
                  inputMode="numeric"
                  value={f.parcelas}
                  onChange={(e) => set('parcelas', e.target.value)}
                />
              </Campo>
            </div>
          </fieldset>

          <fieldset className="adm-bloco">
            <legend>Formas de pagamento</legend>
            {erros.pagamento && <p className="adm-erro">{erros.pagamento}</p>}

            <div className="adm-opcoes">
              <label className="adm-opcao">
                <input
                  type="checkbox"
                  checked={f.integral}
                  onChange={(e) => set('integral', e.target.checked)}
                />
                <span>
                  <strong>Pagamento integral</strong>
                  <small>O cliente paga o valor total na reserva.</small>
                </span>
              </label>
              <label className="adm-opcao">
                <input type="checkbox" checked={f.sinal} onChange={(e) => set('sinal', e.target.checked)} />
                <span>
                  <strong>Sinal + saldo</strong>
                  <small>Uma parte na reserva e o restante antes da viagem.</small>
                </span>
              </label>
            </div>

            {f.sinal && (
              <>
                <div className="adm-linha">
                  <Campo rotulo="Sinal (%)" erro={erros.sinal_percentual}>
                    <input
                      type="number"
                      min={1}
                      max={99}
                      value={f.sinalPct}
                      onChange={(e) => set('sinalPct', e.target.value)}
                    />
                  </Campo>
                  <Campo rotulo="Saldo vence quantos dias antes da ida?" erro={erros.prazo_saldo_dias}>
                    <input
                      type="number"
                      min={0}
                      value={f.prazo}
                      onChange={(e) => set('prazo', e.target.value)}
                    />
                  </Campo>
                </div>
                {precoCentavos && pct >= 1 && pct <= 99 ? (
                  <p className="adm-resumo">
                    Por pessoa: sinal de <strong>{reais(Math.round((precoCentavos * pct) / 100))}</strong> na
                    reserva e saldo de{' '}
                    <strong>{reais(precoCentavos - Math.round((precoCentavos * pct) / 100))}</strong>
                    {f.dataIda && prazo >= 0 ? (
                      <>
                        {' '}
                        até <strong>{diasAntes(f.dataIda, prazo)}</strong>
                      </>
                    ) : null}
                    .
                  </p>
                ) : null}
              </>
            )}
          </fieldset>

          <fieldset className="adm-bloco">
            <legend>Situação</legend>
            <Campo rotulo="Status da saída" erro={erros.status}>
              <select value={f.status} onChange={(e) => set('status', e.target.value)}>
                <option value="aberta">Aberta para reservas</option>
                <option value="esgotada">Esgotada</option>
                <option value="encerrada">Encerrada</option>
              </select>
            </Campo>
          </fieldset>

          <div className="adm-rodape-form">
            <button type="submit" className="btn btn-navy" disabled={enviando || (!editando && !viagens)}>
              {enviando ? 'Salvando…' : editando ? 'Salvar alterações' : 'Salvar saída'}
            </button>
          </div>
        </form>
      )}
    </section>
  )
}

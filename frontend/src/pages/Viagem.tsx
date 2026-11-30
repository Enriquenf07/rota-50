import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { api, ApiError } from '../lib/api'
import { faleConoscoHref, isExterno, useContato } from '../lib/contato'
import { duracaoDias, formatarPeriodo, formatarPreco } from '../lib/format'
import type { SaidaPublica, ViagemDetalhe } from '../lib/tipos'
import './Viagens.css'

type Estado = { tipo: 'carregando' } | { tipo: 'nao-encontrada' } | { tipo: 'erro' } | { tipo: 'ok'; v: ViagemDetalhe }

function dataCurta(iso: string, menosDias = 0) {
  const [a, m, d] = iso.split('-').map(Number)
  return new Date(a, m - 1, d - menosDias).toLocaleDateString('pt-BR')
}

/** "Pagamento integral ou sinal de 30% na reserva e saldo até 25/02/2027 · em até 10x no cartão" */
function condicoes(s: SaidaPublica) {
  const sinal =
    s.permite_sinal && s.sinal_percentual != null && s.prazo_saldo_dias != null
      ? `sinal de ${s.sinal_percentual}% na reserva e saldo até ${dataCurta(s.data_ida, s.prazo_saldo_dias)}`
      : ''
  let texto = s.permite_integral && sinal ? `Pagamento integral ou ${sinal}` : s.permite_integral ? 'Pagamento integral na reserva' : sinal.charAt(0).toUpperCase() + sinal.slice(1)
  if (s.parcelas_max > 1) texto += ` · em até ${s.parcelas_max}x no cartão`
  return texto
}

function Paragrafos({ texto }: { texto: string }) {
  return (
    <>
      {texto
        .split(/\n{2,}|\n/)
        .map((p) => p.trim())
        .filter(Boolean)
        .map((p, i) => (
          <p key={i}>{p}</p>
        ))}
    </>
  )
}

function linkProps(href: string) {
  return isExterno(href) ? { href, target: '_blank', rel: 'noopener noreferrer' } : { href }
}

export default function Viagem() {
  const { slug = '' } = useParams()
  const [estado, setEstado] = useState<Estado>({ tipo: 'carregando' })
  const contato = useContato()

  useEffect(() => {
    setEstado({ tipo: 'carregando' })
    api<ViagemDetalhe>(`/api/v1/viagens/${encodeURIComponent(slug)}`)
      .then((v) => setEstado({ tipo: 'ok', v }))
      .catch((e) => setEstado({ tipo: e instanceof ApiError && e.status === 404 ? 'nao-encontrada' : 'erro' }))
  }, [slug])

  useEffect(() => {
    if (estado.tipo !== 'ok') return
    const { v } = estado
    document.title = `${v.titulo} · Rota 50 Travel`
    const meta = document.querySelector('meta[name="description"]')
    const anterior = meta?.getAttribute('content') ?? ''
    if (v.descricao) meta?.setAttribute('content', v.descricao.slice(0, 160))
    return () => meta?.setAttribute('content', anterior)
  }, [estado])

  if (estado.tipo === 'carregando') {
    return (
      <div className="viagem-pagina">
        <div className="viagem-hero viagem-hero-carregando" aria-busy="true" aria-label="Carregando viagem" />
      </div>
    )
  }

  if (estado.tipo !== 'ok') {
    return (
      <div className="viagem-pagina viagem-aviso">
        <div className="container">
          <p className="eyebrow">{estado.tipo === 'erro' ? 'Algo deu errado' : 'Viagem não encontrada'}</p>
          <h1>
            {estado.tipo === 'erro'
              ? 'Não conseguimos carregar esta viagem agora.'
              : 'Esta viagem não está mais disponível.'}
          </h1>
          <p>
            {estado.tipo === 'erro'
              ? 'Tente novamente em instantes.'
              : 'Ela pode ter sido encerrada ou o endereço mudou. Veja as viagens que estão com datas abertas.'}
          </p>
          <Link className="btn btn-navy" to="/viagens">
            Ver todas as viagens
          </Link>
        </div>
      </div>
    )
  }

  const { v } = estado
  const local = [v.regiao, v.pais].filter(Boolean).join(', ')
  const abertas = v.saidas.filter((s) => s.status === 'aberta')
  const precoMin = abertas.length ? Math.min(...abertas.map((s) => s.preco_centavos)) : null
  const duracao = v.saidas[0] ? duracaoDias(v.saidas[0].data_ida, v.saidas[0].data_volta) : v.roteiro.length || null

  const interesse = (s?: SaidaPublica) =>
    faleConoscoHref(
      contato,
      s
        ? `Olá! Tenho interesse na viagem "${v.titulo}", saída de ${formatarPeriodo(s.data_ida, s.data_volta)}. Podemos conversar?`
        : `Olá! Tenho interesse na viagem "${v.titulo}". Gostaria de saber quando haverá novas datas.`,
    )

  return (
    <article className="viagem-pagina">
      {/* ---------- topo ---------- */}
      <header className="viagem-hero">
        {v.capa_url && <img className="viagem-hero-foto" src={v.capa_url} alt={v.capa_alt ?? ''} />}
        <div className="viagem-hero-veu" aria-hidden="true" />
        <div className="container viagem-hero-conteudo">
          <Link to="/viagens" className="viagem-voltar">
            ← Todas as viagens
          </Link>
          {v.categoria && <p className="eyebrow eyebrow-dourado">{v.categoria}</p>}
          <h1>{v.titulo}</h1>
          <ul className="viagem-fatos">
            <li>{local}</li>
            {duracao && <li>{duracao} dias</li>}
            {precoMin != null && <li>A partir de {formatarPreco(precoMin)} por pessoa</li>}
          </ul>
          <a className="btn btn-dourado viagem-hero-cta" href="#datas">
            Ver datas e preços
          </a>
        </div>
      </header>

      <div className="container viagem-corpo">
        {/* ---------- conteúdo ---------- */}
        <div className="viagem-conteudo">
          {v.descricao && (
            <section aria-labelledby="sobre">
              <h2 id="sobre">Sobre a viagem</h2>
              <div className="viagem-texto viagem-texto-destaque">
                <Paragrafos texto={v.descricao} />
              </div>
            </section>
          )}

          {v.roteiro.length > 0 && (
            <section aria-labelledby="roteiro">
              <h2 id="roteiro">Roteiro dia a dia</h2>
              <ol className="roteiro">
                {v.roteiro.map((d) => (
                  <li key={d.dia}>
                    <span className="roteiro-dia">Dia {d.dia}</span>
                    <div>
                      <h3>{d.titulo}</h3>
                      {d.descricao && (
                        <div className="viagem-texto">
                          <Paragrafos texto={d.descricao} />
                        </div>
                      )}
                    </div>
                  </li>
                ))}
              </ol>
            </section>
          )}

          {(v.hospedagem || v.transporte) && (
            <section className="viagem-logistica" aria-label="Hospedagem e transporte">
              {v.hospedagem && (
                <div>
                  <h2>Hospedagem</h2>
                  <div className="viagem-texto">
                    <Paragrafos texto={v.hospedagem} />
                  </div>
                </div>
              )}
              {v.transporte && (
                <div>
                  <h2>Transporte</h2>
                  <div className="viagem-texto">
                    <Paragrafos texto={v.transporte} />
                  </div>
                </div>
              )}
            </section>
          )}

          {(v.incluso.length > 0 || v.nao_incluso.length > 0) && (
            <section className="viagem-inclusos" aria-label="O que está incluso">
              {v.incluso.length > 0 && (
                <div>
                  <h2>O que está incluso</h2>
                  <ul className="lista-check">
                    {v.incluso.map((i) => (
                      <li key={i}>{i}</li>
                    ))}
                  </ul>
                </div>
              )}
              {v.nao_incluso.length > 0 && (
                <div>
                  <h2>O que não está incluso</h2>
                  <ul className="lista-x">
                    {v.nao_incluso.map((i) => (
                      <li key={i}>{i}</li>
                    ))}
                  </ul>
                </div>
              )}
            </section>
          )}
        </div>

        {/* ---------- datas ---------- */}
        <aside id="datas" className="viagem-datas" aria-labelledby="datas-titulo">
          <h2 id="datas-titulo">{v.saidas.length > 1 ? 'Próximas saídas' : 'Próxima saída'}</h2>

          {v.saidas.length === 0 ? (
            <div className="saida">
              <p>Novas datas em breve.</p>
              <a className="btn btn-navy" {...linkProps(interesse())}>
                Quero ser avisado(a)
              </a>
            </div>
          ) : (
            <ul className="saidas">
              {v.saidas.map((s) => {
                const esgotada = s.status === 'esgotada'
                return (
                  <li key={s.id} className={`saida ${esgotada ? 'saida-esgotada' : ''}`}>
                    <p className="saida-datas">{formatarPeriodo(s.data_ida, s.data_volta)}</p>
                    <p className="saida-duracao">{duracaoDias(s.data_ida, s.data_volta)} dias</p>
                    <p className="saida-preco">
                      <strong>{formatarPreco(s.preco_centavos)}</strong> por pessoa
                    </p>
                    {esgotada ? (
                      <p className="saida-status">Esgotada</p>
                    ) : (
                      <>
                        {s.vagas_restantes <= 5 && (
                          <p className="saida-status">
                            {s.vagas_restantes === 1 ? 'Última vaga' : `Últimas ${s.vagas_restantes} vagas`}
                          </p>
                        )}
                        <p className="saida-condicoes">{condicoes(s)}</p>
                        <a className="btn btn-navy" {...linkProps(interesse(s))}>
                          Tenho interesse nesta data
                        </a>
                      </>
                    )}
                  </li>
                )
              })}
            </ul>
          )}
          <p className="viagem-datas-nota">Sem compromisso: a gente conversa com calma antes de qualquer reserva.</p>
        </aside>
      </div>
    </article>
  )
}

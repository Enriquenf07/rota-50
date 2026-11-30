import { useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { api } from '../lib/api'
import { faleConoscoHref, isExterno, useContato } from '../lib/contato'
import { formatarMes } from '../lib/format'
import type { ViagemResumo } from '../lib/tipos'
import TripCard from '../components/TripCard'
import './Home.css'
import './Viagens.css'

type Ordem = 'datas' | 'preco'

const semAcento = (t: string) =>
  t
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()

const unicos = (xs: (string | null)[]) =>
  [...new Set(xs.filter((x): x is string => Boolean(x)))].sort((a, b) => a.localeCompare(b, 'pt-BR'))

export default function Viagens() {
  const [viagens, setViagens] = useState<ViagemResumo[] | null>(null)
  const [erro, setErro] = useState(false)
  // filtros ficam na URL: dá para compartilhar uma busca (ex.: /viagens?pais=Japão)
  const [params, setParams] = useSearchParams()
  const contato = useContato()

  const busca = params.get('busca') ?? ''
  const categoria = params.get('categoria') ?? ''
  const pais = params.get('pais') ?? ''
  const mes = params.get('mes') ?? ''
  const ordem: Ordem = params.get('ordem') === 'preco' ? 'preco' : 'datas'

  useEffect(() => {
    document.title = 'Viagens · Rota 50 Travel'
    api<{ viagens: ViagemResumo[] }>('/api/v1/viagens?limite=50')
      .then((r) => setViagens(r.viagens))
      .catch(() => setErro(true))
  }, [])

  function setFiltro(chave: string, valor: string) {
    setParams(
      (p) => {
        const novo = new URLSearchParams(p)
        if (valor) novo.set(chave, valor)
        else novo.delete(chave)
        return novo
      },
      { replace: true },
    )
  }

  const opcoes = useMemo(() => {
    const vs = viagens ?? []
    return {
      categorias: unicos(vs.map((v) => v.categoria)),
      paises: unicos(vs.map((v) => v.pais)),
      meses: [...new Set(vs.flatMap((v) => v.meses_saida))].sort(),
    }
  }, [viagens])

  const resultado = useMemo(() => {
    if (!viagens) return []
    const termo = semAcento(busca.trim())
    const filtradas = viagens.filter(
      (v) =>
        (!termo || semAcento(`${v.titulo} ${v.pais} ${v.regiao ?? ''} ${v.categoria ?? ''}`).includes(termo)) &&
        (!categoria || v.categoria === categoria) &&
        (!pais || v.pais === pais) &&
        (!mes || v.meses_saida.includes(mes)),
    )
    if (ordem === 'preco') {
      // sem preço (sem saída aberta) vai para o fim
      return [...filtradas].sort(
        (a, b) => (a.preco_min_centavos ?? Infinity) - (b.preco_min_centavos ?? Infinity),
      )
    }
    return filtradas // a API já devolve por data da próxima saída
  }, [viagens, busca, categoria, pais, mes, ordem])

  const temFiltro = Boolean(busca || categoria || pais || mes)
  const fale = faleConoscoHref(contato, 'Olá! Procurei no site da Rota 50 e não encontrei a viagem que eu queria. Podemos conversar?')

  return (
    <div className="viagens-pagina">
      <header className="viagens-topo">
        <div className="container">
          <p className="eyebrow eyebrow-dourado">Viagens e experiências</p>
          <h1>Para onde você quer ir?</h1>
          <p>
            Roteiros em pequenos grupos, com tempo para conhecer cada lugar de verdade. Use os filtros
            para encontrar a sua próxima viagem.
          </p>
        </div>
      </header>

      <div className="container viagens-conteudo">
        <form className="filtros" role="search" onSubmit={(e) => e.preventDefault()} aria-label="Filtrar viagens">
          <div className="filtro filtro-busca">
            <label htmlFor="f-busca">Buscar</label>
            <input
              id="f-busca"
              type="search"
              value={busca}
              onChange={(e) => setFiltro('busca', e.target.value)}
              placeholder="Destino, país ou tipo de viagem"
            />
          </div>

          <div className="filtro">
            <label htmlFor="f-categoria">Tipo de viagem</label>
            <select id="f-categoria" value={categoria} onChange={(e) => setFiltro('categoria', e.target.value)}>
              <option value="">Todos</option>
              {opcoes.categorias.map((c) => (
                <option key={c}>{c}</option>
              ))}
            </select>
          </div>

          <div className="filtro">
            <label htmlFor="f-pais">País</label>
            <select id="f-pais" value={pais} onChange={(e) => setFiltro('pais', e.target.value)}>
              <option value="">Todos</option>
              {opcoes.paises.map((p) => (
                <option key={p}>{p}</option>
              ))}
            </select>
          </div>

          <div className="filtro">
            <label htmlFor="f-mes">Mês da saída</label>
            <select id="f-mes" value={mes} onChange={(e) => setFiltro('mes', e.target.value)}>
              <option value="">Qualquer mês</option>
              {opcoes.meses.map((m) => (
                <option key={m} value={m}>
                  {formatarMes(m)}
                </option>
              ))}
            </select>
          </div>

          <div className="filtro">
            <label htmlFor="f-ordem">Ordenar por</label>
            <select id="f-ordem" value={ordem} onChange={(e) => setFiltro('ordem', e.target.value === 'preco' ? 'preco' : '')}>
              <option value="datas">Próximas datas</option>
              <option value="preco">Menor preço</option>
            </select>
          </div>
        </form>

        <div className="viagens-resumo" aria-live="polite">
          {viagens && (
            <p>
              {resultado.length === 0
                ? 'Nenhuma viagem encontrada'
                : `${resultado.length} ${resultado.length === 1 ? 'viagem encontrada' : 'viagens encontradas'}`}
            </p>
          )}
          {temFiltro && (
            <button type="button" className="link-btn" onClick={() => setParams({}, { replace: true })}>
              Limpar filtros
            </button>
          )}
        </div>

        {!viagens && !erro && (
          <div className="viagens-grid" aria-busy="true" aria-label="Carregando viagens">
            {[0, 1, 2].map((i) => (
              <div key={i} className="trip-card trip-card-esqueleto" />
            ))}
          </div>
        )}

        {erro && (
          <div className="viagens-vazio">
            <h2>Não conseguimos carregar as viagens agora.</h2>
            <p>Tente novamente em instantes.</p>
            <button type="button" className="btn btn-navy" onClick={() => location.reload()}>
              Tentar de novo
            </button>
          </div>
        )}

        {viagens && resultado.length > 0 && (
          <div className="viagens-grid">
            {resultado.map((v) => (
              <TripCard key={v.slug} viagem={v} nivelTitulo="h2" />
            ))}
          </div>
        )}

        {viagens && resultado.length === 0 && (
          <div className="viagens-vazio">
            <h2>{temFiltro ? 'Nenhuma viagem com esses filtros' : 'Estamos preparando os próximos roteiros'}</h2>
            <p>
              {temFiltro
                ? 'Tente outra combinação ou fale com a gente: podemos contar o que está a caminho.'
                : 'Converse com a gente para saber em primeira mão quais destinos estão a caminho.'}
            </p>
            <div className="viagens-vazio-acoes">
              {temFiltro && (
                <button type="button" className="btn btn-navy" onClick={() => setParams({}, { replace: true })}>
                  Ver todas as viagens
                </button>
              )}
              <a
                className={`btn ${temFiltro ? 'btn-contorno-escuro' : 'btn-navy'}`}
                href={fale}
                {...(isExterno(fale) ? { target: '_blank', rel: 'noopener noreferrer' } : {})}
              >
                Fale com a Rota 50
              </a>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

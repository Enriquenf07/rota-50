import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../lib/api'
import { faleConoscoHref, isExterno, useContato } from '../lib/contato'
import type { ViagemResumo } from '../lib/tipos'
import { imagens } from '../content/imagens'
import { depoimentos } from '../content/depoimentos'
import TripCard from '../components/TripCard'
import './Home.css'

type EstadoViagens =
  | { tipo: 'carregando' }
  | { tipo: 'erro' }
  | { tipo: 'ok'; viagens: ViagemResumo[] }

const diferenciais = [
  {
    titulo: 'Grupos pequenos',
    texto:
      'Poucas pessoas por saída. Todos se conhecem pelo nome, há espaço para conversar com calma e as amizades acontecem naturalmente.',
  },
  {
    titulo: 'Curadoria autoral',
    texto:
      'Cada roteiro é desenhado com cuidado: hospedagens bem localizadas, experiências que valem o seu tempo e nada colocado só para encher a agenda.',
  },
  {
    titulo: 'Presença humana',
    texto:
      'Você fala com pessoas, não com robôs. Da primeira conversa à volta para casa, sabe exatamente a quem recorrer.',
  },
  {
    titulo: 'Transparência',
    texto:
      'O que está incluso, o que não está e como funciona cada pagamento, explicado com clareza antes de você decidir.',
  },
]

function linkProps(href: string) {
  return isExterno(href) ? { href, target: '_blank', rel: 'noopener noreferrer' } : { href }
}

export default function Home() {
  const contato = useContato()
  const fale = faleConoscoHref(contato)
  const [estado, setEstado] = useState<EstadoViagens>({ tipo: 'carregando' })

  useEffect(() => {
    api<{ viagens: ViagemResumo[] }>('/api/v1/viagens?limite=6')
      .then((r) => setEstado({ tipo: 'ok', viagens: r.viagens }))
      .catch(() => setEstado({ tipo: 'erro' }))
  }, [])

  return (
    <>
      {/* ---------- HERO ---------- */}
      <section className="hero" aria-labelledby="hero-titulo">
        <img
          className="hero-foto"
          src={imagens.hero.src}
          srcSet={imagens.hero.srcSet}
          sizes="100vw"
          alt={imagens.hero.alt}
          {...{ fetchpriority: 'high' }}
        />
        <div className="hero-veu" aria-hidden="true" />
        <div className="container hero-conteudo">
          <p className="hero-eyebrow">Expedições em pequenos grupos</p>
          <h1 id="hero-titulo">O mundo ainda tem muito para você descobrir.</h1>
          <p className="hero-sub">
            Viagens de experiência com curadoria autoral, grupos pequenos e gente de verdade ao seu
            lado. Uma nova forma de viver o mundo, no seu ritmo.
          </p>
          <div className="hero-acoes">
            <a className="btn btn-dourado" href="#viagens">
              Conheça nossas viagens
            </a>
            <a className="btn btn-contorno-claro" {...linkProps(fale)}>
              Fale com a Rota 50
            </a>
          </div>
        </div>
      </section>

      {/* ---------- VIAGENS ---------- */}
      <section id="viagens" className="secao" aria-labelledby="viagens-titulo">
        <div className="container">
          <header className="secao-cabecalho">
            <p className="eyebrow">Viagens e experiências</p>
            <h2 id="viagens-titulo">Próximas viagens</h2>
            <p className="secao-intro">
              Roteiros pensados para quem quer conhecer um lugar de verdade — com tempo, conforto e
              boa companhia.
            </p>
          </header>

          {estado.tipo === 'carregando' && (
            <div className="viagens-grid" aria-busy="true" aria-label="Carregando viagens">
              {[0, 1, 2].map((i) => (
                <div key={i} className="trip-card trip-card-esqueleto" />
              ))}
            </div>
          )}

          {estado.tipo === 'ok' && estado.viagens.length > 0 && (
            <>
              <div className="viagens-grid">
                {estado.viagens.map((v) => (
                  <TripCard key={v.slug} viagem={v} />
                ))}
              </div>
              <div className="viagens-todas">
                <Link className="btn btn-contorno-escuro" to="/viagens">
                  Ver todas as viagens
                </Link>
              </div>
            </>
          )}

          {(estado.tipo === 'erro' || (estado.tipo === 'ok' && estado.viagens.length === 0)) && (
            <div className="viagens-vazio">
              <h3>
                {estado.tipo === 'erro'
                  ? 'Não conseguimos carregar as viagens agora.'
                  : 'Estamos preparando os próximos roteiros.'}
              </h3>
              <p>
                {estado.tipo === 'erro'
                  ? 'Tente novamente em instantes ou fale diretamente com a gente — será um prazer contar o que vem por aí.'
                  : 'Converse com a gente para saber em primeira mão quais destinos estão a caminho.'}
              </p>
              <a className="btn btn-navy" {...linkProps(fale)}>
                Fale com a Rota 50
              </a>
            </div>
          )}
        </div>
      </section>

      {/* ---------- DIFERENCIAIS ---------- */}
      <section id="diferenciais" className="secao secao-clara" aria-labelledby="diferenciais-titulo">
        <div className="container">
          <header className="secao-cabecalho">
            <p className="eyebrow">Por que a Rota 50</p>
            <h2 id="diferenciais-titulo">Viajar bem é viajar acompanhado de cuidado</h2>
          </header>

          <ul className="diferenciais">
            {diferenciais.map((d, i) => (
              <li key={d.titulo}>
                <span className="diferencial-numero" aria-hidden="true">
                  {String(i + 1).padStart(2, '0')}
                </span>
                <h3>{d.titulo}</h3>
                <p>{d.texto}</p>
              </li>
            ))}
          </ul>
        </div>
      </section>

      {/* ---------- FILOSOFIA ---------- */}
      <section id="filosofia" className="filosofia" aria-labelledby="filosofia-titulo">
        <div className="filosofia-foto">
          <img
            src={imagens.filosofia.src}
            srcSet={imagens.filosofia.srcSet}
            sizes="(max-width: 900px) 100vw, 50vw"
            alt={imagens.filosofia.alt}
            loading="lazy"
          />
        </div>
        <div className="filosofia-texto">
          <p className="eyebrow eyebrow-dourado">Nossa filosofia</p>
          <h2 id="filosofia-titulo">No seu ritmo.</h2>
          <p>
            Viajar bem não é ver tudo. É ter tempo para o café sem pressa, para a conversa que se
            estende e para voltar àquela rua que chamou a sua atenção.
          </p>
          <p>
            Nossos roteiros alternam dias mais intensos com momentos de pausa, priorizam
            deslocamentos confortáveis e deixam espaço para o inesperado. A viagem se adapta a você
            — não o contrário.
          </p>
          <blockquote className="filosofia-citacao">
            “Uma nova forma de viver o mundo, no seu ritmo.”
          </blockquote>
        </div>
      </section>

      {/* ---------- DEPOIMENTOS (só com depoimentos reais) ---------- */}
      {depoimentos.length > 0 && (
        <section className="secao" aria-labelledby="depoimentos-titulo">
          <div className="container">
            <header className="secao-cabecalho">
              <p className="eyebrow">Quem viajou com a gente</p>
              <h2 id="depoimentos-titulo">Histórias de viagem</h2>
            </header>
            <ul className="depoimentos">
              {depoimentos.map((d) => (
                <li key={d.nome}>
                  <figure>
                    <blockquote>“{d.texto}”</blockquote>
                    <figcaption>
                      <strong>{d.nome}</strong>
                      {d.detalhe && <span>{d.detalhe}</span>}
                    </figcaption>
                  </figure>
                </li>
              ))}
            </ul>
          </div>
        </section>
      )}

      {/* ---------- CHAMADA FINAL ---------- */}
      <section className="cta-final" aria-labelledby="cta-titulo">
        <div className="container cta-final-inner">
          <h2 id="cta-titulo">Sua próxima viagem pode começar com uma conversa.</h2>
          <p>
            Conheça as próximas saídas, tire suas dúvidas com calma e descubra o roteiro que combina
            com você.
          </p>
          <div className="cta-final-acoes">
            <a className="btn btn-navy" href="#viagens">
              Conheça as próximas viagens
            </a>
            <a className="btn btn-contorno-claro" {...linkProps(fale)}>
              Fale com a Rota 50
            </a>
          </div>
        </div>
      </section>
    </>
  )
}

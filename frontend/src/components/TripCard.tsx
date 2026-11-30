import { Link } from 'react-router-dom'
import { duracaoDias, formatarPeriodo, formatarPreco } from '../lib/format'
import type { ViagemResumo } from '../lib/tipos'

type Props = {
  viagem: ViagemResumo
  /** título como h2 (página de viagens) ou h3 (dentro de uma seção da home) */
  nivelTitulo?: 'h2' | 'h3'
}

// O card inteiro é clicável (o link do título se estende sobre ele), mas para
// leitores de tela é um único link com o nome da viagem.
export default function TripCard({ viagem, nivelTitulo = 'h3' }: Props) {
  const s = viagem.proxima_saida
  const local = [viagem.regiao, viagem.pais].filter(Boolean).join(', ')
  const preco = viagem.preco_min_centavos ?? s?.preco_centavos
  const Titulo = nivelTitulo
  const outrasDatas = viagem.meses_saida.length > 1

  return (
    <article className="trip-card">
      <div className="trip-card-imagem">
        {viagem.capa_url ? (
          <img src={viagem.capa_url} alt={viagem.capa_alt ?? ''} loading="lazy" />
        ) : (
          <div className="trip-card-sem-foto" aria-hidden="true">
            {viagem.pais}
          </div>
        )}
        {s && s.vagas_restantes > 0 && s.vagas_restantes <= 5 && (
          <span className="trip-card-selo">
            {s.vagas_restantes === 1 ? 'Última vaga' : `Últimas ${s.vagas_restantes} vagas`}
          </span>
        )}
      </div>

      <div className="trip-card-corpo">
        {viagem.categoria && <p className="eyebrow">{viagem.categoria}</p>}
        <Titulo className="trip-card-titulo">
          <Link to={`/viagens/${viagem.slug}`} className="trip-card-link">
            {viagem.titulo}
          </Link>
        </Titulo>
        <p className="trip-card-local">{local}</p>

        {s ? (
          <dl className="trip-card-info">
            <div>
              <dt>{outrasDatas ? 'Próxima saída' : 'Saída'}</dt>
              <dd>
                {formatarPeriodo(s.data_ida, s.data_volta)}
                <span className="trip-card-duracao"> · {duracaoDias(s.data_ida, s.data_volta)} dias</span>
                {outrasDatas && <span className="trip-card-mais"> e outras datas</span>}
              </dd>
            </div>
            {preco != null && (
              <div>
                <dt>A partir de</dt>
                <dd>
                  <strong>{formatarPreco(preco)}</strong> por pessoa
                </dd>
              </div>
            )}
          </dl>
        ) : (
          <p className="trip-card-info-vazia">Novas datas em breve.</p>
        )}

        <span className="trip-card-cta" aria-hidden="true">
          Ver roteiro completo →
        </span>
      </div>
    </article>
  )
}

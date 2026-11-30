import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, ApiError } from '../lib/api'
import { useAdminAuth } from './auth'

type Viagem = {
  id: string
  titulo: string
  slug: string
  pais: string
  status: 'rascunho' | 'publicada'
  saidas: number
  proxima_saida: string | null
  atualizado_em: string
}

const dataCurta = (iso: string) => {
  const [a, m, d] = iso.split('-').map(Number)
  return new Date(a, m - 1, d).toLocaleDateString('pt-BR')
}

export default function ListaViagens() {
  const { expirou } = useAdminAuth()
  const [viagens, setViagens] = useState<Viagem[] | null>(null)
  const [erro, setErro] = useState('')
  const [busca, setBusca] = useState('')

  useEffect(() => {
    document.title = 'Viagens · Painel Rota 50'
    api<{ viagens: Viagem[] }>('/api/v1/admin/viagens')
      .then((r) => setViagens(r.viagens))
      .catch((e) => {
        if (e instanceof ApiError && e.status === 401) expirou()
        else setErro('Não foi possível carregar as viagens.')
      })
  }, [expirou])

  const filtradas = useMemo(() => {
    const termo = busca.trim().toLowerCase()
    if (!termo || !viagens) return viagens
    return viagens.filter((v) => `${v.titulo} ${v.pais}`.toLowerCase().includes(termo))
  }, [viagens, busca])

  return (
    <section className="adm-pagina adm-pagina-larga">
      <header className="adm-pagina-cabecalho adm-cabecalho-acoes">
        <div>
          <h1>Viagens</h1>
          <p>Clique em uma viagem para editar os dados e ver as saídas.</p>
        </div>
        <Link className="btn btn-navy" to="/cadastro">
          + Nova viagem
        </Link>
      </header>

      {erro && (
        <p className="adm-alerta adm-alerta-erro" role="alert">
          {erro}
        </p>
      )}

      {!viagens && !erro && <p className="adm-carregando">Carregando…</p>}

      {viagens && viagens.length === 0 && (
        <div className="adm-alerta">
          <p>Nenhuma viagem cadastrada ainda.</p>
          <Link className="btn btn-navy" to="/cadastro">
            Cadastrar a primeira viagem
          </Link>
        </div>
      )}

      {viagens && viagens.length > 0 && (
        <>
          {viagens.length > 5 && (
            <div className="adm-campo adm-busca">
              <label htmlFor="busca">Buscar viagem</label>
              <input
                id="busca"
                type="search"
                value={busca}
                onChange={(e) => setBusca(e.target.value)}
                placeholder="Título ou país"
              />
            </div>
          )}

          <ul className="adm-lista adm-lista-viagens">
            {filtradas?.map((v) => (
              <li key={v.id}>
                <div>
                  <Link to={`/cadastro/viagem/${v.id}`} className="adm-lista-titulo">
                    {v.titulo}
                  </Link>
                  <span>
                    {v.pais} ·{' '}
                    {v.saidas === 0
                      ? 'sem saídas'
                      : `${v.saidas} ${v.saidas === 1 ? 'saída' : 'saídas'}`}
                    {v.proxima_saida && ` · próxima em ${dataCurta(v.proxima_saida)}`}
                  </span>
                </div>
                <span className={`adm-selo adm-selo-${v.status}`}>
                  {v.status === 'publicada' ? 'Publicada' : 'Rascunho'}
                </span>
                <Link to={`/cadastro/viagem/${v.id}`} aria-hidden="true" tabIndex={-1}>
                  Editar
                </Link>
              </li>
            ))}
          </ul>
          {filtradas?.length === 0 && <p className="adm-dica">Nenhuma viagem encontrada para “{busca}”.</p>}
        </>
      )}
    </section>
  )
}

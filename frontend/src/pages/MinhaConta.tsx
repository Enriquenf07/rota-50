import { useEffect, useState } from 'react'
import { Link, Navigate } from 'react-router-dom'
import { api, ApiError, post } from '../lib/api'
import './Conta.css'

type Cliente = { id: string; nome: string; email: string }

type Estado = { tipo: 'carregando' } | { tipo: 'anonimo' } | { tipo: 'erro' } | { tipo: 'ok'; cliente: Cliente }

export default function MinhaConta() {
  const [estado, setEstado] = useState<Estado>({ tipo: 'carregando' })

  useEffect(() => {
    document.title = 'Minha conta · Rota 50 Travel'
    api<{ cliente: Cliente }>('/api/v1/cliente/me')
      .then((r) => setEstado({ tipo: 'ok', cliente: r.cliente }))
      .catch((e) => setEstado(e instanceof ApiError && e.status === 401 ? { tipo: 'anonimo' } : { tipo: 'erro' }))
  }, [])

  async function sair() {
    await post('/api/v1/cliente/logout').catch(() => undefined)
    setEstado({ tipo: 'anonimo' })
  }

  if (estado.tipo === 'anonimo') return <Navigate to="/entrar" replace />

  if (estado.tipo === 'carregando') {
    return (
      <section className="conta">
        <p className="conta-carregando">Carregando…</p>
      </section>
    )
  }

  if (estado.tipo === 'erro') {
    return (
      <section className="conta">
        <div className="conta-card" role="alert">
          <h1>Não foi possível carregar sua conta</h1>
          <p>Tente novamente em instantes.</p>
          <button type="button" className="btn btn-navy conta-btn" onClick={() => location.reload()}>
            Tentar de novo
          </button>
        </div>
      </section>
    )
  }

  const { cliente } = estado
  const primeiroNome = cliente.nome.split(' ')[0]

  return (
    <section className="conta conta-larga">
      <header className="conta-cabecalho">
        <div>
          <p className="eyebrow">Minha conta</p>
          <h1>Olá, {primeiroNome}</h1>
        </div>
        <button type="button" className="btn btn-contorno-escuro" onClick={sair}>
          Sair
        </button>
      </header>

      <div className="conta-grade">
        <section className="conta-card conta-bloco" aria-labelledby="reservas-titulo">
          <h2 id="reservas-titulo">Minhas reservas</h2>
          <p>Você ainda não tem reservas. Quando reservar uma viagem, ela aparece aqui com os pagamentos e os dados dos viajantes.</p>
          <Link className="btn btn-navy" to="/#viagens">
            Conhecer as próximas viagens
          </Link>
        </section>

        <section className="conta-card conta-bloco" aria-labelledby="dados-titulo">
          <h2 id="dados-titulo">Meus dados</h2>
          <dl className="conta-dados">
            <div>
              <dt>Nome</dt>
              <dd>{cliente.nome}</dd>
            </div>
            <div>
              <dt>E-mail</dt>
              <dd>{cliente.email}</dd>
            </div>
          </dl>
        </section>
      </div>
    </section>
  )
}

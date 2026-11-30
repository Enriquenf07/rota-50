import { useState, type FormEvent } from 'react'
import { Navigate, useLocation } from 'react-router-dom'
import Logo from '../components/Logo'
import { ApiError } from '../lib/api'
import { useAdminAuth } from './auth'

export default function LoginPage() {
  const { estado, entrar } = useAdminAuth()
  const location = useLocation()
  const destino = (location.state as { de?: string } | null)?.de ?? '/cadastro'

  const [email, setEmail] = useState('')
  const [senha, setSenha] = useState('')
  const [erro, setErro] = useState('')
  const [enviando, setEnviando] = useState(false)

  if (estado.status === 'logado') return <Navigate to={destino} replace />

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setErro('')
    setEnviando(true)
    try {
      await entrar(email, senha)
    } catch (err) {
      setErro(err instanceof ApiError ? err.message : 'Não foi possível entrar. Tente novamente.')
      setSenha('')
    } finally {
      setEnviando(false)
    }
  }

  return (
    <div className="adm-login">
      <div className="adm-login-marca">
        <Logo tom="claro" />
      </div>

      <form className="adm-login-card" onSubmit={onSubmit} noValidate>
        <h1>Entrar no painel</h1>
        <p className="adm-login-sub">Acesso restrito à equipe da Rota 50 Travel.</p>

        {erro && (
          <p className="adm-alerta adm-alerta-erro" role="alert">
            {erro}
          </p>
        )}

        <div className="adm-campo">
          <label htmlFor="email">E-mail</label>
          <input
            id="email"
            type="email"
            autoComplete="username"
            required
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            autoFocus
          />
        </div>

        <div className="adm-campo">
          <label htmlFor="senha">Senha</label>
          <input
            id="senha"
            type="password"
            autoComplete="current-password"
            required
            value={senha}
            onChange={(e) => setSenha(e.target.value)}
          />
        </div>

        <button
          type="submit"
          className="btn btn-navy adm-btn-largo"
          disabled={enviando || !email || !senha || estado.status === 'carregando'}
        >
          {enviando ? 'Entrando…' : 'Entrar'}
        </button>
      </form>
    </div>
  )
}

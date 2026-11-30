import { Link, Navigate, NavLink, Outlet, useLocation } from 'react-router-dom'
import Logo from '../components/Logo'
import { useAdminAuth } from './auth'

// Layout das páginas protegidas: exige login.
export default function AdminLayout() {
  const { estado, sair } = useAdminAuth()
  const location = useLocation()

  if (estado.status === 'carregando') {
    return <p className="adm-carregando">Carregando…</p>
  }
  if (estado.status === 'anonimo') {
    return <Navigate to="/admin" replace state={{ de: location.pathname + location.search }} />
  }

  return (
    <>
      <a className="skip-link" href="#adm-conteudo">
        Pular para o conteúdo
      </a>
      <header className="adm-header">
        <div className="adm-header-inner">
          <Link to="/cadastro" className="adm-logo" aria-label="Painel Rota 50">
            <Logo tom="claro" />
            <span className="adm-logo-tag">Painel</span>
          </Link>

          <nav aria-label="Painel" className="adm-nav">
            <NavLink
              to="/cadastro/viagens"
              className={({ isActive }) =>
                isActive || /^\/cadastro\/(viagem|saida)\/[^/]+$/.test(location.pathname) ? 'active' : ''
              }
            >
              Viagens
            </NavLink>
            <NavLink to="/cadastro" end>
              Nova viagem
            </NavLink>
            <NavLink to="/cadastro/saida" end>
              Nova saída
            </NavLink>
            <a href="/" target="_blank" rel="noopener">
              Ver site
            </a>
          </nav>

          <div className="adm-usuario">
            <span>{estado.usuario.nome}</span>
            <button type="button" className="adm-sair" onClick={sair}>
              Sair
            </button>
          </div>
        </div>
      </header>

      <main id="adm-conteudo" className="adm-main">
        <Outlet />
      </main>
    </>
  )
}

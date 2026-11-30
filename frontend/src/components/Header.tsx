import { useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import Logo from './Logo'
import { faleConoscoHref, isExterno, useContato } from '../lib/contato'
import './Header.css'

// seções da página inicial (âncoras)
const links = [
  { ancora: 'filosofia', rotulo: 'Nossa filosofia' },
  { ancora: 'diferenciais', rotulo: 'Diferenciais' },
  { ancora: 'contato', rotulo: 'Contato' },
]

export default function Header() {
  const { pathname } = useLocation()
  const naHome = pathname === '/'
  const [rolou, setRolou] = useState(false)
  const [aberto, setAberto] = useState(false)
  const contato = useContato()
  const fale = faleConoscoHref(contato)

  useEffect(() => {
    const onScroll = () => setRolou(window.scrollY > 40)
    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => window.removeEventListener('scroll', onScroll)
  }, [])

  useEffect(() => {
    if (!aberto) return
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && setAberto(false)
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [aberto])

  // Transparente só no topo da home, sobre a foto
  const transparente = naHome && !rolou && !aberto
  const href = (ancora: string) => (naHome ? `#${ancora}` : `/#${ancora}`)

  return (
    <header className={`header ${transparente ? 'header-transparente' : 'header-solido'}`}>
      <div className="container header-inner">
        <Link to="/" className="header-logo" onClick={() => setAberto(false)}>
          <Logo tom="claro" />
        </Link>

        <button
          type="button"
          className="menu-botao"
          aria-expanded={aberto}
          aria-controls="menu-principal"
          onClick={() => setAberto((v) => !v)}
        >
          <span className={`menu-icone ${aberto ? 'aberto' : ''}`} aria-hidden="true">
            <span />
            <span />
            <span />
          </span>
          {aberto ? 'Fechar' : 'Menu'}
        </button>

        <nav
          id="menu-principal"
          className={`nav ${aberto ? 'nav-aberto' : ''}`}
          aria-label="Navegação principal"
        >
          <ul>
            <li>
              <Link
                to="/viagens"
                onClick={() => setAberto(false)}
                aria-current={pathname.startsWith('/viagens') ? 'page' : undefined}
              >
                Viagens
              </Link>
            </li>
            {links.map((l) => (
              <li key={l.ancora}>
                <a href={href(l.ancora)} onClick={() => setAberto(false)}>
                  {l.rotulo}
                </a>
              </li>
            ))}
            <li>
              <Link to="/minha-conta" onClick={() => setAberto(false)}>
                Minha conta
              </Link>
            </li>
          </ul>
          <a
            className="btn btn-dourado nav-cta"
            href={fale === '#contato' ? href('contato') : fale}
            {...(isExterno(fale) ? { target: '_blank', rel: 'noopener noreferrer' } : {})}
            onClick={() => setAberto(false)}
          >
            Fale com a Rota 50
          </a>
        </nav>
      </div>
    </header>
  )
}

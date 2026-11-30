import Logo from './Logo'
import { instagramHref, useContato, whatsappHref } from '../lib/contato'
import './Footer.css'

function formatarTelefone(numero: string) {
  const d = numero.replace(/\D/g, '').replace(/^55/, '')
  if (d.length === 11) return `(${d.slice(0, 2)}) ${d.slice(2, 7)}-${d.slice(7)}`
  if (d.length === 10) return `(${d.slice(0, 2)}) ${d.slice(2, 6)}-${d.slice(6)}`
  return numero
}

export default function Footer() {
  const c = useContato()
  const temContato = Boolean(c.whatsapp || c.email_contato || c.instagram)

  return (
    <footer className="footer" id="contato">
      <div className="container footer-grid">
        <div className="footer-marca">
          <Logo tom="claro" />
          <p className="footer-conceito">Uma nova forma de viver o mundo, no seu ritmo.</p>
        </div>

        <div>
          <h2 className="footer-titulo">Fale com a gente</h2>
          {temContato ? (
            <ul className="footer-contatos">
              {c.whatsapp && (
                <li>
                  <span className="footer-rotulo">WhatsApp</span>
                  <a href={whatsappHref(c.whatsapp)} target="_blank" rel="noopener noreferrer">
                    {formatarTelefone(c.whatsapp)}
                  </a>
                </li>
              )}
              {c.email_contato && (
                <li>
                  <span className="footer-rotulo">E-mail</span>
                  <a href={`mailto:${c.email_contato}`}>{c.email_contato}</a>
                </li>
              )}
              {c.instagram && (
                <li>
                  <span className="footer-rotulo">Instagram</span>
                  <a href={instagramHref(c.instagram)} target="_blank" rel="noopener noreferrer">
                    @{c.instagram.replace(/^@/, '').replace(/^https?:\/\/(www\.)?instagram\.com\//, '')}
                  </a>
                </li>
              )}
            </ul>
          ) : (
            <p className="footer-texto">Nossos canais de atendimento estarão aqui em breve.</p>
          )}
        </div>

        <div>
          <h2 className="footer-titulo">Como trabalhamos</h2>
          <p className="footer-texto">
            Expedições em pequenos grupos, com curadoria autoral e atendimento feito por pessoas — do
            primeiro contato à volta para casa.
          </p>
        </div>
      </div>

      <div className="container footer-base">
        <p>© {new Date().getFullYear()} Rota 50 Travel. Todos os direitos reservados.</p>
      </div>
    </footer>
  )
}

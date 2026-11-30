// Logotipo tipográfico provisório.
// Quando o arquivo oficial chegar, troque por: <img src={logo} alt="Rota 50 Travel" />
type Props = { tom?: 'claro' | 'escuro' }

export default function Logo({ tom = 'escuro' }: Props) {
  return (
    <span className={`logo logo-${tom}`} aria-label="Rota 50 Travel">
      <span className="logo-nome" aria-hidden="true">
        Rota <span className="logo-numero">50</span>
      </span>
      <span className="logo-travel" aria-hidden="true">
        Travel
      </span>
    </span>
  )
}

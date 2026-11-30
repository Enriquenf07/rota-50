import { Link } from 'react-router-dom'

export default function NotFound() {
  return (
    <section
      className="container"
      style={{ padding: 'calc(var(--header-altura) + 96px) var(--gutter) 128px', maxWidth: 720 }}
    >
      <p className="eyebrow">Página não encontrada</p>
      <h1 style={{ fontSize: 'clamp(2.2rem, 5vw, 3.4rem)', margin: '14px 0 20px' }}>
        Este caminho não leva a lugar nenhum.
      </h1>
      <p style={{ marginBottom: 32, color: 'var(--texto-suave)', fontSize: '1.1rem' }}>
        Mas há muitos outros esperando por você.
      </p>
      <Link className="btn btn-navy" to="/">
        Voltar para o início
      </Link>
    </section>
  )
}

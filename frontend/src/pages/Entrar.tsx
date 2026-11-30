import { useEffect, useRef, useState, type FormEvent } from 'react'
import { ApiError, post } from '../lib/api'
import './Conta.css'

export default function Entrar() {
  const [email, setEmail] = useState('')
  const [erro, setErro] = useState('')
  const [enviando, setEnviando] = useState(false)
  const [enviadoPara, setEnviadoPara] = useState('')
  const confirmacao = useRef<HTMLHeadingElement>(null)

  useEffect(() => {
    document.title = 'Entrar · Rota 50 Travel'
  }, [])

  useEffect(() => {
    if (enviadoPara) confirmacao.current?.focus()
  }, [enviadoPara])

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setErro('')
    setEnviando(true)
    try {
      await post('/api/v1/cliente/link', { email })
      setEnviadoPara(email.trim())
    } catch (err) {
      setErro(
        err instanceof ApiError
          ? (err.campos.email ?? err.message)
          : 'Não foi possível enviar agora. Tente novamente.',
      )
    } finally {
      setEnviando(false)
    }
  }

  if (enviadoPara) {
    return (
      <section className="conta">
        <div className="conta-card" role="status">
          <p className="eyebrow">Confira seu e-mail</p>
          <h1 ref={confirmacao} tabIndex={-1}>
            Enviamos um link de acesso
          </h1>
          <p>
            Mandamos uma mensagem para <strong>{enviadoPara}</strong>. Abra o e-mail e toque em{' '}
            <strong>“Entrar na minha conta”</strong>.
          </p>
          <ul className="conta-dicas">
            <li>O link vale por 15 minutos e funciona uma única vez.</li>
            <li>Não encontrou? Confira a caixa de spam ou promoções.</li>
          </ul>
          <button
            type="button"
            className="conta-link-btn"
            onClick={() => {
              setEnviadoPara('')
              setEmail('')
            }}
          >
            Usar outro e-mail
          </button>
        </div>
      </section>
    )
  }

  return (
    <section className="conta">
      <form className="conta-card" onSubmit={onSubmit} noValidate>
        <p className="eyebrow">Minha conta</p>
        <h1>Entre sem senha</h1>
        <p>Digite seu e-mail e enviaremos um link para você entrar. Simples assim.</p>

        <div className="conta-campo">
          <label htmlFor="email">Seu e-mail</label>
          <input
            id="email"
            type="email"
            autoComplete="email"
            inputMode="email"
            required
            value={email}
            onChange={(e) => {
              setEmail(e.target.value)
              setErro('')
            }}
            aria-invalid={erro ? true : undefined}
            aria-describedby={erro ? 'email-erro' : undefined}
            autoFocus
          />
          {erro && (
            <p id="email-erro" className="conta-erro" role="alert">
              {erro}
            </p>
          )}
        </div>

        <button type="submit" className="btn btn-navy conta-btn" disabled={enviando || !email.trim()}>
          {enviando ? 'Enviando…' : 'Receber link de acesso'}
        </button>

        <p className="conta-nota">
          Primeira vez aqui? Use o mesmo e-mail e criamos sua conta no primeiro acesso.
        </p>
      </form>
    </section>
  )
}

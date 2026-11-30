import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { ApiError, post } from '../lib/api'
import './Conta.css'

type Etapa = 'confirmar' | 'nome' | 'invalido'

// A entrada exige um clique de propósito: alguns provedores de e-mail (Outlook,
// antivírus corporativos) abrem os links sozinhos para checar segurança, e isso
// gastaria o link antes da pessoa.
export default function VerificarLink() {
  const [params] = useSearchParams()
  const token = params.get('token') ?? ''
  const navigate = useNavigate()

  const [etapa, setEtapa] = useState<Etapa>(token ? 'confirmar' : 'invalido')
  const [nome, setNome] = useState('')
  const [erro, setErro] = useState('')
  const [enviando, setEnviando] = useState(false)
  const titulo = useRef<HTMLHeadingElement>(null)

  useEffect(() => {
    document.title = 'Entrar · Rota 50 Travel'
  }, [])

  useEffect(() => {
    if (etapa !== 'confirmar') titulo.current?.focus()
  }, [etapa])

  async function confirmar(e?: FormEvent) {
    e?.preventDefault()
    setErro('')
    setEnviando(true)
    try {
      await post('/api/v1/cliente/verificar', { token, nome: etapa === 'nome' ? nome : '' })
      navigate('/minha-conta', { replace: true })
    } catch (err) {
      if (err instanceof ApiError && err.status === 410) {
        setEtapa('invalido')
      } else if (err instanceof ApiError && err.status === 422) {
        if (etapa === 'nome') setErro(err.campos.nome ?? err.message)
        setEtapa('nome')
      } else {
        setErro(err instanceof ApiError ? err.message : 'Não foi possível entrar agora. Tente novamente.')
      }
    } finally {
      setEnviando(false)
    }
  }

  if (etapa === 'invalido') {
    return (
      <section className="conta">
        <div className="conta-card">
          <p className="eyebrow">Link expirado</p>
          <h1 ref={titulo} tabIndex={-1}>
            Este link não vale mais
          </h1>
          <p>
            Por segurança, cada link funciona uma única vez e por 15 minutos. Peça um novo — leva
            só um instante.
          </p>
          <Link className="btn btn-navy conta-btn" to="/entrar">
            Receber um novo link
          </Link>
        </div>
      </section>
    )
  }

  if (etapa === 'nome') {
    return (
      <section className="conta">
        <form className="conta-card" onSubmit={confirmar} noValidate>
          <p className="eyebrow">Bem-vindo(a) à Rota 50</p>
          <h1 ref={titulo} tabIndex={-1}>
            Como podemos chamar você?
          </h1>
          <p>É seu primeiro acesso. Só precisamos do seu nome para criar sua conta.</p>

          <div className="conta-campo">
            <label htmlFor="nome">Seu nome</label>
            <input
              id="nome"
              autoComplete="name"
              required
              value={nome}
              onChange={(e) => {
                setNome(e.target.value)
                setErro('')
              }}
              aria-invalid={erro ? true : undefined}
              aria-describedby={erro ? 'nome-erro' : undefined}
            />
            {erro && (
              <p id="nome-erro" className="conta-erro" role="alert">
                {erro}
              </p>
            )}
          </div>

          <button type="submit" className="btn btn-navy conta-btn" disabled={enviando || nome.trim().length < 2}>
            {enviando ? 'Criando sua conta…' : 'Criar conta e entrar'}
          </button>
        </form>
      </section>
    )
  }

  return (
    <section className="conta">
      <form className="conta-card" onSubmit={confirmar}>
        <p className="eyebrow">Minha conta</p>
        <h1>Tudo pronto para entrar</h1>
        <p>Toque no botão abaixo para acessar sua conta neste aparelho.</p>
        {erro && (
          <p className="conta-erro" role="alert">
            {erro}
          </p>
        )}
        <button type="submit" className="btn btn-navy conta-btn" disabled={enviando} autoFocus>
          {enviando ? 'Entrando…' : 'Entrar na minha conta'}
        </button>
      </form>
    </section>
  )
}

import { cloneElement, isValidElement, useId, type ReactElement, type ReactNode } from 'react'

type Props = {
  rotulo: string
  /** texto de ajuda abaixo do rótulo */
  dica?: ReactNode
  erro?: string
  opcional?: boolean
  children: ReactElement
}

// Rótulo + campo + dica + erro, já ligados por id/aria para leitores de tela.
export default function Campo({ rotulo, dica, erro, opcional, children }: Props) {
  const id = useId()
  const dicaId = `${id}-dica`
  const erroId = `${id}-erro`
  const describedBy = [dica && dicaId, erro && erroId].filter(Boolean).join(' ') || undefined

  const controle = isValidElement(children)
    ? cloneElement(children as ReactElement<Record<string, unknown>>, {
        id,
        'aria-describedby': describedBy,
        'aria-invalid': erro ? true : undefined,
      })
    : children

  return (
    <div className={`adm-campo ${erro ? 'adm-campo-erro' : ''}`}>
      <label htmlFor={id}>
        {rotulo}
        {opcional && <span className="adm-opcional"> (opcional)</span>}
      </label>
      {dica && (
        <p id={dicaId} className="adm-dica">
          {dica}
        </p>
      )}
      {controle}
      {erro && (
        <p id={erroId} className="adm-erro">
          {erro}
        </p>
      )}
    </div>
  )
}

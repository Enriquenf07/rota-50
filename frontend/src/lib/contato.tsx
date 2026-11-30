/* eslint-disable react-refresh/only-export-components */
import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'
import { api } from './api'

// Vem da tabela `configuracoes` (editável no futuro painel admin).
export type Contato = {
  whatsapp: string | null
  email_contato: string | null
  instagram: string | null
}

const vazio: Contato = { whatsapp: null, email_contato: null, instagram: null }

const ContatoContext = createContext<Contato>(vazio)

export function ContatoProvider({ children }: { children: ReactNode }) {
  const [contato, setContato] = useState<Contato>(vazio)

  useEffect(() => {
    api<Contato>('/api/v1/contato')
      .then(setContato)
      .catch(() => setContato(vazio))
  }, [])

  return <ContatoContext.Provider value={contato}>{children}</ContatoContext.Provider>
}

export function useContato() {
  return useContext(ContatoContext)
}

const MENSAGEM_WHATSAPP = 'Olá! Vim pelo site da Rota 50 Travel e gostaria de conversar sobre as viagens.'

export function whatsappHref(numero: string, mensagem = MENSAGEM_WHATSAPP) {
  const digitos = numero.replace(/\D/g, '')
  return `https://wa.me/${digitos}?text=${encodeURIComponent(mensagem)}`
}

export function instagramHref(usuario: string) {
  if (usuario.startsWith('http')) return usuario
  return `https://instagram.com/${usuario.replace(/^@/, '')}`
}

/** Melhor canal disponível para "Fale com a Rota 50" (com mensagem opcional). */
export function faleConoscoHref(c: Contato, mensagem?: string) {
  if (c.whatsapp) return whatsappHref(c.whatsapp, mensagem)
  if (c.email_contato) {
    const corpo = mensagem ? `?subject=${encodeURIComponent('Rota 50 Travel')}&body=${encodeURIComponent(mensagem)}` : ''
    return `mailto:${c.email_contato}${corpo}`
  }
  return '#contato'
}

export function isExterno(href: string) {
  return href.startsWith('http')
}

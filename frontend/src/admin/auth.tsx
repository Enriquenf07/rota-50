/* eslint-disable react-refresh/only-export-components */
import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react'
import { api, post } from '../lib/api'

export type Usuario = { id: string; nome: string; email: string }

type Estado =
  | { status: 'carregando' }
  | { status: 'anonimo' }
  | { status: 'logado'; usuario: Usuario }

type AuthCtx = {
  estado: Estado
  entrar: (email: string, senha: string) => Promise<void>
  sair: () => Promise<void>
  /** chamar quando uma requisição do painel voltar 401 (sessão expirou) */
  expirou: () => void
}

const Ctx = createContext<AuthCtx | null>(null)

export function AdminAuthProvider({ children }: { children: ReactNode }) {
  const [estado, setEstado] = useState<Estado>({ status: 'carregando' })

  useEffect(() => {
    api<{ usuario: Usuario }>('/api/v1/admin/me')
      .then((r) => setEstado({ status: 'logado', usuario: r.usuario }))
      .catch(() => setEstado({ status: 'anonimo' }))
  }, [])

  const entrar = useCallback(async (email: string, senha: string) => {
    const r = await post<{ usuario: Usuario }>('/api/v1/admin/login', { email, senha })
    setEstado({ status: 'logado', usuario: r.usuario })
  }, [])

  const sair = useCallback(async () => {
    await post('/api/v1/admin/logout').catch(() => undefined)
    setEstado({ status: 'anonimo' })
  }, [])

  const expirou = useCallback(() => setEstado({ status: 'anonimo' }), [])

  return <Ctx.Provider value={{ estado, entrar, sair, expirou }}>{children}</Ctx.Provider>
}

export function useAdminAuth() {
  const c = useContext(Ctx)
  if (!c) throw new Error('useAdminAuth fora do AdminAuthProvider')
  return c
}

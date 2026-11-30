import { Suspense, useEffect } from 'react'
import { Outlet } from 'react-router-dom'
import { AdminAuthProvider } from './auth'
import './admin.css'

// Ponto de entrada do painel (carregado sob demanda).
export default function AdminShell() {
  useEffect(() => {
    // o painel não deve aparecer no Google
    const meta = document.createElement('meta')
    meta.name = 'robots'
    meta.content = 'noindex, nofollow'
    document.head.appendChild(meta)
    return () => meta.remove()
  }, [])

  return (
    <AdminAuthProvider>
      <div className="adm">
        <Suspense fallback={<p className="adm-carregando">Carregando…</p>}>
          <Outlet />
        </Suspense>
      </div>
    </AdminAuthProvider>
  )
}

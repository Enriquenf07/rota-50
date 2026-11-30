import { lazy, Suspense, useEffect } from 'react'
import { Outlet, Route, Routes, useLocation } from 'react-router-dom'
import { ContatoProvider } from './lib/contato'
import Header from './components/Header'
import Footer from './components/Footer'
import Home from './pages/Home'
import Entrar from './pages/Entrar'
import VerificarLink from './pages/VerificarLink'
import MinhaConta from './pages/MinhaConta'
import Viagens from './pages/Viagens'
import Viagem from './pages/Viagem'
import NotFound from './pages/NotFound'

// Painel: carregado só quando alguém acessa /admin ou /cadastro,
// para não pesar no site público.
const AdminShell = lazy(() => import('./admin/AdminShell'))
const AdminLayout = lazy(() => import('./admin/AdminLayout'))
const LoginPage = lazy(() => import('./admin/LoginPage'))
const CadastroViagem = lazy(() => import('./admin/CadastroViagem'))
const CadastroSaida = lazy(() => import('./admin/CadastroSaida'))
const ListaViagens = lazy(() => import('./admin/ListaViagens'))

function SiteLayout() {
  const { pathname, hash } = useLocation()

  // ao trocar de página, volta ao topo (exceto quando o link aponta para uma seção, ex.: /#contato)
  useEffect(() => {
    if (!hash) window.scrollTo(0, 0)
  }, [pathname, hash])

  return (
    <ContatoProvider>
      <a className="skip-link" href="#conteudo">
        Pular para o conteúdo
      </a>
      <Header />
      <main id="conteudo">
        <Outlet />
      </main>
      <Footer />
    </ContatoProvider>
  )
}

function App() {
  return (
    <Routes>
      <Route element={<SiteLayout />}>
        <Route path="/" element={<Home />} />
        <Route path="/viagens" element={<Viagens />} />
        <Route path="/viagens/:slug" element={<Viagem />} />
        <Route path="/entrar" element={<Entrar />} />
        <Route path="/entrar/verificar" element={<VerificarLink />} />
        <Route path="/minha-conta" element={<MinhaConta />} />
        <Route path="*" element={<NotFound />} />
      </Route>

      <Route
        element={
          <Suspense fallback={null}>
            <AdminShell />
          </Suspense>
        }
      >
        <Route path="/admin" element={<LoginPage />} />
        <Route element={<AdminLayout />}>
          <Route path="/cadastro" element={<CadastroViagem />} />
          <Route path="/cadastro/viagens" element={<ListaViagens />} />
          <Route path="/cadastro/viagem/:id" element={<CadastroViagem key="editar" />} />
          <Route path="/cadastro/saida" element={<CadastroSaida />} />
          <Route path="/cadastro/saida/:id" element={<CadastroSaida key="editar" />} />
        </Route>
      </Route>
    </Routes>
  )
}

export default App

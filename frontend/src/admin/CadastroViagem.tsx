import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useParams } from 'react-router-dom'
import { api, ApiError, post } from '../lib/api'
import { formatarPeriodo } from '../lib/format'
import { useAdminAuth } from './auth'
import Campo from './Campo'
import EnviarFoto from './EnviarFoto'
import { focarPrimeiroErro, reais, semErros, slugify } from './util'

type Categoria = { id: string; nome: string }
type Dia = { titulo: string; descricao: string }
type SaidaResumo = {
  id: string
  data_ida: string
  data_volta: string
  preco_centavos: number
  vagas_total: number
  vagas_ocupadas: number
  status: string
}
type ViagemAPI = {
  id: string
  titulo: string
  slug: string
  pais: string
  regiao: string
  categoria_id: string
  descricao: string
  hospedagem: string
  transporte: string
  incluso: string[]
  nao_incluso: string[]
  roteiro: { dia: number; titulo: string; descricao: string }[]
  capa_url: string
  capa_alt: string
  status: 'rascunho' | 'publicada'
  saidas: SaidaResumo[]
}

const NOVA = '__nova'

const inicial = {
  titulo: '',
  slug: '',
  pais: '',
  regiao: '',
  categoria: '',
  categoriaNova: '',
  descricao: '',
  hospedagem: '',
  transporte: '',
  incluso: '',
  naoIncluso: '',
  capaUrl: '',
  capaAlt: '',
  status: 'rascunho' as 'rascunho' | 'publicada',
}

const linhas = (t: string) =>
  t
    .split('\n')
    .map((l) => l.trim())
    .filter(Boolean)

const statusSaida: Record<string, string> = { aberta: 'Aberta', esgotada: 'Esgotada', encerrada: 'Encerrada' }

// nome do campo no formulário → chave de erro devolvida pelo backend
const chaveErro: Partial<Record<keyof typeof inicial, string>> = {
  capaUrl: 'capa_url',
  capaAlt: 'capa_alt',
  categoriaNova: 'categoria',
}

export default function CadastroViagem() {
  const { id } = useParams()
  const editando = Boolean(id)
  const { expirou } = useAdminAuth()

  const [f, setF] = useState(inicial)
  const [dias, setDias] = useState<Dia[]>([{ titulo: '', descricao: '' }])
  const [slugManual, setSlugManual] = useState(editando)
  const [slugOriginal, setSlugOriginal] = useState('')
  const [statusOriginal, setStatusOriginal] = useState('')
  const [saidas, setSaidas] = useState<SaidaResumo[]>([])
  const [categorias, setCategorias] = useState<Categoria[]>([])
  const [carregando, setCarregando] = useState(editando)
  const [naoEncontrada, setNaoEncontrada] = useState(false)
  const [erros, setErros] = useState<Record<string, string>>({})
  const [erroGeral, setErroGeral] = useState('')
  const [salvo, setSalvo] = useState('')
  const [enviando, setEnviando] = useState(false)
  const [criada, setCriada] = useState<{ id: string; titulo: string; status: string } | null>(null)
  // prévia só carrega ao sair do campo (e não a cada letra digitada)
  const [previa, setPrevia] = useState<{ url: string; status: 'ok' | 'erro' | 'carregando' } | null>(null)
  const topo = useRef<HTMLHeadingElement>(null)

  // depois de um envio com erros, leva o foco ao primeiro campo com problema
  const [tentativa, setTentativa] = useState(0)
  useEffect(() => {
    if (tentativa > 0) focarPrimeiroErro()
  }, [tentativa])

  useEffect(() => {
    api<{ categorias: Categoria[] }>('/api/v1/admin/categorias')
      .then((r) => setCategorias(r.categorias))
      .catch((e) => e instanceof ApiError && e.status === 401 && expirou())
  }, [expirou])

  // o botão de envio só aparece se o R2 estiver configurado no backend
  const [uploadHabilitado, setUploadHabilitado] = useState(false)
  useEffect(() => {
    api<{ habilitado: boolean }>('/api/v1/admin/uploads')
      .then((r) => setUploadHabilitado(r.habilitado))
      .catch(() => setUploadHabilitado(false))
  }, [])

  // modo edição: carrega a viagem
  useEffect(() => {
    if (!id) return
    setCarregando(true)
    api<ViagemAPI>(`/api/v1/admin/viagens/${id}`)
      .then((v) => {
        setF({
          titulo: v.titulo,
          slug: v.slug,
          pais: v.pais,
          regiao: v.regiao,
          categoria: v.categoria_id,
          categoriaNova: '',
          descricao: v.descricao,
          hospedagem: v.hospedagem,
          transporte: v.transporte,
          incluso: v.incluso.join('\n'),
          naoIncluso: v.nao_incluso.join('\n'),
          capaUrl: v.capa_url,
          capaAlt: v.capa_alt,
          status: v.status,
        })
        setDias(
          v.roteiro.length
            ? v.roteiro.map((d) => ({ titulo: d.titulo, descricao: d.descricao }))
            : [{ titulo: '', descricao: '' }],
        )
        setSlugOriginal(v.slug)
        setStatusOriginal(v.status)
        setSaidas(v.saidas)
        setPrevia(v.capa_url ? { url: v.capa_url, status: 'carregando' } : null)
      })
      .catch((e) => {
        if (e instanceof ApiError && e.status === 401) expirou()
        else setNaoEncontrada(true)
      })
      .finally(() => setCarregando(false))
  }, [id, expirou])

  useEffect(() => {
    document.title = `${editando ? 'Editar viagem' : 'Nova viagem'} · Painel Rota 50`
  }, [editando])

  function set<K extends keyof typeof inicial>(campo: K, valor: (typeof inicial)[K]) {
    setSalvo('')
    setF((atual) => {
      const novo = { ...atual, [campo]: valor }
      if (campo === 'titulo' && !slugManual) novo.slug = slugify(valor as string)
      return novo
    })
    const chave = chaveErro[campo] ?? campo
    setErros((e) => semErros(e, chave, ...(campo === 'titulo' && !slugManual ? ['slug'] : [])))
  }

  function setDia(i: number, campo: keyof Dia, valor: string) {
    setSalvo('')
    setErros((e) => semErros(e, 'roteiro'))
    setDias((ds) => ds.map((d, j) => (j === i ? { ...d, [campo]: valor } : d)))
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setErros({})
    setErroGeral('')
    setSalvo('')
    setEnviando(true)
    const dados = {
      titulo: f.titulo,
      slug: f.slug,
      pais: f.pais,
      regiao: f.regiao,
      categoria_id: f.categoria && f.categoria !== NOVA ? f.categoria : '',
      categoria_nova: f.categoria === NOVA ? f.categoriaNova : '',
      descricao: f.descricao,
      hospedagem: f.hospedagem,
      transporte: f.transporte,
      incluso: linhas(f.incluso),
      nao_incluso: linhas(f.naoIncluso),
      roteiro: dias.map((d, i) => ({ dia: i + 1, ...d })),
      capa_url: f.capaUrl,
      capa_alt: f.capaAlt,
      status: f.status,
    }
    try {
      if (editando) {
        await api(`/api/v1/admin/viagens/${id}`, { method: 'PUT', body: JSON.stringify(dados) })
        setSlugOriginal(f.slug)
        setStatusOriginal(f.status)
        setSalvo(
          f.status === 'publicada'
            ? 'Alterações salvas. O site já mostra a versão nova.'
            : 'Alterações salvas. A viagem continua como rascunho e não aparece no site.',
        )
        if (f.categoria === NOVA) {
          // a categoria nova agora existe: recarrega e seleciona
          const r = await api<{ categorias: Categoria[] }>('/api/v1/admin/categorias')
          setCategorias(r.categorias)
          const nova = r.categorias.find((c) => c.nome.toLowerCase() === f.categoriaNova.trim().toLowerCase())
          setF((a) => ({ ...a, categoria: nova?.id ?? '', categoriaNova: '' }))
        }
        topo.current?.focus()
      } else {
        const r = await post<{ id: string }>('/api/v1/admin/viagens', dados)
        setCriada({ id: r.id, titulo: f.titulo, status: f.status })
      }
      window.scrollTo({ top: 0 })
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) return expirou()
      if (err instanceof ApiError && err.status === 422) {
        setErros(err.campos)
        setTentativa((t) => t + 1)
      } else {
        setErroGeral(err instanceof ApiError ? err.message : 'Não foi possível salvar. Tente novamente.')
        topo.current?.focus()
      }
    } finally {
      setEnviando(false)
    }
  }

  function novaViagem() {
    setF(inicial)
    setDias([{ titulo: '', descricao: '' }])
    setSlugManual(false)
    setCriada(null)
    setPrevia(null)
    // recarrega categorias (pode ter surgido uma nova)
    api<{ categorias: Categoria[] }>('/api/v1/admin/categorias').then((r) => setCategorias(r.categorias))
  }

  if (carregando) return <p className="adm-carregando">Carregando viagem…</p>

  if (naoEncontrada) {
    return (
      <section className="adm-pagina">
        <div className="adm-alerta">
          <p>Viagem não encontrada. Ela pode ter sido removida ou o link está incorreto.</p>
          <Link className="btn btn-navy" to="/cadastro/viagens">
            Ver todas as viagens
          </Link>
        </div>
      </section>
    )
  }

  if (criada) {
    return (
      <section className="adm-pagina">
        <div className="adm-sucesso" role="status">
          <p className="eyebrow">Viagem cadastrada</p>
          <h1>{criada.titulo}</h1>
          <p>
            {criada.status === 'publicada'
              ? 'A viagem já está publicada no site. Agora cadastre as datas (saídas) para mostrar preço e vagas.'
              : 'A viagem foi salva como rascunho e ainda não aparece no site. Cadastre as saídas e publique quando estiver pronta.'}
          </p>
          <div className="adm-acoes">
            <Link className="btn btn-navy" to={`/cadastro/saida?viagem=${criada.id}`}>
              Cadastrar saída desta viagem
            </Link>
            <button type="button" className="btn btn-contorno-escuro" onClick={novaViagem}>
              Cadastrar outra viagem
            </button>
            <Link className="btn btn-contorno-escuro" to="/cadastro/viagens">
              Ver todas as viagens
            </Link>
          </div>
        </div>
      </section>
    )
  }

  const slugMudou = editando && f.slug !== slugOriginal

  return (
    <section className="adm-pagina">
      <header className="adm-pagina-cabecalho">
        {editando && (
          <Link className="adm-voltar" to="/cadastro/viagens">
            ← Todas as viagens
          </Link>
        )}
        <h1 ref={topo} tabIndex={-1}>
          {editando ? 'Editar viagem' : 'Nova viagem'}
        </h1>
        <p>Campos marcados como opcionais podem ficar em branco e ser preenchidos depois.</p>
      </header>

      {salvo && (
        <p className="adm-alerta adm-alerta-ok" role="status">
          {salvo}
        </p>
      )}
      {(erroGeral || Object.keys(erros).length > 0) && (
        <p className="adm-alerta adm-alerta-erro" role="alert">
          {erroGeral || 'Revise os campos destacados.'}
        </p>
      )}

      <form onSubmit={onSubmit} noValidate className="adm-form">
        {/* ---------- Identificação ---------- */}
        <fieldset className="adm-bloco">
          <legend>Identificação</legend>

          <Campo rotulo="Título" erro={erros.titulo}>
            <input value={f.titulo} onChange={(e) => set('titulo', e.target.value)} required />
          </Campo>

          <Campo
            rotulo="Endereço da página"
            dica={
              <>
                Aparece no link: rota50.com.br/viagens/<strong>{f.slug || 'japao-outono'}</strong>
              </>
            }
            erro={erros.slug}
          >
            <input
              value={f.slug}
              onChange={(e) => {
                setSlugManual(true)
                set('slug', slugify(e.target.value) + (e.target.value.endsWith('-') ? '-' : ''))
              }}
              required
            />
          </Campo>
          {slugMudou && statusOriginal === 'publicada' && (
            <p className="adm-aviso">
              Esta viagem já está publicada. Mudar o endereço faz links antigos (enviados por WhatsApp,
              Instagram etc.) pararem de funcionar.
            </p>
          )}

          <div className="adm-linha">
            <Campo rotulo="País" erro={erros.pais}>
              <input value={f.pais} onChange={(e) => set('pais', e.target.value)} required />
            </Campo>
            <Campo rotulo="Região ou cidades" opcional erro={erros.regiao}>
              <input
                value={f.regiao}
                onChange={(e) => set('regiao', e.target.value)}
                placeholder="Ex.: Kyoto e Tóquio"
              />
            </Campo>
          </div>

          <div className="adm-linha">
            <Campo rotulo="Categoria" opcional erro={erros.categoria}>
              <select value={f.categoria} onChange={(e) => set('categoria', e.target.value)}>
                <option value="">Sem categoria</option>
                {categorias.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.nome}
                  </option>
                ))}
                <option value={NOVA}>+ Criar nova categoria…</option>
              </select>
            </Campo>
            {f.categoria === NOVA && (
              <Campo rotulo="Nome da nova categoria">
                <input
                  value={f.categoriaNova}
                  onChange={(e) => set('categoriaNova', e.target.value)}
                  placeholder="Ex.: Cultura e história"
                  autoFocus
                />
              </Campo>
            )}
          </div>
        </fieldset>

        {/* ---------- Descrição ---------- */}
        <fieldset className="adm-bloco">
          <legend>Sobre a viagem</legend>

          <Campo rotulo="Descrição" opcional dica="Apresentação da viagem na página.">
            <textarea rows={6} value={f.descricao} onChange={(e) => set('descricao', e.target.value)} />
          </Campo>
          <Campo rotulo="Hospedagem" opcional>
            <textarea rows={3} value={f.hospedagem} onChange={(e) => set('hospedagem', e.target.value)} />
          </Campo>
          <Campo rotulo="Transporte" opcional>
            <textarea rows={3} value={f.transporte} onChange={(e) => set('transporte', e.target.value)} />
          </Campo>

          <div className="adm-linha">
            <Campo rotulo="O que está incluso" opcional dica="Um item por linha.">
              <textarea
                rows={6}
                value={f.incluso}
                onChange={(e) => set('incluso', e.target.value)}
                placeholder={'Hospedagem em hotéis 4 estrelas\nCafé da manhã\nGuia em português'}
              />
            </Campo>
            <Campo rotulo="O que não está incluso" opcional dica="Um item por linha.">
              <textarea
                rows={6}
                value={f.naoIncluso}
                onChange={(e) => set('naoIncluso', e.target.value)}
                placeholder={'Passagem aérea\nSeguro viagem'}
              />
            </Campo>
          </div>
        </fieldset>

        {/* ---------- Roteiro ---------- */}
        <fieldset className="adm-bloco">
          <legend>Roteiro dia a dia</legend>
          <p className="adm-dica">Dias sem título e sem descrição são ignorados.</p>
          {erros.roteiro && <p className="adm-erro">{erros.roteiro}</p>}

          <ol className="adm-dias">
            {dias.map((d, i) => (
              <li key={i} className="adm-dia">
                <div className="adm-dia-cabecalho">
                  <span className="adm-dia-numero">Dia {i + 1}</span>
                  {dias.length > 1 && (
                    <button
                      type="button"
                      className="adm-link-btn"
                      onClick={() => {
                        setSalvo('')
                        setDias((ds) => ds.filter((_, j) => j !== i))
                      }}
                    >
                      Remover<span className="sr-only"> dia {i + 1}</span>
                    </button>
                  )}
                </div>
                <Campo rotulo={`Título do dia ${i + 1}`}>
                  <input
                    value={d.titulo}
                    onChange={(e) => setDia(i, 'titulo', e.target.value)}
                    placeholder="Ex.: Chegada a Kyoto"
                  />
                </Campo>
                <Campo rotulo={`Descrição do dia ${i + 1}`} opcional>
                  <textarea rows={3} value={d.descricao} onChange={(e) => setDia(i, 'descricao', e.target.value)} />
                </Campo>
              </li>
            ))}
          </ol>
          <button
            type="button"
            className="btn btn-contorno-escuro"
            onClick={() => setDias((ds) => [...ds, { titulo: '', descricao: '' }])}
          >
            + Adicionar dia {dias.length + 1}
          </button>
        </fieldset>

        {/* ---------- Foto ---------- */}
        <fieldset className="adm-bloco">
          <legend>Foto de capa</legend>
          <div className="adm-linha adm-linha-foto">
            <div>
              {uploadHabilitado && (
                <EnviarFoto
                  onExpirou={expirou}
                  onEnviada={(url) => {
                    set('capaUrl', url)
                    setPrevia({ url, status: 'carregando' })
                  }}
                />
              )}
              <Campo
                rotulo={uploadHabilitado ? 'Ou cole o endereço da foto' : 'Endereço da foto'}
                opcional
                dica="Link https:// da imagem. Apague o endereço para remover a foto."
                erro={erros.capa_url}
              >
                <input
                  type="url"
                  value={f.capaUrl}
                  onChange={(e) => set('capaUrl', e.target.value)}
                  onBlur={() => {
                    const url = f.capaUrl.trim()
                    setPrevia(url.startsWith('https://') ? { url, status: 'carregando' } : null)
                  }}
                  placeholder="https://"
                />
              </Campo>
              <Campo
                rotulo="Descrição da foto"
                opcional={!f.capaUrl}
                dica="Descreva o que aparece na imagem para quem usa leitor de tela."
                erro={erros.capa_alt}
              >
                <input
                  value={f.capaAlt}
                  onChange={(e) => set('capaAlt', e.target.value)}
                  placeholder="Ex.: Templo iluminado ao entardecer em Kyoto"
                />
              </Campo>
            </div>
            <div className="adm-foto-previa">
              {previa && previa.status !== 'erro' && (
                <img
                  key={previa.url}
                  src={previa.url}
                  alt=""
                  onLoad={() => setPrevia((p) => p && { ...p, status: 'ok' })}
                  onError={() => setPrevia((p) => p && { ...p, status: 'erro' })}
                />
              )}
              {!previa && <span aria-hidden="true">Prévia da foto</span>}
              {previa?.status === 'erro' && (
                <span className="adm-erro" role="alert">
                  Não foi possível carregar a imagem. Confira o endereço.
                </span>
              )}
            </div>
          </div>
        </fieldset>

        {/* ---------- Publicação ---------- */}
        <fieldset className="adm-bloco">
          <legend>Publicação</legend>
          <div className="adm-opcoes" role="radiogroup">
            <label className="adm-opcao">
              <input
                type="radio"
                name="status"
                checked={f.status === 'rascunho'}
                onChange={() => set('status', 'rascunho')}
              />
              <span>
                <strong>Rascunho</strong>
                <small>{editando ? 'Tira a viagem do site.' : 'Salva sem aparecer no site.'}</small>
              </span>
            </label>
            <label className="adm-opcao">
              <input
                type="radio"
                name="status"
                checked={f.status === 'publicada'}
                onChange={() => set('status', 'publicada')}
              />
              <span>
                <strong>Publicada</strong>
                <small>Aparece no site imediatamente.</small>
              </span>
            </label>
          </div>
        </fieldset>

        <div className="adm-rodape-form">
          <button type="submit" className="btn btn-navy" disabled={enviando}>
            {enviando ? 'Salvando…' : editando ? 'Salvar alterações' : 'Salvar viagem'}
          </button>
        </div>
      </form>

      {/* ---------- Saídas (só na edição) ---------- */}
      {editando && (
        <section className="adm-bloco adm-saidas" aria-labelledby="saidas-titulo">
          <div className="adm-saidas-cabecalho">
            <h2 id="saidas-titulo">Saídas desta viagem</h2>
            <Link className="btn btn-contorno-escuro" to={`/cadastro/saida?viagem=${id}`}>
              + Nova saída
            </Link>
          </div>
          {saidas.length === 0 ? (
            <p className="adm-dica">Nenhuma saída cadastrada. Sem saídas, o site mostra “Novas datas em breve”.</p>
          ) : (
            <ul className="adm-lista">
              {saidas.map((s) => (
                <li key={s.id}>
                  <div>
                    <strong>{formatarPeriodo(s.data_ida, s.data_volta)}</strong>
                    <span>
                      {reais(s.preco_centavos)} por pessoa · {s.vagas_ocupadas} de {s.vagas_total} vagas
                      ocupadas
                    </span>
                  </div>
                  <span className={`adm-selo adm-selo-${s.status}`}>{statusSaida[s.status] ?? s.status}</span>
                  <Link to={`/cadastro/saida/${s.id}`}>
                    Editar<span className="sr-only"> saída de {formatarPeriodo(s.data_ida, s.data_volta)}</span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </section>
      )}
    </section>
  )
}

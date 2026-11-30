import { useRef, useState } from 'react'
import { ApiError, post } from '../lib/api'

type Assinatura = {
  upload_url: string
  headers: Record<string, string>
  public_url: string
}

const LADO_MAXIMO = 2400 // px: nítido em telas grandes sem pesar no site
const QUALIDADE = 0.85

/**
 * Reduz fotos grandes no próprio navegador antes de enviar (fotos de celular
 * passam de 5 MB; no site, 2400px bastam). Corrige a rotação de fotos de celular.
 */
async function prepararImagem(arquivo: File): Promise<Blob> {
  let bitmap: ImageBitmap
  try {
    bitmap = await createImageBitmap(arquivo)
  } catch {
    throw new Error(
      'Não conseguimos abrir esta imagem. Fotos do iPhone em HEIC: exporte como JPG e tente de novo.',
    )
  }
  const escala = Math.min(1, LADO_MAXIMO / Math.max(bitmap.width, bitmap.height))
  const jaLeve = arquivo.size <= 1.5 * 1024 * 1024 && ['image/jpeg', 'image/webp'].includes(arquivo.type)
  if (escala === 1 && jaLeve) return arquivo

  const canvas = document.createElement('canvas')
  canvas.width = Math.round(bitmap.width * escala)
  canvas.height = Math.round(bitmap.height * escala)
  const ctx = canvas.getContext('2d')!
  ctx.fillStyle = '#fff' // PNG com transparência vira fundo branco
  ctx.fillRect(0, 0, canvas.width, canvas.height)
  ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height)
  bitmap.close()

  return new Promise((resolve, reject) =>
    canvas.toBlob((b) => (b ? resolve(b) : reject(new Error('Falha ao preparar a foto.'))), 'image/jpeg', QUALIDADE),
  )
}

// XMLHttpRequest (e não fetch) porque só ele informa o progresso do envio.
function enviar(a: Assinatura, blob: Blob, onProgresso: (p: number) => void) {
  return new Promise<void>((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('PUT', a.upload_url)
    for (const [k, v] of Object.entries(a.headers)) xhr.setRequestHeader(k, v)
    xhr.upload.onprogress = (e) => e.lengthComputable && onProgresso(Math.round((e.loaded / e.total) * 100))
    xhr.onload = () => (xhr.status < 300 ? resolve() : reject(new Error(`O armazenamento recusou o envio (${xhr.status}).`)))
    xhr.onerror = () => reject(new Error('A conexão caiu durante o envio. Tente novamente.'))
    xhr.send(blob)
  })
}

type Props = {
  onEnviada: (url: string) => void
  onExpirou: () => void
}

export default function EnviarFoto({ onEnviada, onExpirou }: Props) {
  const input = useRef<HTMLInputElement>(null)
  const [etapa, setEtapa] = useState<'livre' | 'preparando' | 'enviando'>('livre')
  const [progresso, setProgresso] = useState(0)
  const [erro, setErro] = useState('')

  async function aoEscolher(arquivo: File | undefined) {
    if (!arquivo) return
    setErro('')
    setProgresso(0)
    try {
      setEtapa('preparando')
      const blob = await prepararImagem(arquivo)
      const tipo = blob.type || arquivo.type

      setEtapa('enviando')
      const a = await post<Assinatura>('/api/v1/admin/uploads', { content_type: tipo, tamanho: blob.size })
      await enviar(a, blob, setProgresso)
      onEnviada(a.public_url)
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) return onExpirou()
      setErro(e instanceof Error ? e.message : 'Não foi possível enviar a foto.')
    } finally {
      setEtapa('livre')
      if (input.current) input.current.value = '' // permite escolher o mesmo arquivo de novo
    }
  }

  const ocupado = etapa !== 'livre'

  return (
    <div className="adm-enviar-foto">
      <input
        ref={input}
        type="file"
        accept="image/jpeg,image/png,image/webp,image/avif,image/heic"
        className="sr-only"
        id="arquivo-foto"
        onChange={(e) => aoEscolher(e.target.files?.[0])}
        disabled={ocupado}
      />
      <label htmlFor="arquivo-foto" className={`btn btn-navy ${ocupado ? 'adm-desabilitado' : ''}`} aria-disabled={ocupado}>
        {etapa === 'preparando' ? 'Preparando a foto…' : etapa === 'enviando' ? `Enviando… ${progresso}%` : 'Enviar foto do computador'}
      </label>
      {etapa === 'enviando' && (
        <progress className="adm-progresso" max={100} value={progresso} aria-label="Progresso do envio" />
      )}
      {erro && (
        <p className="adm-erro" role="alert">
          {erro}
        </p>
      )}
    </div>
  )
}

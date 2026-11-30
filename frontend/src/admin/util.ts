/** "Japão no Outono!" → "japao-no-outono" (mesma regra que o banco aceita) */
export function slugify(texto: string) {
  return texto
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
}

/**
 * Converte o que a pessoa digitou em centavos.
 * Aceita "24.900,50", "24900,5", "24900", "24.900" e "R$ 24.900".
 */
export function parsePreco(texto: string): number | null {
  let s = texto.replace(/R\$|\s/g, '')
  if (!s) return null
  if (s.includes(',')) {
    s = s.replace(/\./g, '').replace(',', '.')
  } else if (/^\d{1,3}(\.\d{3})+$/.test(s)) {
    s = s.replace(/\./g, '') // "24.900" = vinte e quatro mil e novecentos
  }
  const n = Number(s)
  if (!Number.isFinite(n) || n < 0) return null
  return Math.round(n * 100)
}

const moeda = new Intl.NumberFormat('pt-BR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
const moedaRS = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' })

/** 2490050 → "24.900,50" (para o campo) */
export function formatarCentavos(c: number) {
  return moeda.format(c / 100)
}

/** 2490050 → "R$ 24.900,50" */
export function reais(c: number) {
  return moedaRS.format(c / 100)
}

/** "2027-04-10" menos N dias → "10/03/2027" */
export function diasAntes(iso: string, dias: number) {
  const [a, m, d] = iso.split('-').map(Number)
  const dt = new Date(a, m - 1, d - dias)
  return dt.toLocaleDateString('pt-BR')
}

/** amanhã em YYYY-MM-DD (data local) */
export function amanha() {
  const d = new Date()
  d.setDate(d.getDate() + 1)
  const mm = String(d.getMonth() + 1).padStart(2, '0')
  const dd = String(d.getDate()).padStart(2, '0')
  return `${d.getFullYear()}-${mm}-${dd}`
}

/** remove os erros dos campos indicados (quando a pessoa volta a editá-los) */
export function semErros(erros: Record<string, string>, ...campos: string[]) {
  if (!campos.some((c) => c in erros)) return erros
  const novo = { ...erros }
  for (const c of campos) delete novo[c]
  return novo
}

/** foca o primeiro campo com erro; chamar num useEffect, depois de renderizar os erros */
export function focarPrimeiroErro() {
  const el = document.querySelector<HTMLElement>('[aria-invalid="true"]')
  el?.focus({ preventScroll: true })
  el?.scrollIntoView({ block: 'center' })
}

const moeda = new Intl.NumberFormat('pt-BR', {
  style: 'currency',
  currency: 'BRL',
  maximumFractionDigits: 0,
})

export function formatarPreco(centavos: number) {
  return moeda.format(Math.round(centavos / 100))
}

// "2027-03-15" → Date local, sem o deslocamento de fuso que o `new Date(str)` causa
function data(iso: string) {
  const [a, m, d] = iso.split('-').map(Number)
  return new Date(a, m - 1, d)
}

const diaMes = new Intl.DateTimeFormat('pt-BR', { day: 'numeric', month: 'long' })
const diaMesAno = new Intl.DateTimeFormat('pt-BR', { day: 'numeric', month: 'long', year: 'numeric' })

/** "15 de março a 28 de março de 2027" */
export function formatarPeriodo(ida: string, volta: string) {
  const i = data(ida)
  const v = data(volta)
  const inicio = i.getFullYear() === v.getFullYear() ? diaMes.format(i) : diaMesAno.format(i)
  return `${inicio} a ${diaMesAno.format(v)}`
}

const mesAno = new Intl.DateTimeFormat('pt-BR', { month: 'long', year: 'numeric' })

/** "2027-04" → "abril de 2027" */
export function formatarMes(anoMes: string) {
  const [a, m] = anoMes.split('-').map(Number)
  return mesAno.format(new Date(a, m - 1, 1))
}

/** número de dias da viagem (ida e volta inclusas) */
export function duracaoDias(ida: string, volta: string) {
  return Math.round((data(volta).getTime() - data(ida).getTime()) / 86_400_000) + 1
}

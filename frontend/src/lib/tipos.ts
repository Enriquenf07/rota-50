// Espelha as respostas JSON do backend (internal/catalogo).

export type Saida = {
  data_ida: string
  data_volta: string
  preco_centavos: number
  vagas_restantes: number
}

export type ViagemResumo = {
  slug: string
  titulo: string
  pais: string
  regiao: string | null
  categoria: string | null
  capa_url: string | null
  capa_alt: string | null
  proxima_saida: Saida | null
  /** menor preço entre as saídas abertas */
  preco_min_centavos: number | null
  /** meses com saída aberta, ex.: ["2027-04", "2027-09"] */
  meses_saida: string[]
}

export type SaidaPublica = {
  id: string
  data_ida: string
  data_volta: string
  preco_centavos: number
  vagas_restantes: number
  permite_integral: boolean
  permite_sinal: boolean
  sinal_percentual: number | null
  prazo_saldo_dias: number | null
  parcelas_max: number
  status: 'aberta' | 'esgotada'
}

export type ViagemDetalhe = {
  slug: string
  titulo: string
  pais: string
  regiao: string | null
  categoria: string | null
  descricao: string | null
  hospedagem: string | null
  transporte: string | null
  incluso: string[]
  nao_incluso: string[]
  capa_url: string | null
  capa_alt: string | null
  roteiro: { dia: number; titulo: string; descricao: string | null }[]
  saidas: SaidaPublica[]
}

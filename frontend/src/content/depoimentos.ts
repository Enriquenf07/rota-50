// Depoimentos REAIS de clientes, com autorização de uso.
// A seção de depoimentos só aparece no site quando esta lista tiver itens.

export type Depoimento = {
  texto: string
  nome: string
  /** ex.: "Viajou para o Japão em 2026" */
  detalhe?: string
}

export const depoimentos: Depoimento[] = []

// Em dev, deixe VITE_API_URL vazio: o proxy do Vite encaminha para o backend.
// Em produção, aponte para a URL pública da API (ex.: https://api.rota50.com.br).
const BASE_URL = (import.meta.env.VITE_API_URL ?? '').replace(/\/$/, '')

export class ApiError extends Error {
  status: number
  /** erros por campo, quando o backend responde 422 */
  campos: Record<string, string>

  constructor(status: number, message: string, campos: Record<string, string> = {}) {
    super(message)
    this.status = status
    this.campos = campos
  }
}

export async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(BASE_URL + path, {
    ...init,
    credentials: 'include', // envia o cookie de sessão do painel
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  })

  if (res.status === 204) return undefined as T

  const body = await res.json().catch(() => null)
  if (!res.ok) {
    throw new ApiError(res.status, body?.error ?? res.statusText, body?.campos ?? {})
  }
  return body as T
}

export function post<T>(path: string, data?: unknown) {
  return api<T>(path, { method: 'POST', body: data === undefined ? '{}' : JSON.stringify(data) })
}

import { appState, pushLog } from './store'

// По умолчанию используется относительный путь: в dev его проксирует Vite,
// в docker-сборке — nginx. Абсолютный URL можно задать через VITE_API_BASE.
export const API_BASE = (import.meta.env.VITE_API_BASE || '/api/v1').replace(/\/+$/, '')

export async function apiRequest(method, path, { query, body } = {}) {
  let url = API_BASE + path
  if (query) {
    const params = new URLSearchParams()
    for (const [key, value] of Object.entries(query)) {
      if (value !== undefined && value !== null && value !== '') {
        params.set(key, String(value))
      }
    }
    const qs = params.toString()
    if (qs) url += '?' + qs
  }

  const started = performance.now()
  const baseEntry = {
    method,
    path: url,
    requestBody: body === undefined ? null : body,
    time: new Date().toISOString(),
  }

  try {
    const init = {
      method,
      headers: { Accept: 'application/json' },
    }
    if (body !== undefined) {
      init.headers['Content-Type'] = 'application/json'
      init.body = JSON.stringify(body)
    }

    const response = await fetch(url, init)
    const text = await response.text()
    let data = null
    if (text) {
      try {
        data = JSON.parse(text)
      } catch {
        data = text
      }
    }

    const result = {
      ok: response.ok,
      status: response.status,
      data,
      durationMs: Math.round(performance.now() - started),
    }
    pushLog({ ...baseEntry, ...result })
    appState.apiOnline = true
    return result
  } catch (error) {
    const result = {
      ok: false,
      status: 0,
      data: null,
      durationMs: Math.round(performance.now() - started),
      error: error?.message || 'Сетевая ошибка',
    }
    pushLog({ ...baseEntry, ...result })
    appState.apiOnline = false
    return result
  }
}

export function errorMessage(result) {
  if (result.error) return result.error
  const data = result.data
  if (data && typeof data === 'object' && !Array.isArray(data)) {
    if (typeof data.error === 'string' && data.error) return data.error
    if (typeof data.message === 'string' && data.message) return data.message
  }
  if (typeof data === 'string' && data.trim()) return data.trim()
  return `HTTP ${result.status}`
}

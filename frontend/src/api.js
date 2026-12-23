export const API_BASE = (import.meta.env.VITE_API_BASE || '/api/v1').replace(/\/+$/, '')

let token = localStorage.getItem('fs_token') || ''

export function getToken() {
  return token
}

export function setAuthToken(value) {
  token = value || ''
  if (token) localStorage.setItem('fs_token', token)
  else localStorage.removeItem('fs_token')
}

export async function apiRequest(method, path, body) {
  try {
    const headers = { Accept: 'application/json' }
    if (token) headers.Authorization = 'Bearer ' + token
    if (body !== undefined) headers['Content-Type'] = 'application/json'

    const response = await fetch(API_BASE + path, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    })
    const text = await response.text()
    let data = null
    if (text) {
      try {
        data = JSON.parse(text)
      } catch {
        data = text
      }
    }
    return { ok: response.ok, status: response.status, data }
  } catch (error) {
    return { ok: false, status: 0, data: null, error: error?.message || 'Сетевая ошибка' }
  }
}

export function errorMessage(result) {
  if (result.error) return result.error
  if (result.data && typeof result.data === 'object' && typeof result.data.error === 'string') {
    return result.data.error
  }
  if (typeof result.data === 'string' && result.data.trim()) return result.data.trim()
  return `HTTP ${result.status}`
}

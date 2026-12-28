import type { InjectionKey } from 'vue'

export const canSignOut: InjectionKey<boolean> = Symbol('canSignOut')
const endpoint = '../api/session'

// Only the browser can attach the HttpOnly cookie. The server also requires a
// non-simple header for every session request, including GET /api/reload.
function request(url: string, options: RequestInit = {}) {
  const headers = new Headers(options.headers)
  headers.set('X-Frp-Dashboard', '1')
  return fetch(url, {
    ...options,
    headers,
    credentials: 'same-origin',
    mode: 'same-origin',
    redirect: 'error',
    cache: 'no-store',
  })
}

export async function dashboardFetch(url: string, options?: RequestInit) {
  const response = await request(url, options)
  if (response.status === 401) window.dispatchEvent(new Event('frp:unauthorized'))
  return response
}

export async function getSession() {
  const response = await request(endpoint, { method: 'GET' })
  if (!response.ok) throw new Error('Session unavailable')
  const { required, authenticated } = await response.json()
  if (typeof required !== 'boolean' || typeof authenticated !== 'boolean') {
    throw new Error('Invalid session response')
  }
  return { required, authenticated }
}

export async function signIn(username: string, password: string) {
  const response = await request(endpoint, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  })
  if (response.status === 401) return false
  if (response.status !== 204) throw new Error('Sign-in failed')
  return true
}

export async function signOut() {
  const response = await request(endpoint, { method: 'DELETE' })
  if (response.status !== 204) throw new Error('Sign-out failed')
}

import { describe, expect, it, vi } from 'vitest'
import { dashboardFetch, signOut } from '../session'

describe('dashboard requests', () => {
  it('preserves request data, marks API calls and reports session expiry', async () => {
    const fetch = vi.fn<typeof globalThis.fetch>().mockResolvedValue(new Response(null, { status: 401 }))
    vi.stubGlobal('fetch', fetch)
    const expired = vi.fn()
    window.addEventListener('frp:unauthorized', expired, { once: true })
    const response = await dashboardFetch('/api/config', {
      method: 'PUT', headers: { 'Content-Type': 'text/plain' }, body: 'serverPort = 7000',
    })
    expect(response.status).toBe(401)
    expect(expired).toHaveBeenCalledOnce()
    const options = fetch.mock.calls[0][1]
    expect(options).toMatchObject({ method: 'PUT', mode: 'same-origin', body: 'serverPort = 7000' })
    const headers = new Headers(options?.headers)
    expect(headers.get('Content-Type')).toBe('text/plain')
    expect(headers.get('X-Frp-Dashboard')).toBe('1')
  })

  it('only treats a confirmed session deletion as a successful sign-out', async () => {
    const fetch = vi.fn<typeof globalThis.fetch>()
      .mockResolvedValueOnce(new Response(null, { status: 503 }))
      .mockResolvedValueOnce(new Response(null, { status: 204 }))
    vi.stubGlobal('fetch', fetch)
    await expect(signOut()).rejects.toThrow()
    await expect(signOut()).resolves.toBeUndefined()
    for (const [url, options] of fetch.mock.calls) {
      expect(url).toBe('../api/session')
      expect(options?.method).toBe('DELETE')
      expect(new Headers(options?.headers).get('X-Frp-Dashboard')).toBe('1')
    }
  })
})

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import UpdateButton from '../components/UpdateButton.vue'
import { locale } from '../i18n'

const initialLocale = locale.value
const checksum = 'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad'
const archivePath = '/opt/frp/frps_0.73.0-ui.11_linux_amd64.tar.gz'
const status = (state: string, allowUpdate = false, extra: Record<string, unknown> = {}) => ({
  product: 'frps',
  platform: 'linux/amd64',
  current: '0.73.0-ui.10',
  latest: '0.73.0-ui.11',
  file: 'frps_0.73.0-ui.11_linux_amd64.tar.gz',
  sha256: checksum,
  size: 3,
  state,
  allowUpdate,
  archivePath: state === 'ready' ? archivePath : undefined,
  ...extra,
})
const reply = (body: unknown, init: ResponseInit = {}) =>
  Response.json(body, { status: 200, ...init })
const deferred = <T>() => {
  let resolve!: (value: T) => void
  const promise = new Promise<T>(done => { resolve = done })
  return { promise, resolve }
}
const downloadButton = '[data-testid=download-update]'
const restartButton = '[data-testid=restart-update]'
const confirmButton = '[data-testid=confirm-upgrade]'
const actionOf = (init?: RequestInit) => init?.body ? JSON.parse(String(init.body)).action : 'read'

beforeEach(() => {
  locale.value = 'en'
  localStorage.clear()
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  vi.useRealTimers()
  locale.value = initialLocale
})

async function render(handler: (request: RequestInit | undefined, url: string) => Promise<Response>, options: { visible?: boolean; product?: 'frpc' | 'frps' } = {}) {
  const request = vi.fn((url: string, init?: RequestInit) => handler(init, url))
  vi.stubGlobal('fetch', request)
  const wrapper = mount(UpdateButton, {
    props: { product: options.product || 'frps' },
    attachTo: document.body,
    global: { stubs: { BaseDialog: {
      props: ['modelValue', 'title'],
      template: '<aside v-if="modelValue" role="dialog" :data-title="title"><slot /><footer><slot name="footer" /></footer></aside>',
    } } },
  })
  if (options.visible) await wrapper.get('.update-trigger').trigger('click')
  await flushPromises()
  return { wrapper, request }
}

describe('dashboard updates', () => {
  it('checks on mount but never offers download or restart without explicit opt-in', async () => {
    const { wrapper, request } = await render(async () => reply(status('available')))
    expect(request).toHaveBeenCalledTimes(1)
    expect(request.mock.calls[0][0]).toBe('/api/update')
    const options = request.mock.calls[0][1]
    expect(JSON.parse(String(options?.body))).toEqual({ action: 'auto' })
    expect(new Headers(options?.headers).get('X-Frp-Dashboard')).toBe('1')
    expect(wrapper.find('.dot').exists()).toBe(true)
    await wrapper.get('.update-trigger').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role=dialog]').attributes('data-title')).toBe('Check for updates')
    expect(wrapper.text()).toContain('0.73.0-ui.10')
    expect(wrapper.text()).toContain('frps_0.73.0-ui.11_linux_amd64.tar.gz')
    expect(wrapper.text()).toContain('Dashboard updates are disabled')
    expect(wrapper.text()).toContain('webServer.allowUpdate = true')
    expect(wrapper.find(downloadButton).exists()).toBe(false)
    expect(wrapper.find(restartButton).exists()).toBe(false)
    expect(wrapper.get('#update-auto').attributes('aria-checked')).toBe('true')
    wrapper.unmount()
  })

  it.each([
    ['en', 'Check for updates', 'Close'],
    ['zh-CN', '检查更新', '关闭'],
    ['ja', 'アップデートを確認', '閉じる'],
  ] as const)('uses %s for the toolbar and dialog', async (language, label, close) => {
    locale.value = language
    const { wrapper } = await render(async () => reply(status('current', false, { latest: '0.73.0-ui.10' })), { visible: true })
    expect(wrapper.get('.update-trigger').attributes('aria-label')).toBe(label)
    expect(wrapper.get('[role=dialog]').attributes('data-title')).toBe(label)
    expect(wrapper.get('.update-footer button').text()).toBe(close)
    expect(wrapper.find('.dot').exists()).toBe(false)
    wrapper.unmount()
  })

  it('remembers disabled automatic checks in the browser and avoids starting them', async () => {
    localStorage.setItem('frp.update.auto', '0')
    const { wrapper, request } = await render(async () => reply(status('idle')))
    expect(request.mock.calls[0][1]?.method).toBeUndefined()
    await wrapper.get('.update-trigger').trigger('click')
    await flushPromises()
    expect(JSON.parse(String(request.mock.calls[1][1]?.body))).toEqual({ action: 'check' })
    expect(wrapper.get('#update-auto').attributes('aria-checked')).toBe('false')
    await wrapper.get('#update-auto').trigger('click')
    await flushPromises()
    expect(localStorage.getItem('frp.update.auto')).toBe('1')
    expect(JSON.parse(String(request.mock.calls[2][1]?.body))).toEqual({ action: 'auto' })
    await wrapper.get('#update-auto').trigger('click')
    expect(localStorage.getItem('frp.update.auto')).toBe('0')
    wrapper.unmount()
  })

  it('reloads every 12 hours while open, stops after disabling and cancels on unmount', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
    const response = reply(status('current'))
    const { wrapper, request } = await render(async () => response.clone())
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(1)
    await wrapper.get('.update-trigger').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(2) // An explicit check from opening the dialog.
    expect(wrapper.get('#update-auto').attributes('aria-checked')).toBe('true')
    await vi.advanceTimersByTimeAsync(12 * 60 * 60 * 1000)
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(3)
    expect(request.mock.calls[2][0]).toBe('/api/update')
    expect(JSON.parse(String(request.mock.calls[2][1]?.body))).toEqual({ action: 'auto' })
    await wrapper.get('#update-auto').trigger('click')
    await vi.advanceTimersByTimeAsync(24 * 60 * 60 * 1000)
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(3)
    await wrapper.get('#update-auto').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(4)
    await vi.advanceTimersByTimeAsync(12 * 60 * 60 * 1000)
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(5)
    wrapper.unmount()
    await vi.advanceTimersByTimeAsync(24 * 60 * 60 * 1000)
    expect(request).toHaveBeenCalledTimes(5)
  })

  it.each([
    ['current', false, {}, "You're up to date"],
    ['ahead', false, {}, "You're running a newer build"],
    ['idle', false, {}, 'Updates not checked yet'],
    ['failed', false, { error: 'limited' }, 'GitHub rate limit reached'],
    ['failed', false, { error: 'unsupported' }, 'does not support'],
    ['failed', false, { error: 'invalid' }, 'invalid release information'],
  ] as const)('renders %s with its own actionable message', async (state, allowUpdate, extra, copy) => {
    const { wrapper } = await render(async () => reply(status(state, allowUpdate, extra)), { visible: true })
    expect(wrapper.get('.update-hero').text()).toContain(copy)
    expect(wrapper.find('.release-card').exists()).toBe(false)
    expect(wrapper.find('[data-testid=confirm-upgrade]').exists()).toBe(false)
    expect(wrapper.findAll('.update-footer button')[1].attributes('disabled')).toBeUndefined()
    wrapper.unmount()
  })

  it('disables automatic checks and informs the user when the password is missing', async () => {
    const { wrapper, request } = await render(async () => new Response(null, { status: 403 }))
    expect(request).toHaveBeenCalledTimes(1)
    await wrapper.get('.update-trigger').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('webServer.password')
    expect(wrapper.get('#update-auto').attributes('aria-checked')).toBe('false')
    expect(wrapper.get('#update-auto').attributes('disabled')).toBeDefined()
    expect(request).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it.each([
    ['stale release', reply(status('available', true, { error: 'stale' }), { status: 409 }), 'changed'],
    ['legacy archive', new Response(new ArrayBuffer(2), { headers: { 'Content-Type': 'application/octet-stream' } }), 'Could not read'],
    ['JSON error with 200', reply({ state: 'current' }), 'Could not read'],
    ['session expired', new Response(null, { status: 401 }), 'session'],
    ['concurrent update', new Response(null, { status: 409 }), 'in progress'],
  ] as const)('rejects %s without saving', async (_, response, copy) => {
    const { wrapper } = await render(async init => actionOf(init) === 'download'
      ? response.clone() : reply(status('available', true)), { visible: true })
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    await wrapper.get(downloadButton).trigger('click')
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toContain(copy)
    expect(click).not.toHaveBeenCalled()
    expect(wrapper.find(restartButton).exists()).toBe(false)
    wrapper.unmount()
  })

  it('downloads on the server, shows byte progress, and keeps polling in the background without installing', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
    const pending = deferred<Response>()
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    const { wrapper, request } = await render(async (init, url) => {
      expect(url).toBe('/api/update')
      switch (actionOf(init)) {
        case 'auto': return reply(status('available', true))
        case 'download': return reply(status('downloading', true, { received: 1 }), { status: 202 })
        case 'read': return pending.promise
        default: return reply(status('ready', true))
      }
    }, { visible: true })
    expect(wrapper.get(downloadButton).text()).toContain('Download to server')
    await wrapper.get(downloadButton).trigger('click')
    await flushPromises()
    expect(JSON.parse(String(request.mock.calls[1][1]?.body))).toEqual({
      action: 'download', version: '0.73.0-ui.11', sha256: checksum,
    })
    const progress = wrapper.get('progress')
    expect(progress.attributes('value')).toBe('1')
    expect(progress.attributes('max')).toBe('3')
    expect(wrapper.get('.transfer').text()).toContain('33%')
    expect(wrapper.get('.transfer').text()).toContain('1 B / 3 B')
    expect(wrapper.find(restartButton).exists()).toBe(false)
    await wrapper.get('.update-footer button').trigger('click')
    await vi.advanceTimersByTimeAsync(2000)
    // A slow status response must not start a second concurrent poll.
    expect(request).toHaveBeenCalledTimes(3)
    expect(request.mock.calls[2][1]?.method).toBeUndefined()
    pending.resolve(reply(status('ready', true)))
    await flushPromises()
    await vi.advanceTimersByTimeAsync(2000)
    expect(request).toHaveBeenCalledTimes(3)
    await wrapper.get('.update-trigger').trigger('click')
    await flushPromises()
    expect(wrapper.get('.release-card code').text()).toBe(archivePath)
    expect(wrapper.get('.update-hero').text()).toContain('SHA-256 verified')
    expect(wrapper.find(downloadButton).exists()).toBe(false)
    expect(wrapper.find(restartButton).exists()).toBe(true)
    expect(click).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it.each([
    ['zh-CN', '重启并更新', '请重新登录'],
    ['ja', '再起動して更新', '再度ログイン'],
    ['en', 'Restart and update', 'Sign in again'],
  ] as const)('requires explicit restart confirmation in %s with version, backup and sign-in guidance', async (language, label, note) => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
    locale.value = language
    const { wrapper, request } = await render(async init => actionOf(init) === 'restart'
      ? reply(status('restarting', true), { status: 202 }) : reply(status('ready', true)), { visible: true })
    expect(wrapper.get(restartButton).text()).toContain(label)
    await wrapper.get(restartButton).trigger('click')
    expect(wrapper.get('.confirm-copy').text()).toContain('frps.0.73.0-ui.10.bak')
    expect(wrapper.get('.confirm-copy').text()).toContain(note)
    await vi.advanceTimersByTimeAsync(12 * 60 * 60 * 1000)
    expect(request).toHaveBeenCalledTimes(1)
    await wrapper.get(confirmButton).trigger('click')
    await flushPromises()
    expect(JSON.parse(String(request.mock.calls[1][1]?.body))).toEqual({
      action: 'restart', version: '0.73.0-ui.11', sha256: checksum, confirm: true,
    })
    expect(wrapper.get('.update-hero').text()).toContain(note)
    expect(wrapper.find(restartButton).exists()).toBe(false)
    wrapper.unmount()
    await vi.advanceTimersByTimeAsync(5000)
    expect(request).toHaveBeenCalledTimes(2)
  })

  it('survives a dropped restart response, polls through downtime and returns to login without a repeat POST', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
    const unauthorized = vi.fn()
    window.addEventListener('frp:unauthorized', unauthorized, { once: true })
    let polls = 0
    const { wrapper, request } = await render(async init => {
      switch (actionOf(init)) {
        case 'restart': throw new Error('Connection reset')
        case 'read': return new Response(null, { status: ++polls === 1 ? 502 : 401 })
        default: return reply(status('ready', true))
      }
    }, { visible: true })
    await wrapper.get(restartButton).trigger('click')
    await wrapper.get(confirmButton).trigger('click')
    await flushPromises()
    expect(wrapper.get('.update-hero').text()).toContain('Waiting for frps')
    await vi.advanceTimersByTimeAsync(5000)
    expect(unauthorized).toHaveBeenCalledOnce()
    expect(request.mock.calls.map(([, init]) => actionOf(init))).toEqual(['auto', 'restart', 'read', 'read'])
    expect(wrapper.get('[role=alert]').text()).toContain('session')
    wrapper.unmount()
  })

  it('bounds restart polling and lets the operator refresh status without repeating the restart', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
    const { wrapper, request } = await render(async () => reply(status('restarting', true)), { visible: true })
    await vi.advanceTimersByTimeAsync(60_000)
    expect(wrapper.get('[role=alert]').text()).toContain('timed out')
    const attempts = request.mock.calls.length
    await vi.advanceTimersByTimeAsync(30_000)
    expect(request).toHaveBeenCalledTimes(attempts)
    const refresh = wrapper.findAll('.update-footer button')[1]
    expect(refresh.text()).toContain('Refresh status')
    await refresh.trigger('click')
    await flushPromises()
    expect(actionOf(request.mock.calls[attempts][1])).toBe('read')
    wrapper.unmount()
  })

  it.each([
    ['current', {}, 'did not restart'],
    ['ready', { error: 'restart' }, 'did not restart'],
    ['ready', { error: 'rollback' }, 'could not be restored safely'],
    ['ready', { error: 'install' }, 'could not be replaced'],
    ['ready', { error: 'config' }, 'configuration check failed'],
  ] as const)('does not report a successful update for a previous version or failed restart (%s, %o)', async (state, extra, copy) => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
    const { wrapper } = await render(async init => actionOf(init) === 'read'
      ? reply(status(state, true, extra)) : reply(status('restarting', true)), { visible: true })
    await vi.advanceTimersByTimeAsync(2000)
    expect(wrapper.text()).not.toContain("You're up to date")
    expect(wrapper.get('[role=alert]').text()).toContain(copy)
    expect(wrapper.find('.update-hero.success').exists()).toBe(false)
    expect(wrapper.find(restartButton).exists()).toBe(state === 'ready' && extra.error !== 'rollback')
    wrapper.unmount()
  })

  it('accepts a current version only after it matches the requested release', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
    const { wrapper, request } = await render(async init => actionOf(init) === 'read'
      ? reply(status('current', true, { current: '0.73.0-ui.11' }))
      : reply(status('restarting', true)), { visible: true })
    await vi.advanceTimersByTimeAsync(5000)
    expect(request).toHaveBeenCalledTimes(2)
    expect(wrapper.get('.update-hero.success').text()).toContain("You're up to date")
    wrapper.unmount()
  })

  it.each([
    ['save', 'free space'], ['checksum', 'verification failed'],
  ])('shows asynchronous %s failures and clears them after a successful retry', async (error, copy) => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
    const { wrapper } = await render(async init => {
      switch (actionOf(init)) {
        case 'read': return reply(status('available', true, { error }))
        case 'download': return reply(status('ready', true))
        default: return reply(status('downloading', true, { received: 3 }))
      }
    }, { visible: true })
    expect(wrapper.get('.update-hero').text()).toContain('Verifying and saving')
    await vi.advanceTimersByTimeAsync(1000)
    expect(wrapper.get('[role=alert]').text()).toContain(copy)
    await wrapper.get(downloadButton).trigger('click')
    await flushPromises()
    expect(wrapper.find('[role=alert]').exists()).toBe(false)
    expect(wrapper.get('.release-card code').text()).toBe(archivePath)
    wrapper.unmount()
  })

  it.each([
    ['ready', { archivePath: '' }], ['ready', { allowUpdate: false }], ['downloading', { received: 4 }],
  ] as const)('rejects invalid %s metadata (%o)', async (state, extra) => {
    const { wrapper } = await render(async () => reply(status(state, true, extra)), { visible: true })
    expect(wrapper.get('[role=alert]').text()).toContain('Could not read')
    expect(wrapper.find(restartButton).exists()).toBe(false)
    wrapper.unmount()
  })

  it.each([
    'frpc_0.73.0-ui.11_linux_amd64.tar.gz',
    'frps_0.73.0-ui.12_linux_amd64.tar.gz',
    'frp_0.73.0-ui.11_windows_amd64.zip',
  ])('rejects a mismatched archive: %s', async file => {
    const { wrapper } = await render(async () => reply(status('available', true, { file })), { visible: true })
    expect(wrapper.findAll('[role=alert]')).toHaveLength(1)
    expect(wrapper.text()).toContain('Could not read')
    expect(wrapper.find(downloadButton).exists()).toBe(false)
    wrapper.unmount()
  })

  it('accepts a combined Windows package on the client', async () => {
    const { wrapper } = await render(async () => reply(status('available', true, {
      product: 'frpc', platform: 'windows/amd64', file: 'frp_0.73.0-ui.11_windows_amd64.zip',
    })), { visible: true, product: 'frpc' })
    expect(wrapper.text()).toContain('Download to client')
    wrapper.unmount()
  })

  it('accepts server-reported errors and ignores a late reply after unmount', async () => {
    const pending = deferred<Response>()
    const { wrapper, request } = await render(() => pending.promise)
    wrapper.unmount()
    pending.resolve(reply(status('failed', false, { error: 'network' })))
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(1)

    const second = await render(async (init, url) => {
      if (url !== '/api/update') throw new Error('Unexpected download request')
      if (!init?.body) return await new Promise<Response>(() => {})
      return reply(status('failed', true, { error: 'install' }))
    }, { visible: true })
    expect(second.wrapper.text()).toContain('could not be replaced')
    second.wrapper.unmount()
  })

  it('rejects a response tagged for the other product', async () => {
    const { wrapper } = await render(async (init, url) => {
      if (url !== '/api/update') throw new Error('Unexpected download request')
      if (!init?.body) return await new Promise<Response>(() => {})
      return reply({ ...status('available'), product: 'frpc' })
    })
    await wrapper.get('.update-trigger').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Could not read')
    expect(wrapper.find('.dot').exists()).toBe(false)
    wrapper.unmount()
  })
})

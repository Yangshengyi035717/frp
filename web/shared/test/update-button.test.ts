import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import UpdateButton from '../components/UpdateButton.vue'
import { locale } from '../i18n'

const initialLocale = locale.value
const checksum = 'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad'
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
  ...extra,
})
const reply = (body: unknown, init: ResponseInit = {}) =>
  Response.json(body, { status: 200, ...init })
const deferred = <T>() => {
  let resolve!: (value: T) => void
  const promise = new Promise<T>(done => { resolve = done })
  return { promise, resolve }
}
const digest = vi.fn(async (_algorithm: string, _data: ArrayBuffer) => new Uint8Array(32).buffer)
const createObjectURL = vi.fn((_blob: Blob) => 'blob:sample')
const revokeObjectURL = vi.fn()

beforeEach(() => {
  locale.value = 'en'
  localStorage.clear()
  digest.mockClear()
  createObjectURL.mockClear()
  revokeObjectURL.mockClear()
  vi.stubGlobal('crypto', { subtle: { digest } })
  vi.stubGlobal('URL', { createObjectURL, revokeObjectURL })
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
  it('checks on mount, marks API calls and exposes a complete update with optional installation', async () => {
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
    expect(wrapper.text()).toContain('Program replacement is off')
    expect(wrapper.text()).toContain('webServer.allowUpdate = true')
    expect(wrapper.text()).toContain('Download new version')
    expect(wrapper.text()).not.toContain('Upgrade program')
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
    ['pending', true, {}, 'Update pending restart'],
    ['idle', false, {}, 'Updates not checked yet'],
    ['failed', false, { error: 'limited' }, 'GitHub rate limit reached'],
    ['failed', false, { error: 'unsupported' }, 'does not support'],
    ['failed', false, { error: 'invalid' }, 'invalid release information'],
  ] as const)('renders %s with its own actionable message', async (state, allowUpdate, extra, copy) => {
    const { wrapper } = await render(async () => reply(status(state, allowUpdate, extra)), { visible: true })
    expect(wrapper.get('.update-hero').text()).toContain(copy)
    expect(wrapper.find('.release-card').exists()).toBe(false)
    expect(wrapper.find('[data-testid=confirm-upgrade]').exists()).toBe(false)
    // A pending replacement is not retried, even when manually checking again.
    const controls = wrapper.findAll('.update-footer button')
    if (state === 'pending') expect(controls[1].attributes('disabled')).toBeDefined()
    else expect(controls[1].attributes('disabled')).toBeUndefined()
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
    ['stale release', reply({ ...status('available'), error: 'stale' }, { status: 409 }), 'changed'],
    ['truncated archive', new Response(new ArrayBuffer(2), { headers: { 'Content-Type': 'application/octet-stream' } }), 'verification'],
    ['wrong digest', new Response(new TextEncoder().encode('abc'), { headers: { 'Content-Type': 'application/octet-stream' } }), 'verification'],
    ['JSON error with 200', new Response('{"state":"current"}', { headers: { 'Content-Type': 'application/json' } }), 'Could not read'],
    ['session expired', new Response(null, { status: 401 }), 'session'],
    ['concurrent update', new Response(null, { status: 409 }), 'in progress'],
  ])('rejects %s without saving', async (_, response, copy) => {
    const expected = response
    const { wrapper } = await render(async (init, url) => {
      if (url !== '/api/update') throw new Error('Download request was not routed to the artificial response')
      if (!init?.body || JSON.parse(String(init.body)).action !== 'download') return reply(status('available'))
      return expected.clone()
    }, { visible: true })
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    // These stub dialogs render simultaneously; fire the download ActionButton explicitly.
    const download = wrapper.findAll('.update-footer .action-button')[2]
    if (typeof response.clone === 'function' && response.status === 409) {
      expect(download.attributes('class')).toContain('primary')
    }
    await download.trigger('click')
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toContain(copy)
    expect(createObjectURL).not.toHaveBeenCalled()
    expect(click).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('verifies SHA-256, hands the exact filename to the browser and releases the URL', async () => {
    const data = new TextEncoder().encode('abc')
    digest.mockResolvedValueOnce(new Uint8Array(
      checksum.match(/../g)!.map(byte => parseInt(byte, 16)),
    ).buffer)
    const { wrapper } = await render(async (init) => {
      if (!init?.body || JSON.parse(String(init.body)).action !== 'download') return reply(status('available', false))
      return new Response(data, { headers: { 'Content-Type': 'application/octet-stream; charset=binary' } })
    }, { visible: true })
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    await wrapper.findAll('.update-footer .action-button')[2].trigger('click')
    await flushPromises()
    expect(digest).toHaveBeenCalledOnce()
    expect(digest.mock.calls[0][0]).toBe('SHA-256')
    expect(new Blob([digest.mock.calls[0][1]]).size).toBe(data.byteLength)
    expect(createObjectURL).toHaveBeenCalledOnce()
    const anchor = click.mock.instances[0] as unknown as HTMLAnchorElement
    expect(anchor.download).toBe('frps_0.73.0-ui.11_linux_amd64.tar.gz')
    expect(anchor.href).toBe('blob:sample')
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:sample')
    expect(wrapper.get('[role=status]').text()).toContain('handed to your browser')
    wrapper.unmount()
  })

  it('asks for explicit confirmation before replacing the running program, then waits for restart', async () => {
    const { wrapper, request } = await render(async (init, url) => {
      if (url !== '/api/update') throw new Error('Unexpected download request')
      const action = JSON.parse(String(init?.body)).action
      return reply(status(action === 'install' ? 'pending' : 'available', true))
    }, { visible: true })
    const buttons = wrapper.findAll('.update-footer .action-button')
    expect(buttons).toHaveLength(4)
    const upgrade = buttons[3]
    await upgrade.trigger('click')
    expect(request.mock.calls.filter(([, init]) => JSON.parse(String(init?.body)).action === 'install')).toHaveLength(0)
    expect(wrapper.find('[data-testid=confirm-upgrade]').exists()).toBe(true)
    await wrapper.get('[data-testid=confirm-upgrade]').trigger('click')
    await flushPromises()
    expect(request.mock.calls[request.mock.calls.length - 1]?.[1]?.body).toBe(JSON.stringify({
      action: 'install', version: '0.73.0-ui.11', sha256: checksum, confirm: true,
    }))
    expect(wrapper.get('[role=dialog]').text()).toContain('Update pending restart')
    expect(wrapper.get('[role=dialog]').text()).toContain('frps.0.73.0-ui.10.bak')
    expect(wrapper.get('[role=dialog]').text()).toContain('Restart frps manually')
    wrapper.unmount()
  })

  it('does not replace the selected release while confirming or waiting for restart', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
    const { wrapper, request } = await render(async init => {
      const { action } = JSON.parse(String(init?.body))
      return reply(status(action === 'install' ? 'pending' : 'available', true))
    }, { visible: true })
    await wrapper.findAll('.update-footer .action-button')[3].trigger('click')
    await vi.advanceTimersByTimeAsync(12 * 60 * 60 * 1000)
    expect(request).toHaveBeenCalledTimes(1)
    await wrapper.get('[data-testid=confirm-upgrade]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Update pending restart')
    await vi.advanceTimersByTimeAsync(24 * 60 * 60 * 1000)
    expect(request).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('clears the previous error after a successful download retry', async () => {
    let tries = 0
    const { wrapper } = await render(async init => {
      if (JSON.parse(String(init?.body)).action !== 'download') return reply(status('available'))
      return new Response(++tries === 1 ? 'ab' : 'abc', { headers: { 'Content-Type': 'application/octet-stream' } })
    }, { visible: true })
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    digest.mockResolvedValueOnce(new Uint8Array(checksum.match(/../g)!.map(byte => parseInt(byte, 16))).buffer)
    const download = wrapper.findAll('.update-footer .action-button')[2]
    await download.trigger('click')
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toContain('verification')
    await download.trigger('click')
    await flushPromises()
    expect(wrapper.find('[role=alert]').exists()).toBe(false)
    expect(wrapper.get('[role=status]').text()).toContain('handed to your browser')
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
    expect(wrapper.text()).not.toContain('Upgrade program')
    wrapper.unmount()
  })

  it('accepts a combined Windows package on the client', async () => {
    const { wrapper } = await render(async () => reply(status('available', false, {
      product: 'frpc', platform: 'windows/amd64', file: 'frp_0.73.0-ui.11_windows_amd64.zip',
    })), { visible: true, product: 'frpc' })
    expect(wrapper.text()).toContain('frpc.toml')
    expect(wrapper.text()).toContain('Download new version')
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

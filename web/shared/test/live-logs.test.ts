import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import LiveLogs from '../components/LiveLogs.vue'
import { locale } from '../i18n'

const initialLocale = locale.value
beforeEach(() => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  locale.value = 'en'
})
afterEach(() => {
  vi.useRealTimers()
  locale.value = initialLocale
})

const entry = (id: number, line: string, level = 'info') => ({ id, level, line })
const page = (entries: ReturnType<typeof entry>[], cursor = 'next', reset = false, limit = 2) =>
  Response.json({ entries, cursor, reset, limit })

async function render(request: typeof fetch, product: 'frpc' | 'frps' = 'frpc') {
  vi.stubGlobal('fetch', request)
  const wrapper = mount(LiveLogs, { props: { product } })
  await flushPromises()
  return wrapper
}

async function tick(ms = 1500) {
  await vi.advanceTimersByTimeAsync(ms)
  await flushPromises()
}

describe('LiveLogs', () => {
  it('recovers a stalled poll from the last cursor and ignores the late response', async () => {
    let finish!: (response: Response) => void
    const request = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(page([entry(1, 'saved')], 'good'))
      .mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
      .mockResolvedValueOnce(page([entry(2, 'back online')], 'current'))
      .mockResolvedValueOnce(page([], 'current'))
    const wrapper = await render(request)
    await tick()
    await tick(15_000)
    expect(request.mock.calls[1][1]?.signal?.aborted).toBe(true)
    expect(wrapper.get('[role=status]').text()).toBe('Reconnecting')
    expect(wrapper.get('.log-line').text()).toBe('saved')
    await tick()
    expect(request.mock.calls[2][0]).toBe('../api/logs?after=good')
    expect(wrapper.get('[role=status]').text()).toBe('Live')
    finish(page([entry(2, 'late')], 'wrong', true))
    await tick()
    expect(request.mock.calls[3][0]).toBe('../api/logs?after=current')
    expect(request).toHaveBeenCalledTimes(4)
    expect(wrapper.findAll('.log-line').map(row => row.text())).toEqual(['saved', 'back online'])
    wrapper.unmount()
  })

  it('warns when resuming outside the retained window but not on the initial reset', async () => {
    const request = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(page([entry(1, 'before')], 'old', true))
      .mockResolvedValueOnce(page([entry(9, 'after')], 'fresh', true))
      .mockResolvedValueOnce(page([entry(10, 'now')], 'latest'))
      .mockResolvedValueOnce(page([], 'restarted', true))
      .mockResolvedValueOnce(new Response(null, { status: 503 }))
      .mockResolvedValueOnce(page([], 'other', true))
    const wrapper = await render(request, 'frps')
    expect(wrapper.find('.history-reset').exists()).toBe(false)
    await wrapper.get('button.outline').trigger('click')
    await wrapper.get('button.outline').trigger('click')
    await flushPromises()
    expect(wrapper.get('.history-reset').text()).toContain('Some entries may be missing')
    expect(wrapper.get('.log-line').text()).toBe('after')
    locale.value = 'zh-CN'
    await tick()
    expect(wrapper.get('.history-reset').text()).toContain('部分日志可能缺失')
    await wrapper.get('.history-reset button').trigger('click')
    expect(wrapper.find('.history-reset').exists()).toBe(false)
    locale.value = 'ja'
    await tick()
    expect(wrapper.get('.history-reset').text()).toContain('一部のログ')
    expect(wrapper.find('.log-line').exists()).toBe(false)
    await tick()
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.find('.history-reset').exists()).toBe(false)
    wrapper.unmount()
  })

  it('polls serially with an opaque cursor, bounds the list and replaces it on reset', async () => {
    let finish!: (response: Response) => void
    const request = vi.fn<typeof fetch>()
      .mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
      .mockResolvedValueOnce(page([entry(3, 'three')]))
      .mockResolvedValueOnce(page([entry(1, 'new process')], 'restart', true))
      .mockResolvedValueOnce(page([]))
    const wrapper = await render(request)
    const rows = () => wrapper.findAll('.log-line').map(row => row.text())

    await tick(4000)
    expect(request).toHaveBeenCalledTimes(1)
    const [url, options] = request.mock.calls[0]
    expect(url).toBe('../api/logs')
    expect(new Headers(options?.headers).get('X-Frp-Dashboard')).toBe('1')
    finish(page([entry(1, 'one'), entry(2, 'two')], 'a/b?c&d=+'))
    await flushPromises()
    expect(rows()).toEqual(['one', 'two'])
    await tick()
    expect(request.mock.calls[1][0]).toBe('../api/logs?after=a%2Fb%3Fc%26d%3D%2B')
    expect(rows()).toEqual(['two', 'three'])
    await tick()
    expect(rows()).toEqual(['new process'])
    await tick()
    expect(request.mock.calls[3][0]).toBe('../api/logs?after=restart')
    expect(rows()).toEqual(['new process'])
    wrapper.unmount()
    await tick()
    expect(request).toHaveBeenCalledTimes(4)
  })

  it('freezes the snapshot and scroll position until resumed, even if a late response arrives', async () => {
    let finish!: (response: Response) => void
    const request = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(page([entry(1, 'first')]))
      .mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
      .mockResolvedValueOnce(page([entry(2, 'second')]))
      .mockImplementationOnce(() => new Promise(() => {}))
    const wrapper = await render(request)
    const view = wrapper.get<HTMLElement>('[role=region]')
    const toggle = wrapper.get('button.outline')
    Object.defineProperties(view.element, { scrollHeight: { value: 900 }, clientHeight: { value: 400 } })
    await tick()
    await toggle.trigger('click')
    expect(request.mock.calls[1][1]?.signal?.aborted).toBe(true)
    view.element.scrollTop = 40
    finish(page([entry(2, 'late')], 'stale'))
    await tick(20_000)
    expect(request).toHaveBeenCalledTimes(2)
    expect(view.text()).toBe('first')
    expect(view.element.scrollTop).toBe(40)
    await toggle.trigger('click')
    await flushPromises()
    expect(request.mock.calls[2][0]).toBe('../api/logs?after=next')
    expect(view.text()).toContain('second')
    expect(view.element.scrollTop).toBe(900)
    view.element.scrollTop = 100
    await view.trigger('scroll')
    expect(toggle.text()).toBe('Resume')
    await tick()
    expect(request).toHaveBeenCalledTimes(3)
    await toggle.trigger('click')
    wrapper.unmount()
    expect(request.mock.calls[3][1]?.signal?.aborted).toBe(true)
    await tick(20_000)
    expect(request).toHaveBeenCalledTimes(4)
  })

  it.each(['frpc', 'frps'] as const)('exports only the matching raw lines for %s', async product => {
    const first = '2026-12-29 09:48:29.102 [W] [client/service.go:123] <b>Ready</b>'
    const last = ' READY 已连接 '
    const request = vi.fn<typeof fetch>().mockResolvedValueOnce(page([
      entry(1, first, 'warn'), entry(2, 'not ready'), entry(3, 'other', 'warn'), entry(4, last, 'warn'),
    ], 'next', false, 1000))
    const wrapper = await render(request, product)
    await wrapper.get('input').setValue('rEaDy')
    await wrapper.get('select').setValue('warn')
    expect(wrapper.findAll('.log-line').map(row => row.element.textContent)).toEqual([first, last])
    expect(wrapper.find('b').exists()).toBe(false)
    expect(wrapper.get('button.primary').text()).toContain('(2)')

    const createObjectURL = vi.fn((_blob: Blob) => 'blob:logs')
    const revokeObjectURL = vi.fn()
    vi.stubGlobal('URL', { createObjectURL, revokeObjectURL })
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    await wrapper.get('button.primary').trigger('click')
    const anchor = click.mock.instances[0] as unknown as HTMLAnchorElement
    expect(anchor.download.startsWith(product + '-')).toBe(true)
    expect(anchor.download.endsWith('.log')).toBe(true)
    expect(anchor.href).toBe('blob:logs')
    expect(revokeObjectURL).toHaveBeenCalledWith(anchor.href)
    const reader = new FileReader()
    const contents = new Promise(resolve => { reader.onload = () => resolve(reader.result) })
    reader.readAsText(createObjectURL.mock.calls[0][0])
    expect(await contents).toBe(first + '\n' + last + '\n')

    await wrapper.get('input').setValue('absent')
    expect(wrapper.get('button.primary').attributes('disabled')).toBeDefined()
    expect(wrapper.text()).toContain('No matching entries')
    expect(request).toHaveBeenCalledTimes(1)
  })

  it.each([[403, 'webServer.password'], [503, 'unavailable']] as const)(
    'clears stale records on %i and waits for a manual refresh', async (status, message) => {
      const request = vi.fn<typeof fetch>()
        .mockResolvedValueOnce(page([entry(1, 'previous')]))
        .mockResolvedValueOnce(new Response(null, { status }))
        .mockResolvedValueOnce(page([]))
      const wrapper = await render(request)
      await tick()
      expect(wrapper.get('[role=alert]').text()).toContain(message)
      expect(wrapper.text()).not.toContain('previous')
      await tick(4500)
      expect(request).toHaveBeenCalledTimes(2)
      await wrapper.get('button').trigger('click')
      await flushPromises()
      expect(request.mock.calls[2][0]).toBe('../api/logs')
      expect(wrapper.text()).toContain('No logs yet')
    },
  )

  it('keeps the last good cursor on connection errors and translates the current state', async () => {
    const request = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(page([entry(1, 'first')]))
      .mockRejectedValueOnce(new Error('Disconnected'))
      .mockResolvedValueOnce(page([entry(2, 'second')]))
    const wrapper = await render(request)
    locale.value = 'zh-CN'
    await tick()
    expect(wrapper.get('[role=status]').text()).toBe('正在重连')
    expect(wrapper.get('.log-line').text()).toBe('first')
    locale.value = 'ja'
    await tick()
    expect(request.mock.calls[2][0]).toBe('../api/logs?after=next')
    expect(wrapper.get('[role=status]').text()).toBe('ライブ')
    expect(wrapper.findAll('.log-line')).toHaveLength(2)
  })
})

import { h, nextTick, reactive } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { ElForm } from 'element-plus'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { locale } from '@shared/i18n'
import ProxyRemoteSection from '../src/components/proxy-form/ProxyRemoteSection.vue'
import { useProxyStore } from '../src/stores/proxy'
import { createDefaultProxyForm, formToStoreProxy, storeProxyToForm, type ProxyFormData } from '../src/types'

const initialLocale = locale.value
afterEach(() => { locale.value = initialLocale })

function mountRemote(data: Partial<ProxyFormData> = {}, editing = false) {
  const form = reactive({ ...createDefaultProxyForm(), ...data })
  const wrapper = mount(ElForm, {
    props: { model: form },
    slots: { default: () => h(ProxyRemoteSection, { modelValue: form, editing }) },
  })
  return { form, wrapper, lookup: wrapper.get('button') }
}

const credentials = { tunnelID: 'test-id', tunnelKey: 'mock-key' }
const result = (remotePort: number) => Response.json({ remotePort, autoAssignPortsOnly: true })

describe('remote port assignment', () => {
  it.each(['tcp', 'udp'] as const)('requires a server-bound port for %s and never submits a fixed port', async type => {
    const request = vi.fn<typeof fetch>().mockResolvedValueOnce(result(7123))
    vi.stubGlobal('fetch', request)
    const { form, wrapper, lookup } = mountRemote({ type, localPort: 8080, remotePort: 9100, loadBalancerGroup: 'old' })
    expect(lookup.attributes('disabled')).toBeDefined()
    expect(wrapper.find('input[type=number]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('9100')
    await expect(wrapper.vm.validate()).rejects.toMatchObject({ tunnelID: expect.anything(), tunnelKey: expect.anything() })
    await wrapper.get('input[type=text]').setValue(' test-id ')
    await wrapper.get('input[type=password]').setValue(credentials.tunnelKey)
    expect(request).not.toHaveBeenCalled()
    await expect(wrapper.vm.validate()).rejects.toHaveProperty('remotePort')
    await lookup.trigger('click')
    await flushPromises()
    const [url, options] = request.mock.calls[0]
    expect(url).toBe('../api/tunnel/resolve')
    expect(options).toMatchObject({ method: 'POST', mode: 'same-origin', cache: 'no-store' })
    expect(new Headers(options?.headers).get('X-Frp-Dashboard')).toBe('1')
    expect(JSON.parse(String(options?.body))).toEqual({ type, ...credentials })
    expect(wrapper.get('output').text()).toBe('7123')
    await expect(wrapper.vm.validate()).resolves.toBe(true)
    expect(formToStoreProxy(form)[type]).toEqual({ ...credentials, remotePort: 0, localPort: 8080 })
    await wrapper.get('input[type=password]').setValue('changed')
    expect(wrapper.text()).not.toContain('7123')
    await expect(wrapper.vm.validate()).rejects.toHaveProperty('remotePort')
  })

  it('ignores a stale lookup and invalidates the result when the protocol changes', async () => {
    let finish!: (response: Response) => void
    const request = vi.fn<typeof fetch>()
      .mockReturnValueOnce(new Promise<Response>(resolve => { finish = resolve }))
      .mockResolvedValueOnce(result(8001))
    vi.stubGlobal('fetch', request)
    const { form, wrapper, lookup } = mountRemote(credentials)
    await lookup.trigger('click')
    await expect(wrapper.vm.validate()).rejects.toHaveProperty('remotePort')
    await wrapper.get('input[type=text]').setValue('other-id')
    expect(request.mock.calls[0][1]?.signal?.aborted).toBe(true)
    await lookup.trigger('click')
    await flushPromises()
    finish(result(8888))
    await flushPromises()
    expect(wrapper.get('output').text()).toBe('8001')
    form.type = 'udp'
    await nextTick()
    await expect(wrapper.vm.validate()).rejects.toHaveProperty('remotePort')
    form.type = 'http'
    await nextTick()
    await expect(wrapper.vm.validate()).resolves.toBe(true)
    expect(formToStoreProxy(form).http).toEqual({})
  })

  it('does not allow a failed lookup or malformed response, and localizes errors without echoing secrets', async () => {
    const request = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(Response.json({ msg: credentials.tunnelKey }, { status: 403 }))
      .mockResolvedValueOnce(new Response(null, { status: 503 }))
      .mockResolvedValueOnce(result(0))
      .mockResolvedValueOnce(result(65536))
    vi.stubGlobal('fetch', request)
    const { wrapper, lookup } = mountRemote(credentials)
    await lookup.trigger('click')
    await flushPromises()
    for (const [lang, button, error] of [
      ['en', 'Get port', 'Check the tunnel ID'],
      ['zh-CN', '获取端口', '请检查隧道 ID'],
      ['ja', 'ポートを取得', 'トンネル ID'],
    ] as const) {
      locale.value = lang
      await nextTick()
      expect(lookup.text()).toBe(button)
      expect(wrapper.get('[role=alert]').text()).toContain(error)
      expect(wrapper.text()).not.toContain(credentials.tunnelKey)
    }
    locale.value = 'en'
    for (let i = 0; i < 3; i++) {
      await lookup.trigger('click')
      await flushPromises()
      expect(wrapper.get('[role=alert]').text()).toContain('Check the frps connection')
      await expect(wrapper.vm.validate()).rejects.toHaveProperty('remotePort')
    }
  })

  it('never echoes a saved key and requires a fresh key to edit an existing tunnel', async () => {
    const form = storeProxyToForm({ name: 'web', type: 'tcp', tcp: { ...credentials, remotePort: 8001 } })
    expect(form.tunnelKey).toBe('')
    const { wrapper, lookup } = mountRemote(form, true)
    expect(lookup.attributes('disabled')).toBeDefined()
    await expect(wrapper.vm.validate()).rejects.toHaveProperty('tunnelKey')
    const detail = mount(ProxyRemoteSection, { props: { modelValue: form, readonly: true } })
    expect(detail.find('input[type=password]').exists()).toBe(false)
    expect(detail.find('button').exists()).toBe(false)
    const shown = () => detail.findAll('input').map(input => input.element.value)
    expect(shown()).toEqual(['test-id', '8001'])
    await detail.setProps({ modelValue: { ...form, tunnelID: '' } })
    expect(shown()).toEqual(['8001'])
  })

  it('shows the assigned address only when a runtime assignment exists', () => {
    setActivePinia(createPinia())
    const store = useProxyStore()
    const proxy = { name: 'web', type: 'tcp' as const, tcp: { localPort: 8080 } }
    expect(storeProxyToForm(proxy).remotePort).toBe(0)
    const def = formToStoreProxy(storeProxyToForm(proxy))
    const status = store.storeProxyWithStatus(def)
    expect(status.remote_addr).toBe('')
    store.proxies = [{ ...status, status: 'running', remote_addr: 'example.org:8100' }]
    expect(store.storeProxyWithStatus(def).remote_addr).toBe('example.org:8100')
    expect(storeProxyToForm(def).remotePort).toBe(0)
  })
})

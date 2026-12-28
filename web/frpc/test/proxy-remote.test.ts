import { h, reactive } from 'vue'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { ElForm } from 'element-plus'
import { describe, expect, it } from 'vitest'
import ProxyRemoteSection from '../src/components/proxy-form/ProxyRemoteSection.vue'
import { useProxyStore } from '../src/stores/proxy'
import { createDefaultProxyForm, formToStoreProxy, storeProxyToForm } from '../src/types'

describe('remote port assignment', () => {
  it.each(['tcp', 'udp'] as const)('defaults to automatic for %s and validates fixed ports', async (type) => {
    const form = reactive({ ...createDefaultProxyForm(), type })
    const wrapper = mount(ElForm, {
      props: { model: form },
      slots: { default: () => h(ProxyRemoteSection, { modelValue: form }) },
    })
    expect(formToStoreProxy(form)[type]?.remotePort).toBe(0)
    expect(wrapper.find('input[type=number]').exists()).toBe(false)
    await wrapper.get('input[value=fixed]').setValue()
    const port = wrapper.get('input[type=number]')
    for (const value of ['', '0', '-1', '1.5', '65536']) {
      await port.setValue(value)
      await expect(wrapper.vm.validate()).rejects.toHaveProperty('remotePort')
    }
    for (const value of [1, 65535]) {
      await port.setValue(String(value))
      await expect(wrapper.vm.validate()).resolves.toBe(true)
      expect(formToStoreProxy(form)[type]?.remotePort).toBe(value)
    }
    await wrapper.get('input[value=auto]').setValue()
    await expect(wrapper.vm.validate()).resolves.toBe(true)
    expect(formToStoreProxy(form)[type]?.remotePort).toBe(0)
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

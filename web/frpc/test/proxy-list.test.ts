import { defineComponent, nextTick } from 'vue'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { locale } from '@shared/i18n'
import { useProxyStore } from '../src/stores/proxy'
import ProxyDetail from '../src/views/ProxyDetail.vue'
import ProxyList from '../src/views/ProxyList.vue'

function jsonResponse(status: number, body: unknown, statusText = 'OK') {
  return new Response(JSON.stringify(body), {
    status,
    statusText,
    headers: { 'Content-Type': 'application/json' },
  })
}

const commonStubs = {
  'el-icon': defineComponent({ template: '<span><slot /></span>' }),
  'el-input': defineComponent({
    props: ['modelValue'],
    emits: ['update:modelValue'],
    template:
      '<input :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
  }),
  ActionButton: defineComponent({
    emits: ['click'],
    template:
      '<button class="action-btn" @click="$emit(\'click\')"><slot /></button>',
  }),
  FilterDropdown: defineComponent({
    props: ['modelValue', 'label', 'options'],
    emits: ['update:modelValue'],
    template:
      `<select :aria-label="label" :value="modelValue" @change="$emit('update:modelValue', $event.target.value)">
        <option value="">All</option>
        <option v-for="o in options" :key="o.value" :value="o.value">{{ o.label }}</option>
      </select>`,
  }),
  ProxyFormLayout: true,
  ConfirmDialog: defineComponent({ template: '<div />' }),
  PopoverMenu: defineComponent({ template: '<div><slot /></div>' }),
  PopoverMenuItem: defineComponent({ template: '<div><slot /></div>' }),
}

function makeRouter(initialUrl: string) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/proxies', name: 'ProxyList', component: ProxyList },
      {
        path: '/proxies/detail/:name',
        name: 'ProxyDetail',
        component: ProxyDetail,
      },
    ],
  })
  router.push(initialUrl)
  return router
}

async function mountFilterList(initialUrl = '/proxies?tab=store') {
  const ssh = { name: 'ssh', type: 'tcp', tcp: { localPort: 22, tunnelKey: 'mock-credential' } }
  const archive = { name: 'archive', type: 'udp', udp: { enabled: false, localIP: '10.0.0.2', localPort: 1234, remotePort: 7123 } }
  const site = { name: 'site', type: 'http', http: { customDomains: ['docs.example'], subdomain: 'wiki', plugin: { type: 'static_file', localPath: 'private-path' } } }
  vi.stubGlobal('fetch', vi.fn(async (url: string) => {
    if (url === '/api/status') return jsonResponse(200, {
      tcp: [{ name: 'ssh', type: 'tcp', status: 'closed', source: 'store', remote_addr: 'edge.example:6000' }],
      udp: [{ name: 'archive', type: 'udp', status: 'running', remote_addr: 'config.example:7000' }],
    })
    if (url === '/api/store/proxies') return jsonResponse(200, { proxies: [ssh, archive, site] })
    if (url === '/api/proxy/ssh/config') return jsonResponse(200, ssh)
    if (url === '/api/proxy/archive/config') return jsonResponse(200, { ...archive, udp: { localPort: 7000 } })
    throw new Error('Unexpected URL: ' + url)
  }))
  const router = makeRouter(initialUrl)
  await router.isReady()
  const wrapper = mount({ template: '<router-view />' }, {
    global: { plugins: [router], directives: { loading: () => {} }, stubs: commonStubs },
  })
  await flushPromises()
  return {
    wrapper,
    router,
    search: () => wrapper.get('input'),
    dropdown: (label: string) => wrapper.get<HTMLSelectElement>('select[aria-label="' + label + '"]'),
    names: () => wrapper.findAll('.proxy-name').map(p => p.text()),
  }
}

describe('ProxyList lazy store loading and status filtering', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('searches only public proxy fields including stored and assigned endpoints', async () => {
    const { search, names, router } = await mountFilterList()
    for (const [term, name] of [
      ['  ARCHIVE  ', 'archive'], ['uDp', 'archive'], ['10.0.0.2:1234', 'archive'],
      [':7123', 'archive'], ['127.0.0.1:22', 'ssh'], ['EDGE.example:6000', 'ssh'],
      ['docs.example', 'site'], ['wiki', 'site'], ['static_file', 'site'],
    ]) {
      await search().setValue(term)
      expect(names(), term).toEqual([name])
    }
    for (const term of ['mock-credential', 'private-path', 'config.example']) {
      await search().setValue(term)
      expect(names(), term).toEqual([])
    }
    expect(router.currentRoute.value.fullPath).toBe('/proxies?tab=store')
    expect(fetch).toHaveBeenCalledTimes(2)
  })

  it('filters by configured enablement rather than runtime phase and resets only this tab', async () => {
    const { wrapper, dropdown, names, search } = await mountFilterList('/proxies')
    await search().setValue('edge.example')
    await wrapper.get('.pill.disabled').trigger('click')
    await wrapper.findAll('.tab-btn')[1].trigger('click')
    await flushPromises()
    expect(search().element.value).toBe('')
    await dropdown('Status').setValue('enabled')
    expect(names()).toEqual(['ssh', 'site']) // closed and waiting, respectively
    await dropdown('Status').setValue('disabled')
    expect(names()).toEqual(['archive'])
    await dropdown('Type').setValue('tcp')
    expect(wrapper.get('.empty-text').text()).toBe('No matching proxies')
    await wrapper.get('.empty-state button').trigger('click')
    expect(names()).toEqual(['ssh', 'archive', 'site'])
    expect(dropdown('Status').element.value).toBe('')
    expect(dropdown('Type').element.value).toBe('')
    await wrapper.findAll('.tab-btn')[0].trigger('click')
    await flushPromises()
    expect(search().element.value).toBe('edge.example')
    expect(wrapper.get('.pill.disabled').attributes('aria-pressed')).toBe('true')
    expect(names()).toEqual(['ssh'])
  })

  it('keeps both tabs in memory through detail remounts even when source and tab differ', async () => {
    const save = vi.spyOn(Storage.prototype, 'setItem')
    const { wrapper, router, search, dropdown, names } = await mountFilterList('/proxies')
    await search().setValue('edge.example')
    await dropdown('Source').setValue('store')
    await dropdown('Type').setValue('tcp')
    await wrapper.get('.pill.disabled').trigger('click')
    await wrapper.get('.proxy-name').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe('/proxies/detail/ssh?tab=status')
    await wrapper.get('.breadcrumb-link').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe('/proxies')
    await wrapper.findAll('.tab-btn')[1].trigger('click')
    await flushPromises()
    await search().setValue('7123')
    await dropdown('Status').setValue('disabled')
    await dropdown('Type').setValue('udp')
    await wrapper.get('.proxy-name').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe('/proxies/detail/archive?tab=store')
    await wrapper.get('.breadcrumb-link').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe('/proxies?tab=store')
    expect(search().element.value).toBe('7123')
    expect(dropdown('Status').element.value).toBe('disabled')
    expect(dropdown('Type').element.value).toBe('udp')
    expect(names()).toEqual(['archive'])
    await wrapper.findAll('.tab-btn')[0].trigger('click')
    await flushPromises()
    expect(search().element.value).toBe('edge.example')
    expect(dropdown('Source').element.value).toBe('store')
    expect(dropdown('Type').element.value).toBe('tcp')
    expect(wrapper.get('.pill.disabled').attributes('aria-pressed')).toBe('true')
    expect(names()).toEqual(['ssh'])
    expect(save).not.toHaveBeenCalled()
  })

  it('translates the store search hint and enablement choices without losing the filter', async ({ onTestFinished }) => {
    const originalLocale = locale.value
    onTestFinished(() => { locale.value = originalLocale })
    const { dropdown, search, names } = await mountFilterList()
    await dropdown('Status').setValue('disabled')
    for (const [lang, hint, label, enabled, disabled] of [
      ['zh-CN', '搜索名称、类型或地址', '状态', '已启用', '已禁用'],
      ['ja', '名前、種類、アドレスで検索', '状態', '有効', '無効'],
      ['en', 'Search name, type or address', 'Status', 'Enabled', 'Disabled'],
    ] as const) {
      locale.value = lang
      await nextTick()
      expect(search().attributes('placeholder')).toBe(hint)
      expect(dropdown(label).findAll('option').slice(1).map(o => o.text())).toEqual([enabled, disabled])
      expect(names()).toEqual(['archive'])
    }
  })

  it('only calls fetchStatus on status tab mount and refresh, then loads store on tab switch', async () => {
    const calls: string[] = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        calls.push(url)
        if (url === '/api/status') {
          return jsonResponse(200, {
            tcp: [
              {
                name: 'p-run',
                type: 'tcp',
                status: 'running',
                err: '',
                local_addr: '127.0.0.1:22',
                plugin: '',
                remote_addr: ':6000',
              },
              {
                name: 'p-err',
                type: 'tcp',
                status: 'check failed',
                err: 'dial error',
                local_addr: '127.0.0.1:80',
                plugin: '',
                remote_addr: ':6001',
              },
              {
                name: 'p-wait',
                type: 'tcp',
                status: 'wait start',
                err: '',
                local_addr: '127.0.0.1:81',
                plugin: '',
                remote_addr: '',
              },
              {
                name: 'p-closed',
                type: 'tcp',
                status: 'closed',
                err: '',
                local_addr: '127.0.0.1:82',
                plugin: '',
                remote_addr: '',
              },
            ],
          })
        }
        if (url === '/api/store/proxies') {
          return jsonResponse(200, {
            proxies: [
              { name: 'store-p1', type: 'tcp', tcp: { localPort: 9000 } },
            ],
          })
        }
        throw new Error(`Unexpected URL: ${url}`)
      }),
    )

    const router = makeRouter('/proxies')
    await router.isReady()

    const wrapper = mount(ProxyList, {
      global: {
        plugins: [router],
        directives: { loading: () => {} },
        stubs: commonStubs,
      },
    })
    await flushPromises()

    expect(calls).toEqual(['/api/status'])

    // Normalized status group filtering via StatusPills
    const pills = wrapper.findAll('button.pill')
    expect(pills.map((p) => p.text())).toEqual([
      'All 4',
      'Running 1',
      'Error 1',
      'Waiting 1',
      'Closed 1',
    ])

    await pills[2].trigger('click') // Error
    expect(wrapper.findAll('.proxy-name').map((n) => n.text())).toEqual([
      'p-err',
    ])

    await pills[3].trigger('click') // Waiting
    expect(wrapper.findAll('.proxy-name').map((n) => n.text())).toEqual([
      'p-wait',
    ])

    await pills[4].trigger('click') // Closed
    expect(wrapper.findAll('.proxy-name').map((n) => n.text())).toEqual([
      'p-closed',
    ])

    // Refresh on status tab still must not fetch store proxies
    await wrapper.find('.tab-actions .action-btn').trigger('click')
    await flushPromises()
    expect(calls).toEqual(['/api/status', '/api/status'])

    // Switch to Store tab fetches store proxies once
    const tabBtns = wrapper.findAll('.tab-btn')
    await tabBtns[1].trigger('click')
    await flushPromises()

    expect(calls).toEqual(['/api/status', '/api/status', '/api/store/proxies'])

    // Refresh on Store tab fetches both status and store proxies
    await wrapper.find('.tab-actions .action-btn').trigger('click')
    await flushPromises()

    expect(calls).toEqual([
      '/api/status',
      '/api/status',
      '/api/store/proxies',
      '/api/status',
      '/api/store/proxies',
    ])
  })

  it('fetches store proxies once without double-fetching on direct ?tab=store load and surfaces 500 errors', async () => {
    const errorSpy = vi
      .spyOn(ElMessage, 'error')
      .mockImplementation(() => ({ close: () => {} }) as any)

    const calls: string[] = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        calls.push(url)
        if (url === '/api/status') {
          return jsonResponse(200, {})
        }
        if (url === '/api/store/proxies') {
          return jsonResponse(
            500,
            { Code: 500, Msg: 'store read failed' },
            'Internal Server Error',
          )
        }
        throw new Error(`Unexpected URL: ${url}`)
      }),
    )

    const router = makeRouter('/proxies?tab=store')
    await router.isReady()

    const wrapper = mount(ProxyList, {
      global: {
        plugins: [router],
        directives: { loading: () => {} },
        stubs: commonStubs,
      },
    })
    await flushPromises()

    expect(calls.filter((u) => u === '/api/status')).toHaveLength(1)
    expect(calls.filter((u) => u === '/api/store/proxies')).toHaveLength(1)
    expect(errorSpy).toHaveBeenCalledWith(
      'Failed to load store proxies: store read failed',
    )
    expect(wrapper.find('.store-disabled').exists()).toBe(false)

    // Succeeding fetchStatus must not clear storeError shown on Store tab
    const proxyStore = useProxyStore()
    await proxyStore.fetchStatus()
    await flushPromises()
    expect(proxyStore.storeError).toBe('store read failed')
    expect(wrapper.find('.empty-hint').text()).toBe('store read failed')
  })
})

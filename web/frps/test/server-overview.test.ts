import { nextTick } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { locale } from '@shared/i18n'
import PortPolicyDialog from '../src/components/PortPolicyDialog.vue'
import type { ServerInfo } from '../src/types/server'
import ServerOverview from '../src/views/ServerOverview.vue'

const initialLocale = locale.value
afterEach(() => {
  locale.value = initialLocale
})

function systemInfo(status: Partial<ServerInfo['status']> = {}, config: Partial<ServerInfo['config']> = {}) {
  const data: ServerInfo = {
    version: '0.68.0',
    config: {
      bindPort: 7000, vhostHTTPPort: 8080, vhostHTTPSPort: 8443,
      tcpmuxHTTPConnectPort: 0, kcpBindPort: 0, quicBindPort: 0,
      subdomainHost: 'example.com', maxPoolCount: 5, maxPortsPerClient: 0,
      heartbeatTimeout: 90, allowPortsStr: '1000-1002,2000', tlsForce: true, ...config,
    },
    status: {
      totalTrafficIn: 1024, totalTrafficOut: 3072, clientCounts: 4, curConns: 3,
      proxyTypeCount: { http: 1, tcp: 3, udp: 0 }, ...status,
    },
  }
  return Response.json({ code: 200, msg: 'success', data })
}

async function render(...responses: Response[]) {
  locale.value = 'en'
  const request = vi.fn<typeof fetch>()
  for (const response of responses) request.mockResolvedValueOnce(response)
  vi.stubGlobal('fetch', request)
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: ServerOverview },
      { path: '/proxies/:type?', component: {} },
    ],
  })
  await router.push('/')
  const wrapper = mount(ServerOverview, { global: { plugins: [router] } })
  await flushPromises()
  return { wrapper, request, router }
}

describe('ServerOverview', () => {
  it('offers port settings in the toolbar, fetching them only on demand', async () => {
    const { wrapper, request } = await render(systemInfo({}, { allowPortsStr: '' }), new Response(null, { status: 503 }))
    expect(wrapper.get('.config-grid').text()).toContain('Allowed portsUnlimited')
    const button = wrapper.get('.overview-header button[aria-haspopup="dialog"]')
    for (const [lang, label] of [['en', 'Port ranges'], ['zh-CN', '端口范围'], ['ja', 'ポート範囲']] as const) {
      locale.value = lang
      await nextTick()
      expect(button.text()).toBe(label)
    }
    expect(request).toHaveBeenCalledTimes(1)
    await button.trigger('click')
    await flushPromises()
    expect(request.mock.calls[1][0]).toBe('../api/v2/system/port-policy')
  })

  it('renders zero traffic and no active protocols without dividing by zero', async () => {
    const { wrapper } = await render(systemInfo({
      totalTrafficIn: 0, totalTrafficOut: 0, proxyTypeCount: { tcp: 0 },
    }))
    expect(wrapper.get('.traffic .stat-value').text()).toBe('0 B')
    expect(wrapper.findAll('.legend dd span').map((el) => el.text())).toEqual(['0%', '0%'])
    expect(wrapper.get('.no-data').text()).toBe('No active proxies')
    expect(wrapper.find('.protocol').exists()).toBe(false)
  })

  it('updates the port policy immediately and keeps it when an earlier refresh returns', async () => {
    const { wrapper, request } = await render(systemInfo())
    let resolve!: (response: Response) => void
    request.mockImplementationOnce(() => new Promise<Response>(done => { resolve = done }))
    const refresh = wrapper.get('.overview-header button[aria-label="Refresh"]')
    await refresh.trigger('click')
    wrapper.getComponent(PortPolicyDialog).vm.$emit('syncActive', {
      allowPortsStr: '7002-7500', autoAssignPortsOnly: true,
    })
    await nextTick()
    const grid = wrapper.get('.config-grid')
    expect(grid.text()).toContain('7002-7500')
    expect(grid.text()).toContain('Automatic only')
    resolve(systemInfo({ curConns: 23 }))
    await flushPromises()
    expect(grid.text()).toContain('7002-7500')
    expect(grid.text()).toContain('Automatic only')
    expect(wrapper.get('.connections .stat-value').text()).toBe('23')
    request.mockResolvedValueOnce(systemInfo())
    await refresh.trigger('click')
    await flushPromises()
    expect(grid.text()).toContain('1000-1002,2000')
    expect(grid.text()).toContain('Automatic or manual')
  })

  it('shows traffic shares and links each active protocol to its filtered list', async () => {
    const { wrapper, router } = await render(systemInfo())
    expect(wrapper.get('.traffic .stat-value').text()).toBe('4 KB')
    expect(wrapper.get('.in dd span').text()).toBe('25%')
    expect(wrapper.get('.out dd span').text()).toBe('75%')
    expect(wrapper.get('.proxies .stat-value').text()).toBe('4')
    expect(wrapper.findAll('.protocol-label').map((el) => el.text())).toEqual(['TCP', 'HTTP'])
    await wrapper.get('.protocol').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/proxies/tcp')
  })

  it('translates an existing snapshot without refetching it', async () => {
    const { wrapper, request } = await render(systemInfo())
    expect(wrapper.get('h1').text()).toBe('Server overview')
    expect(wrapper.get('.config-grid').text()).toContain('Automatic or manual')
    locale.value = 'zh-CN'
    await nextTick()
    expect(wrapper.get('h1').text()).toBe('服务端概览')
    expect(wrapper.get('.config-grid').text()).toContain('无限制')
    locale.value = 'ja'
    await nextTick()
    expect(wrapper.get('h1').text()).toBe('サーバー概要')
    expect(wrapper.get('.config-grid').text()).toContain('無制限')
    expect(request).toHaveBeenCalledTimes(1)
    expect(request.mock.calls[0][0]).toBe('../api/v2/system/info')
  })

  it('shows automatic-only assignment alongside the allowed ranges in each language', async () => {
    const allowPortsStr = '10000-10020,10500,11000-11020,11500,12000-12020,13000-13020'
    const { wrapper, request } = await render(systemInfo({}, { autoAssignPortsOnly: true, allowPortsStr }))
    for (const [lang, label, policy] of [
      ['en', 'Remote port assignment', 'Automatic only'],
      ['zh-CN', '远程端口分配', '仅自动分配'],
      ['ja', 'リモートポートの割り当て', '自動割り当てのみ'],
    ] as const) {
      locale.value = lang
      await nextTick()
      const grid = wrapper.get('.config-grid')
      expect(grid.text()).toContain(label)
      expect(grid.text()).toContain(policy)
      expect(grid.text()).toContain(allowPortsStr)
    }
    expect(request).toHaveBeenCalledTimes(1)
  })

  it('lets the user retry a failed request', async () => {
    const { wrapper, request } = await render(new Response(null, { status: 503 }), systemInfo())
    expect(wrapper.get('[role="alert"]').text()).toContain('Could not refresh')
    expect(wrapper.find('.stats').exists()).toBe(false)
    await wrapper.get('.overview-header button').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(2)
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect(wrapper.get('.configuration').text()).toContain('example.com')
  })
})

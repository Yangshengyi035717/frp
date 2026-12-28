import { nextTick } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { locale } from '@shared/i18n'
import type { ServerInfo } from '../src/types/server'
import ServerOverview from '../src/views/ServerOverview.vue'

const initialLocale = locale.value
afterEach(() => {
  locale.value = initialLocale
})

function systemInfo(overrides: Partial<ServerInfo['status']> = {}) {
  const data: ServerInfo = {
    version: '0.68.0',
    config: {
      bindPort: 7000, vhostHTTPPort: 8080, vhostHTTPSPort: 8443,
      tcpmuxHTTPConnectPort: 0, kcpBindPort: 0, quicBindPort: 0,
      subdomainHost: 'example.com', maxPoolCount: 5, maxPortsPerClient: 0,
      heartbeatTimeout: 90, allowPortsStr: '1000-1002,2000', tlsForce: true,
    },
    status: {
      totalTrafficIn: 1024, totalTrafficOut: 3072, clientCounts: 4, curConns: 3,
      proxyTypeCount: { http: 1, tcp: 3, udp: 0 }, ...overrides,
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
  it('renders zero traffic and no active protocols without dividing by zero', async () => {
    const { wrapper } = await render(systemInfo({
      totalTrafficIn: 0, totalTrafficOut: 0, proxyTypeCount: { tcp: 0 },
    }))
    expect(wrapper.get('.traffic .stat-value').text()).toBe('0 B')
    expect(wrapper.findAll('.legend dd span').map((el) => el.text())).toEqual(['0%', '0%'])
    expect(wrapper.get('.no-data').text()).toBe('No active proxies')
    expect(wrapper.find('.protocol').exists()).toBe(false)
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

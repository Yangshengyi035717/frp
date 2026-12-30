import { flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { locale } from '@shared/i18n'
import TunnelDialog from '../src/components/TunnelDialog.vue'
import type { IssuedTunnel, TunnelList } from '../src/types/server'

const originalLocale = locale.value
afterEach(() => { locale.value = originalLocale })

const issued: IssuedTunnel = {
  id: '0123456789abcdef0123456789abcdef',
  key: 'fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210',
  type: 'udp', remotePort: 7202,
}
// The list endpoint never returns a key.
const listed = { id: issued.id, type: issued.type, remotePort: issued.remotePort, allowed: true }

function envelope<T>(data: T) {
  return Response.json({ code: 200, msg: 'success', data })
}

function data(overrides: Partial<TunnelList> = {}) {
  return envelope<TunnelList>({
    allowPortsStr: '7200-7209', autoAssignPortsOnly: false,
    enabled: false, editable: true, tunnels: [], ...overrides,
  })
}

function deferred() {
  let resolve!: (value: Response) => void
  const promise = new Promise<Response>(r => { resolve = r })
  return { promise, resolve }
}

type Reply = () => Response | Promise<Response>

async function open(...replies: Reply[]) {
  locale.value = 'en'
  const request = vi.fn<typeof fetch>()
  for (const reply of replies) request.mockImplementationOnce(() => Promise.resolve(reply()))
  vi.stubGlobal('fetch', request)
  const wrapper = mount(TunnelDialog, {
    props: { modelValue: true },
    global: { stubs: {
      BaseDialog: {
        props: ['modelValue', 'title'],
        emits: ['update:modelValue'],
        template: '<section v-if="modelValue" role="dialog" :aria-label="title"><slot /><footer><slot name="footer" /></footer></section>',
      },
      ConfirmDialog: {
        props: ['modelValue', 'title', 'message', 'confirmText', 'danger', 'isMobile'],
        emits: ['update:modelValue', 'confirm'],
        methods: {
          confirm() {
            this.$emit('update:modelValue', false)
            this.$emit('confirm')
          },
        },
        template: '<aside v-if="modelValue" role="alertdialog" :data-danger="danger"><h2>{{ title }}</h2><p>{{ message }}</p><button type="button" class="confirm" @click="confirm">{{ confirmText }}</button></aside>',
      },
    } },
  })
  await flushPromises()
  return { wrapper, request }
}

const create = (wrapper: ReturnType<typeof mount>) => wrapper.get('.create')
const listedIDs = (wrapper: ReturnType<typeof mount>) => wrapper.findAll('li code').map(node => node.text())

describe('Tunnel dialog', () => {
  it('searches public binding fields locally in read-only mode, never credentials', async () => {
    const service = {
      id: 'private', type: 'stcp', serviceName: 'Archive_Files', allowed: true,
      key: 'not-indexed', visitorKey: 'not-indexed-either',
    } as const
    const { wrapper, request } = await open(() => data({
      editable: false, entryPorts: { http: 8080, https: 443 }, tunnels: [
        listed, service,
        { id: 'docs', type: 'http', domain: 'docs.example', path: '/Guide', allowed: true },
        { id: 'app', type: 'https', domain: 'app.example', allowed: true },
      ],
    }))
    const search = wrapper.get('#tunnel-search')
    for (const [query, id] of [
      [' ABCDEF ', listed.id], ['7202', listed.id], ['archive_files', service.id], ['APP.EXAMPLE', 'app'],
      ['docs.example/guide', 'docs'], ['/guide', 'docs'], ['http://docs.example:8080/Guide', 'docs'], ['443', 'app'],
    ]) {
      await search.setValue(query)
      expect(listedIDs(wrapper), query).toEqual([id])
    }
    await search.setValue(service.key)
    expect(listedIDs(wrapper)).toEqual([])
    expect(wrapper.get('.empty').text()).toBe('No matching tunnels')
    await search.setValue('  ')
    expect(listedIDs(wrapper)).toEqual([listed.id, service.id, 'docs', 'app'])
    expect(request).toHaveBeenCalledTimes(1)
  })

  it('combines search, exact protocol and status, and resets without changing the create form', async () => {
    const { wrapper, request } = await open(() => data({ enabled: true, tunnels: [
      { ...listed, id: 'lab-a', active: true },
      { ...listed, id: 'lab-b', active: false, remotePort: 7203 },
      { ...listed, id: 'lab-c', active: true, type: 'tcp', remotePort: 7204 },
      { ...listed, id: 'other', active: true, remotePort: 7205 },
    ] }))
    await wrapper.get('#tunnel-search').setValue('lab')
    await wrapper.get('#tunnel-protocol-filter').setValue('udp')
    await wrapper.get('#tunnel-status-filter').setValue('active')
    expect(listedIDs(wrapper)).toEqual(['lab-a'])
    expect(wrapper.get('.tunnel-count').text()).toBe('1 / 4')
    await wrapper.get('#tunnel-port').setValue('7205')
    expect(wrapper.get('#tunnel-hint').text()).toContain('already assigned')
    await wrapper.get('#tunnel-status-filter').setValue('conflict')
    for (const [lang, empty, reset] of [
      ['en', 'No matching tunnels', 'Reset filters'],
      ['zh-CN', '未找到匹配的隧道', '重置筛选'],
      ['ja', '条件に一致するトンネルはありません', '絞り込みを解除'],
    ] as const) {
      locale.value = lang
      await nextTick()
      expect(wrapper.get('.tunnel-count').text()).toBe('0 / 4')
      expect(wrapper.get('.empty').text()).toBe(empty)
      expect(wrapper.get('.reset-filters').text()).toBe(reset)
    }
    await wrapper.get('.reset-filters').trigger('click')
    expect(listedIDs(wrapper)).toEqual(['lab-a', 'lab-b', 'lab-c', 'other'])
    expect(wrapper.get('.tunnel-count').text()).toBe('4 / 4')
    expect(wrapper.get('.reset-filters').attributes('disabled')).toBeDefined()
    expect(wrapper.get('#tunnel-port').element.value).toBe('7205')
    expect(wrapper.get('.protocols [aria-pressed="true"]').text()).toBe('TCP')
    expect(request).toHaveBeenCalledTimes(1)
  })

  it('filters by every visible status, including active tunnels excluded by policy', async () => {
    const { wrapper } = await open(() => data({ disabledTypes: ['tcp'], tunnels: [
      { ...listed, id: 'waiting', active: false },
      { ...listed, id: 'busy', active: false, remotePort: 7203, portConflict: true },
      { ...listed, id: 'excluded', active: true, remotePort: 7210, allowed: false },
      { ...listed, id: 'off', active: false, remotePort: 7204, disabled: true, allowed: false },
      { ...listed, id: 'blocked', type: 'tcp', active: true, remotePort: 7205, allowed: false },
    ] }))
    for (const [status, ids] of Object.entries({
      active: ['excluded', 'blocked'], outside: ['excluded'], idle: ['waiting'],
      conflict: ['busy'], unavailable: ['off', 'blocked'],
    })) {
      await wrapper.get('#tunnel-status-filter').setValue(status)
      expect(listedIDs(wrapper), status).toEqual(ids)
    }
  })

  it('keeps the filter through refresh and revoke, and clears it on close', async () => {
    const all = () => data({ enabled: true, tunnels: [listed, { ...listed, id: 'second', remotePort: 7203 }] })
    const { wrapper, request } = await open(all, all, () => envelope({}), () => data({ enabled: true, tunnels: [listed] }), all)
    await wrapper.get('#tunnel-search').setValue('7203')
    await wrapper.findAll('footer button')[1].trigger('click')
    await flushPromises()
    expect(listedIDs(wrapper)).toEqual(['second'])
    await wrapper.get('ul button').trigger('click')
    await wrapper.get('.confirm').trigger('click')
    await flushPromises()
    expect(request.mock.calls[2][0]).toBe('../api/v2/system/tunnels/second')
    expect(request.mock.calls[2][1]?.method).toBe('DELETE')
    expect(wrapper.get('.tunnel-count').text()).toBe('0 / 1')
    await wrapper.setProps({ modelValue: false })
    await wrapper.setProps({ modelValue: true })
    await flushPromises()
    expect(listedIDs(wrapper)).toEqual([listed.id, 'second'])
  })

  it('distinguishes active, pending and conflicting tunnels in all three languages', async () => {
    const { wrapper } = await open(() => data({ enabled: true, tunnels: [
      { ...listed, active: true },
      { ...listed, id: 'pending', remotePort: 7203, active: false },
      { ...listed, id: 'conflict', remotePort: 7204, active: false, portConflict: true },
      { ...listed, id: 'excluded', remotePort: 7210, active: true, allowed: false },
    ] }))
    for (const [lang, active, pending, conflict, outside] of [
      ['en', 'Tunnel active', 'Waiting for client', 'Port conflict', 'Outside the allowed range'],
      ['zh-CN', '隧道运行中', '等待客户端连接', '端口冲突', '已超出允许范围'],
      ['ja', '稼働中', 'クライアント接続待ち', 'ポートの競合', '許可範囲外'],
    ] as const) {
      locale.value = lang
      await nextTick()
      const rows = wrapper.findAll('li')
      expect(rows[0].text()).toContain(active)
      expect(rows[0].text()).not.toContain(conflict)
      expect(rows[1].text()).toContain(pending)
      expect(rows[2].text()).toContain(conflict)
      expect(rows[2].text()).not.toContain(pending)
      expect(rows[3].text()).toContain(active)
      expect(rows[3].text()).toContain(outside)
    }
  })

  it('lets the operator switch a busy manual port to automatic and reports exhaustion', async () => {
    const busy = () => Response.json({ code: 409, msg: 'no available tunnel port', data: null }, { status: 409 })
    const { wrapper, request } = await open(() => data({ enabled: true }), busy, busy)
    const input = wrapper.get('#tunnel-port')
    await input.setValue('7201')
    await create(wrapper).trigger('click')
    await flushPromises()
    expect(wrapper.get('#tunnel-hint').text()).toContain('Choose another or leave it blank')
    expect(create(wrapper).attributes('disabled')).toBeDefined()
    await input.setValue('')
    expect(wrapper.get('#tunnel-hint').text()).toContain('TCP or UDP')
    expect(create(wrapper).attributes('disabled')).toBeUndefined()
    await create(wrapper).trigger('click')
    await flushPromises()
    expect(JSON.parse(String(request.mock.calls[2][1]?.body))).toEqual({ type: 'tcp', remotePort: 0 })
    expect(wrapper.get('[role="alert"]').text()).toContain('No free ports')
    expect(wrapper.find('#issued-tunnel-key').exists()).toBe(false)
  })

  it('requires confirmation before the first binding permanently enables authentication', async () => {
    const saving = deferred()
    const tcp: IssuedTunnel = {
      ...issued, id: 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', key: 'a'.repeat(64), type: 'tcp', remotePort: 7200,
    }
    const { wrapper, request } = await open(() => data(), () => saving.promise)
    expect(wrapper.find('[role="alertdialog"]').exists()).toBe(false)
    await wrapper.get('#tunnel-port').setValue('7200')
    await create(wrapper).trigger('click')
    expect(request).toHaveBeenCalledTimes(1)
    const confirm = wrapper.get('[role="alertdialog"]')
    expect(confirm.attributes('data-danger')).toBe('false')
    expect(confirm.text()).toContain('all new and reconnecting proxies need an ID and Key')
    expect(confirm.text()).toContain('revoke every tunnel')
    await confirm.get('button').trigger('click')
    expect(request).toHaveBeenCalledTimes(2)
    expect(JSON.parse(String(request.mock.calls[1][1]?.body))).toEqual({ type: 'tcp', remotePort: 7200 })
    saving.resolve(envelope(tcp))
    await flushPromises()
    expect(wrapper.text()).toContain('The Key is shown only once.')
    expect(wrapper.get('#issued-tunnel-key').text()).toBe(tcp.key)
    expect(wrapper.find('[role="alertdialog"]').exists()).toBe(false)
  })

  it('does not prompt after authentication is enabled, and forgets the key on refresh and close', async () => {
    const saving = deferred()
    const { wrapper, request } = await open(
      () => data({ enabled: true, tunnels: [{ ...listed, id: 'old', remotePort: 7201 }] }), () => saving.promise,
      () => data({ enabled: true, tunnels: [listed] }),
      () => data({ enabled: true, tunnels: [listed] }),
    )
    await wrapper.get('#tunnel-search').setValue('old')
    await wrapper.get('#tunnel-port').setValue('7202')
    await wrapper.get('button[aria-pressed="false"]').trigger('click')
    await create(wrapper).trigger('click')
    expect(wrapper.find('[role="alertdialog"]').exists()).toBe(false)
    expect(request).toHaveBeenCalledTimes(2)
    expect(JSON.parse(String(request.mock.calls[1][1]?.body))).toEqual({ type: 'udp', remotePort: 7202 })
    saving.resolve(envelope(issued))
    await flushPromises()
    expect(wrapper.get('#issued-tunnel-id').text()).toBe(issued.id)
    expect(wrapper.get('#issued-tunnel-key').text()).toBe(issued.key)
    expect(wrapper.find('#tunnel-port').exists()).toBe(false)
    const close = wrapper.get('footer .primary')
    expect(close.text()).toBe('I saved the Key')
    await close.trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(3)
    expect(wrapper.find('#issued-tunnel-key').exists()).toBe(false)
    expect(wrapper.text()).not.toContain(issued.key)
    expect(wrapper.text()).toContain(issued.id)
    expect(wrapper.text()).toContain('Tunnel credentials required')
    await wrapper.setProps({ modelValue: false })
    await wrapper.setProps({ modelValue: true })
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(4)
    expect(wrapper.text()).not.toContain(issued.key)
  })

  it('never restores an acknowledged one-time key after a failed reload', async () => {
    const saving = deferred()
    const { wrapper, request } = await open(
      () => data({ enabled: true }), () => saving.promise, () => new Response(null, { status: 503 }),
    )
    await wrapper.get('#tunnel-port').setValue('7202')
    await create(wrapper).trigger('click')
    saving.resolve(envelope(issued))
    await flushPromises()
    const close = wrapper.get('footer .primary')
    expect(close.text()).toBe('I saved the Key')
    await close.trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(3)
    expect(wrapper.text()).not.toContain(issued.key)
    expect(wrapper.get('[role="alert"]').text()).toContain('Could not load tunnels')
  })

  it('validates the live range and reports a rejected create without losing the form', async () => {
    const bad = deferred()
    const { wrapper, request } = await open(
      () => data({ enabled: true, tunnels: [listed] }),
      () => bad.promise,
      () => data({ enabled: true, tunnels: [listed] }),
    )
    await wrapper.get('#tunnel-port').setValue('7202')
    expect(wrapper.get('#tunnel-hint').text()).toContain('already assigned')
    expect(create(wrapper).attributes('disabled')).toBeDefined()
    await wrapper.get('#tunnel-port').setValue('7201')
    await create(wrapper).trigger('click')
    bad.resolve(new Response(null, { status: 409 }))
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('port is unavailable')
    expect(wrapper.get('#tunnel-port').element.value).toBe('7201')
    expect(create(wrapper).attributes('disabled')).toBeDefined()
    await wrapper.findAll('footer button')[1].trigger('click')
    await flushPromises()
    expect(wrapper.text()).not.toContain('port is unavailable')
    await wrapper.get('#tunnel-port').setValue('7300')
    expect(wrapper.get('#tunnel-hint').text()).toContain('Choose an available port')
    expect(create(wrapper).attributes('disabled')).toBeDefined()
    await wrapper.get('#tunnel-port').setValue('7200')
    expect(wrapper.get('#tunnel-hint').text()).toContain('One ID and Key per port')
    expect(create(wrapper).attributes('disabled')).toBeUndefined()
    expect(request).toHaveBeenCalledTimes(3)
  })

  it('asks before revoking and explains that authentication remains after the last binding', async () => {
    const deleting = deferred()
    const { wrapper, request } = await open(
      () => data({ enabled: true, tunnels: [listed] }),
      () => deleting.promise,
      () => data({ enabled: true }),
    )
    await wrapper.get('ul button').trigger('click')
    expect(request).toHaveBeenCalledTimes(1)
    const confirm = wrapper.get('[role="alertdialog"]')
    expect(confirm.attributes('data-danger')).toBe('true')
    expect(confirm.text()).toContain('stop working for new registrations and reconnects')
    expect(confirm.text()).toContain('credentials will still be required')
    await confirm.get('button').trigger('click')
    expect(request.mock.calls[1][0]).toBe('../api/v2/system/tunnels/' + issued.id)
    expect(request.mock.calls[1][1]?.method).toBe('DELETE')
    deleting.resolve(envelope({}))
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(3)
    expect(wrapper.text()).toContain('No tunnels yet')
    expect(wrapper.text()).toContain('Tunnel credentials required')
  })

  it('sends a pending create only once and ignores repeated clicks until it finishes', async () => {
    const saving = deferred()
    const { wrapper, request } = await open(() => data({ enabled: true }), () => saving.promise)
    await wrapper.get('#tunnel-port').setValue('7202')
    await create(wrapper).trigger('click')
    expect(create(wrapper).attributes('disabled')).toBeDefined()
    await create(wrapper).trigger('click')
    expect(request).toHaveBeenCalledTimes(2)
    saving.resolve(envelope(issued))
    await flushPromises()
    expect(wrapper.get('#issued-tunnel-key').text()).toBe(issued.key)
  })

  it('issues shared routes without a port pool and shows the configured listener', async () => {
    const binding = { ...issued, type: 'http', remotePort: 0, domain: 'docs.example', path: '/guide' }
    const { wrapper, request } = await open(
      () => data({ enabled: true, allowPortsStr: '', entryPorts: { http: 8080 } }), () => envelope(binding),
    )
    const buttons = wrapper.findAll('.protocols button')
    expect(buttons).toHaveLength(8)
    await buttons[3].trigger('click')
    expect(wrapper.text()).toContain('vhostHTTPSPort')
    expect(create(wrapper).attributes('disabled')).toBeDefined()
    await buttons[2].trigger('click')
    await wrapper.get('#tunnel-domain').setValue('docs.example')
    await wrapper.get('#tunnel-path').setValue('/guide')
    await create(wrapper).trigger('click')
    await flushPromises()
    expect(JSON.parse(String(request.mock.calls[1][1]?.body))).toEqual({ type: 'http', domain: 'docs.example', path: '/guide' })
    expect(wrapper.text()).toContain('http://docs.example:8080/guide')
  })

  it('shows a separate one-time visitor key for private services', async () => {
    const { wrapper } = await open(() => data({ enabled: true, allowPortsStr: '' }),
      () => envelope({ ...issued, type: 'stcp', remotePort: 0, serviceName: 'files', visitorKey: 'one-time-visitor' }),
      () => data({ enabled: true }))
    await wrapper.findAll('.protocols button')[5].trigger('click')
    await wrapper.get('#tunnel-service').setValue('files')
    await create(wrapper).trigger('click')
    await flushPromises()
    expect(wrapper.get('#issued-tunnel-visitorKey').text()).toBe('one-time-visitor')
    expect(wrapper.text()).toContain('no public address')
    await wrapper.get('footer .primary').trigger('click')
    await flushPromises()
    expect(wrapper.text()).not.toContain('one-time-visitor')
  })

  it('saves protocol access and edits a disabled binding without resending secrets', async () => {
    const { wrapper, request } = await open(
      () => data({ enabled: true, tunnels: [listed] }), () => envelope({}),
      () => data({ enabled: true, disabledTypes: ['http'], tunnels: [listed] }),
      () => envelope({}), () => data({ enabled: true, tunnels: [{ ...listed, disabled: true, allowed: false }] }),
    )
    await wrapper.get('[aria-expanded]').trigger('click')
    await wrapper.findAll('.policy input')[2].setValue(false)
    await wrapper.get('.policy + .pool button').trigger('click')
    await flushPromises()
    expect(request.mock.calls[1][1]?.method).toBe('PUT')
    expect(JSON.parse(String(request.mock.calls[1][1]?.body))).toEqual({ disabledTypes: ['http'] })
    await wrapper.get('li .link').trigger('click')
    await wrapper.get('.editing input').setValue(false)
    await create(wrapper).trigger('click')
    await flushPromises()
    expect(request.mock.calls[3][0]).toBe('../api/v2/system/tunnels/' + issued.id)
    expect(JSON.parse(String(request.mock.calls[3][1]?.body))).toEqual({ type: 'udp', remotePort: 7202, disabled: true })
    expect(wrapper.text()).toContain('Unavailable')
  })

  it('reports the live policy to the overview after reading the list', async () => {
    const { wrapper } = await open(() => data({ allowPortsStr: '7200', autoAssignPortsOnly: true }))
    expect(wrapper.emitted('syncActive')).toEqual([[{ allowPortsStr: '7200', autoAssignPortsOnly: true }]])
  })

  it('shows read-only and empty-pool guidance in all three languages without issuing', async () => {
    const { wrapper, request } = await open(
      () => data({ editable: false }),
      () => data({ allowPortsStr: '', enabled: true, tunnels: [listed] }),
    )
    for (const [lang, title, readOnly] of [
      ['en', 'Tunnels', 'Read only'],
      ['zh-CN', '隧道管理', '仅供查看'],
      ['ja', 'トンネル管理', '読み取り専用'],
    ] as const) {
      locale.value = lang
      await nextTick()
      expect(wrapper.get('[role="dialog"]').attributes('aria-label')).toBe(title)
      expect(wrapper.text()).toContain(readOnly)
    }
    expect(wrapper.find('#tunnel-port').exists()).toBe(false)
    await wrapper.findAll('footer button')[1].trigger('click')
    await flushPromises()
    locale.value = 'en'
    await nextTick()
    expect(request).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('Set a port range before creating a tunnel.')
    expect(wrapper.text()).toContain(issued.id)
    expect(wrapper.text()).not.toContain(issued.key)
    expect(wrapper.find('#tunnel-port').exists()).toBe(false)
  })
})

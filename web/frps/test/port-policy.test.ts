import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { locale } from '@shared/i18n'
import PortPolicyDialog from '../src/components/PortPolicyDialog.vue'
import { parsePortRanges } from '../src/utils/port-policy'
import type { PortPolicy, ServerInfoConfig } from '../src/types/server'

const originalLocale = locale.value
afterEach(() => { locale.value = originalLocale })

const active = { allowPortsStr: '5000', autoAssignPortsOnly: false } as ServerInfoConfig
function settings(overrides: Partial<PortPolicy> = {}) {
  const data: PortPolicy = {
    allowPortsStr: '5000', autoAssignPortsOnly: false, editable: true, revision: 'v1', pendingRestart: false, ...overrides,
  }
  return Response.json({ code: 200, data })
}

async function open(...responses: Response[]) {
  locale.value = 'en'
  const request = vi.fn<typeof fetch>()
  for (const response of responses) request.mockResolvedValueOnce(response)
  vi.stubGlobal('fetch', request)
  const dialog = mount(PortPolicyDialog, {
    props: { modelValue: true, active },
    global: { stubs: {
      BaseDialog: { template: '<section><slot /><footer><slot name="footer" /></footer></section>' },
      ElSwitch: {
        props: ['modelValue'],
        template: '<input type="checkbox" :checked="modelValue" @change="$emit(\'update:modelValue\', $event.target.checked)" />',
      },
    } },
  })
  await flushPromises()
  return { dialog, request }
}

describe('Port ranges', () => {
  it('accepts inclusive bounds and rejects invalid, excessive or overlapping ranges', () => {
    expect(parsePortRanges('1, 3-5, 65535').normalized).toBe('1,3-5,65535')
    const valid = Array.from({ length: 256 }, (_, n) => n + 1).join(',')
    expect(parsePortRanges(valid).normalized).toBe(valid)
    for (const invalid of ['', '0', '65536', '5-4', '12a', '1,1', '3,1-4', '3-5,5-8', '2,,4', valid + ',257']) {
      expect(parsePortRanges(invalid).error).toBeTruthy()
    }
  })

  it('submits only validated ports, mode and revision and distinguishes saved from active', async () => {
    const next = { allowPortsStr: '20000-20099,21000', autoAssignPortsOnly: true }
    const { dialog, request } = await open(settings(), settings({ ...next, revision: 'v2', pendingRestart: true }))
    const save = dialog.get('footer .primary')
    const input = dialog.get('textarea')
    expect(save.attributes('disabled')).toBeDefined()
    await input.setValue('2-5,4')
    expect(dialog.text()).toContain('overlapping')
    expect(save.attributes('disabled')).toBeDefined()
    await input.setValue('20000 - 20099， 21000')
    await dialog.get('input').setValue(true)
    expect(dialog.text()).toContain('remotePort = 0')
    await save.trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(2)
    const [url, opts] = request.mock.calls[1]
    expect(url).toBe('../api/v2/system/port-policy')
    expect(opts?.method).toBe('POST')
    expect(JSON.parse(String(opts?.body))).toEqual({ ...next, revision: 'v1' })
    expect(dialog.get('[role="status"]').text()).toContain('Restart frps manually')
    expect(dialog.findAll('.summary code').map(el => el.text())).toEqual(['5000', next.allowPortsStr])
    expect(save.attributes('disabled')).toBeDefined()
  })

  it('keeps stale edits visible until the user reloads after a conflict', async () => {
    const { dialog } = await open(settings(), new Response(null, { status: 409 }),
      settings({ allowPortsStr: '7000', revision: 'v2', pendingRestart: true }))
    const input = dialog.get('textarea')
    await input.setValue('8000')
    await dialog.get('footer .primary').trigger('click')
    await flushPromises()
    expect(dialog.get('[role="alert"]').text()).toContain('file changed')
    expect(input.element.value).toBe('8000')
    await dialog.get('footer .primary').trigger('click')
    await flushPromises()
    expect(dialog.get('textarea').element.value).toBe('7000')
    expect(dialog.find('[role="alert"]').exists()).toBe(false)
  })

  it.each(['auth', 'config'] as const)('generates a TOML snippet without a save action when read-only: %s', async reason => {
    const { dialog, request } = await open(settings({ editable: false, readOnlyReason: reason }))
    expect(dialog.text()).toContain(reason === 'auth' ? 'password' : 'writable')
    await dialog.get('textarea').setValue('9000-9010, 9500')
    await dialog.get('input').setValue(true)
    expect(dialog.get('pre').text()).toBe('allowPorts = [{ start = 9000, end = 9010 }, { single = 9500 }]\nautoAssignPortsOnly = true')
    expect(dialog.find('footer .primary').exists()).toBe(false)
    expect(request).toHaveBeenCalledTimes(1)
  })
})

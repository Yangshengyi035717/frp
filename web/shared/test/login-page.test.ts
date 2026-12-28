import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import LoginPage from '../components/LoginPage.vue'
import { locale } from '../i18n'

const initialLocale = locale.value
afterEach(() => {
  locale.value = initialLocale
})

const session = (authenticated: boolean, required = true) =>
  Response.json({ required, authenticated })

async function render(product: 'Client' | 'Server', ...responses: Response[]) {
  const request = vi.fn<typeof fetch>()
  for (const response of responses) request.mockResolvedValueOnce(response)
  vi.stubGlobal('fetch', request)
  const wrapper = mount(LoginPage, { props: { product } })
  await flushPromises()
  return { wrapper, request }
}

describe('LoginPage', () => {
  it.each([true, false])('enters an authenticated dashboard (required: %s)', async (required) => {
    const { wrapper } = await render('Client', session(true, required))
    expect(wrapper.emitted('ready')).toEqual([[required]])
    expect(wrapper.find('form').exists()).toBe(false)
  })

  it('keeps the dashboard closed and offers a retry if status is unavailable', async () => {
    const { wrapper } = await render('Client', new Response(null, { status: 503 }), session(false))
    expect(wrapper.get('[role=alert]').text()).not.toBe('')
    expect(wrapper.find('form').exists()).toBe(false)
    await wrapper.get('button.primary').trigger('click')
    await flushPromises()
    expect(wrapper.find('form').exists()).toBe(true)
    expect(wrapper.emitted('ready')).toBeUndefined()
  })

  it('stays signed out for empty or rejected credentials', async () => {
    const { wrapper, request } = await render('Server', session(false), new Response(null, { status: 401 }))
    const form = wrapper.get('form')
    await form.trigger('submit')
    expect(request).toHaveBeenCalledTimes(1)
    await wrapper.get('input[name=username]').setValue('demo')
    await wrapper.get('input[name=password]').setValue('incorrect')
    await form.trigger('submit')
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(2)
    expect(wrapper.get('[role=alert]').text()).not.toBe('')
    expect(wrapper.emitted('ready')).toBeUndefined()
  })

  it.each([true, false])('checks the session after a password-only login (authenticated: %s)', async (authenticated) => {
    const { wrapper, request } = await render(
      'Client', session(false), new Response(null, { status: 204 }), session(authenticated),
    )
    await wrapper.get('input[name=password]').setValue(' sample ')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(request.mock.calls.map(([url, init]) => {
      expect(url).toBe('../api/session')
      expect(new Headers(init?.headers).get('X-Frp-Dashboard')).toBe('1')
      return init?.method ?? 'GET'
    })).toEqual(['GET', 'POST', 'GET'])
    const post = request.mock.calls[1][1]
    expect(new Headers(post?.headers).get('Content-Type')).toContain('application/json')
    expect(JSON.parse(String(post?.body))).toEqual({ username: '', password: ' sample ' })
    expect(wrapper.emitted('ready')).toEqual(authenticated ? [[true]] : undefined)
  })

  it('keeps both fields across visibility and language changes without submitting', async () => {
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {})
    const { wrapper, request } = await render('Server', session(false))
    const username = wrapper.get<HTMLInputElement>('input[name=username]')
    const password = wrapper.get<HTMLInputElement>('input[name=password]')
    await username.setValue('demo')
    await password.setValue('sample')
    const toggle = wrapper.get('button[aria-controls=password]')
    expect(password.element.type).toBe('password')
    await toggle.trigger('click')
    expect(password.element.type).toBe('text')
    await toggle.trigger('click')
    expect(password.element.type).toBe('password')
    const labels = new Set<string>()
    for (const language of ['zh-CN', 'en', 'ja']) {
      await wrapper.get('select').setValue(language)
      expect(locale.value).toBe(language)
      labels.add(wrapper.get('button[type=submit]').text())
      expect(username.element.value).toBe('demo')
      expect(password.element.value).toBe('sample')
    }
    expect(labels.size).toBe(3)
    expect(request).toHaveBeenCalledTimes(1)
    expect(wrapper.emitted('ready')).toBeUndefined()
  })
})

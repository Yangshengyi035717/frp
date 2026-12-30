import { readFileSync } from 'node:fs'
import { expect, it } from 'vitest'

// Exercise the same in-memory document and message boundary as WebView2.
const source = (file: string) => readFileSync(new URL('../../desktop/ui/' + file, import.meta.url), 'utf8')
const html = source('index.html')
const script = source('locale.js') + '\n' + source('client.js')
const selector = (s: string) => document.querySelector<HTMLElement>(s)!
const click = (s: string) => selector(s).click()
const names = () => Array.from(document.querySelectorAll('#rows .name b'), el => el.textContent)

function boot(language = 'en') {
  const commands: unknown[] = []
  const ipc = { postMessage: (msg: string) => commands.push(JSON.parse(msg)) }
  document.body.innerHTML = new DOMParser().parseFromString(html, 'text/html').body.innerHTML
  document.body.hidden = true
  const view = { ipc, scrollTo() {} }
  const receive = new Function('window', 'document', script + '\nreturn window.receive')(view, document)
  const tunnels = ['active', 'paused', 'waiting', 'starting', 'active', 'rejected', 'portChanged'].map((status, i) => ({
    id: 'demo-' + i, name: 'item-' + i, protocol: i % 2 ? 'tcp' : 'udp',
    status, local: '127.0.0.1:80', address: 'example.test:700' + i, enabled: status !== 'paused',
  }))
  const state = { event: 'state', language, host: 'example.test', port: 7000, version: 'test',
    update: { status: 'current', auto: false }, status: 'online', tunnels, pinned: 'demo', logs: [] }
  receive(state)
  return { commands, receive, state }
}

it.each(['zh-CN', 'en', 'ja'])('finds issues beyond the five-row overview and retries only a rejected registration (%s)', lang => {
  const { commands } = boot(lang)
  expect(names()).toHaveLength(5)
  expect(selector('#issues b').textContent).toBe('2')
  click('#issues')
  expect(names()).toEqual(['item-5', 'item-6'])
  expect(selector('#issueHint').hidden).toBe(false)
  expect(document.querySelectorAll('#rows .retry-tunnel:not([hidden])')).toHaveLength(1)
  click('#rows .retry-tunnel:not([hidden])')
  expect(commands).toEqual([{ op: 'boot' }, { op: 'retryTunnel', id: 'demo-5' }])
})

it('combines ID, protocol and status, resets filters, and keeps navigation local', () => {
  const { commands } = boot()
  click('#all')
  click('[data-group=pending]')
  expect(names()).toEqual(['item-2', 'item-3'])
  const protocol = selector('#protocol') as HTMLSelectElement
  protocol.value = 'tcp'
  protocol.dispatchEvent(new Event('change'))
  expect(names()).toEqual(['item-3'])
  const query = selector('#query') as HTMLInputElement
  query.value = ' DEMO-2 '
  query.dispatchEvent(new Event('input'))
  expect(names()).toEqual([])
  expect(selector('#empty').hidden).toBe(false)
  protocol.value = ''
  protocol.dispatchEvent(new Event('change'))
  click('[data-tab=home]')
  click('[data-tab=tunnels]')
  expect(names()).toEqual(['item-2'])
  click('#resetTunnels')
  expect(names()).toHaveLength(7)
  expect(commands).toEqual([{ op: 'boot' }])
})

it('only shows retry during backoff and does not resubmit credentials for the startup switch', () => {
  const { commands, state, receive } = boot()
  receive({ ...state, pinned: '', status: 'retry', retryIn: 12 })
  expect(selector('#retryIn').textContent).toBe('Retry in 12s')
  expect((selector('#autoConnect') as HTMLButtonElement).disabled).toBe(true)
  receive({ event: 'retry', retryIn: 9 })
  expect(selector('#retryIn').textContent).toBe('Retry in 9s')
  click('#retryNow')
  receive(state)
  receive({ event: 'retry', retryIn: 8 })
  expect(selector('#retryNow').hidden).toBe(true)
  expect(selector('#retryIn').hidden).toBe(true)
  click('#autoConnect')
  expect(commands).toEqual([{ op: 'boot' }, { op: 'connect' }, { op: 'autoConnect', enabled: true }])
})

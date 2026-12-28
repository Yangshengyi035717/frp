import { afterEach, describe, expect, it, vi } from 'vitest'
import { createTranslator, detectLocale, locale, proxyStatusLabel, setLocale, sourceLabel, t } from '../i18n'

const original = locale.value
afterEach(() => {
  locale.value = original
})

describe('dashboard languages', () => {
  it('selects the supported browser language and falls back to English', () => {
    expect(detectLocale('zh-Hans-CN')).toBe('zh-CN')
    expect(detectLocale('ja-JP')).toBe('ja')
    expect(detectLocale('fr-FR')).toBe('en')
  })

  it('persists an explicit language, and still switches if storage is blocked', () => {
    const save = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {})
    setLocale('zh-CN')
    expect(save).toHaveBeenCalledWith('frp.locale', 'zh-CN')
    expect(t('Status')).toBe('状态')
    save.mockImplementation(() => { throw new Error('Storage disabled') })
    setLocale('ja')
    expect(t('Status')).toBe('状態')
  })

  it('only translates UI labels, not placeholder values or unknown phases', () => {
    const translate = createTranslator({ 'Name: {name}': ['名称：{name}', '名前：{name}'] })
    locale.value = 'zh-CN'
    expect(translate('Name: {name}', { name: 'Proxies {name}' })).toBe('名称：Proxies {name}')
    expect(sourceLabel('config')).toBe('配置')
    expect(proxyStatusLabel('check failed')).toBe('检查失败')
    locale.value = 'ja'
    expect(proxyStatusLabel('start error')).toBe('起動エラー')
    expect(proxyStatusLabel('future phase')).toBe('future phase')
    locale.value = 'en'
    expect(proxyStatusLabel('check failed')).toBe('check failed')
  })
})

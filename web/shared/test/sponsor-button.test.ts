import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { nextTick } from 'vue'
import SponsorButton from '../components/SponsorButton.vue'
import { locale } from '../i18n'

describe('sponsor dialog', () => {
  it('loads the two bundled codes only on demand and offers the same originals for download', async () => {
    const original = locale.value
    const wrapper = mount(SponsorButton, {
      global: { stubs: { BaseDialog: {
        props: ['modelValue'], template: '<aside v-if="modelValue"><slot /></aside>',
      } } },
    })
    try {
      expect(wrapper.find('img').exists()).toBe(false)
      await wrapper.get('button').trigger('click')
      for (const [lang, label, save] of [
        ['zh-CN', '赞助', '保存图片'],
        ['en', 'Sponsor', 'Save image'],
        ['ja', '支援', '画像を保存'],
      ] as const) {
        locale.value = lang
        await nextTick()
        expect(wrapper.get('button').text()).toBe(label)
        const imgs = wrapper.findAll('img')
        const downloads = wrapper.findAll('a[download]')
        expect(imgs).toHaveLength(2)
        expect(downloads.map(link => link.text())).toEqual([save, save])
        expect(downloads.map(link => link.attributes('download'))).toEqual(['wechat.png', 'alipay.png'])
        for (const [index, img] of imgs.entries()) {
          expect(img.attributes('alt')).toBeTruthy()
          expect(img.attributes('src')).toMatch(/(wechat|alipay)[.]png/)
          expect(downloads[index].attributes('href')).toBe(img.attributes('src'))
        }
      }
    } finally {
      locale.value = original
    }
  })
})

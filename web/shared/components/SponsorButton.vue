<template>
  <button type="button" class="sponsor" aria-haspopup="dialog" @click="open = true">
    <el-icon><Present /></el-icon>{{ t('Sponsor') }}
  </button>
  <BaseDialog
    v-model="open"
    :title="t('Support this edition')"
    width="min(576px, calc(100vw - 28px))"
    top="8vh"
    :append-to-body="true"
  >
    <div class="support">
      <p>{{ t('Donations help maintain this edition of frp. They are optional, and all features are free.') }}</p>
      <div class="methods">
        <section v-for="method in methods" :key="method.id" :class="method.id">
          <h3>{{ t(method.label) }}</h3>
          <img :src="method.image" :alt="t(method.alt)" width="480" height="480" />
          <a :href="method.image" :download="method.id + '.png'" :aria-label="t('Save {method} code', { method: t(method.label) })">
            <el-icon><Download /></el-icon>{{ t('Save image') }}
          </a>
        </section>
      </div>
      <p class="tip">{{ t('Scan with the matching app and check the recipient before paying.') }}</p>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Download, Present } from '@element-plus/icons-vue'
import BaseDialog from './BaseDialog.vue'
import { createTranslator } from '../i18n'
import wechat from '../sponsor/wechat.png'
import alipay from '../sponsor/alipay.png'

const open = ref(false)
const methods = [
  { id: 'wechat', label: 'WeChat', alt: 'WeChat appreciation code', image: wechat },
  { id: 'alipay', label: 'Alipay', alt: 'Alipay payment code', image: alipay },
] as const
const t = createTranslator({
  Sponsor: ['赞助', '支援'],
  'Support this edition': ['支持这个版本', 'このバージョンを支援する'],
  'Donations help maintain this edition of frp. They are optional, and all features are free.': [
    '赞助用于维护这个 frp 改版，完全自愿。所有功能均可免费使用。',
    'ご支援はこの frp 改良版の保守に役立ちます。寄付は任意で、すべての機能を無料で利用できます。',
  ],
  WeChat: ['微信赞赏', 'WeChat'],
  Alipay: ['支付宝', 'Alipay'],
  'WeChat appreciation code': ['微信赞赏码', 'WeChat 支援用コード'],
  'Alipay payment code': ['支付宝收款码', 'Alipay 支払い用コード'],
  'Save image': ['保存图片', '画像を保存'],
  'Save {method} code': ['保存{method}码', '{method} コードを保存'],
  'Scan with the matching app and check the recipient before paying.': [
    '使用对应应用扫码，付款前请核对收款方。',
    '対応するアプリで読み取り、支払い前に受取人をご確認ください。',
  ],
})
</script>

<style scoped lang="scss">
.sponsor {
  @include flex-center;
  gap: 6px;
  padding: 0 4px;
  min-height: 36px;
  border: 0;
  background: transparent;
  color: $color-text-secondary;
  font-weight: 550;
  cursor: pointer;
  white-space: nowrap;
  .el-icon { font-size: 18px; color: var(--color-danger); }
  &:hover { color: var(--color-danger); }
  @include mobile { flex: 1; font-size: 13px; }
  @media (max-width: 510px) { .el-icon { display: none; } }
}

.support {
  color: $color-text-secondary;
  line-height: 1.6;
  p { margin: 0; }
  .tip { text-align: center; font-size: 13px; color: $color-text-muted; }
}

.methods {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
  margin: 20px 0 14px;
  section {
    text-align: center;
    padding: 14px 10px 4px;
    border: 1px solid $color-border-light;
    border-radius: 14px;
    background: $color-bg-tertiary;
  }
  h3 { font-size: 16px; margin: 0 0 12px; color: $color-primary; }
  .wechat h3 { color: var(--color-success); }
  img {
    display: block;
    width: min(100%, 220px);
    height: auto;
    margin-inline: auto;
    border-radius: 8px;
  }
  a {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    color: $color-primary;
    min-height: 40px;
    text-decoration: none;
    font-size: 13px;
    &:hover { text-decoration: underline; }
  }
  @media (max-width: 515px) {
    grid-template-columns: 1fr;
    img { width: min(100%, 200px); }
  }
}
</style>

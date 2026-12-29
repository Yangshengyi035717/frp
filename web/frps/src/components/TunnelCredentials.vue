<template>
  <div class="credentials">
    <div class="result" role="status">
      <strong><el-icon aria-hidden="true"><CircleCheckFilled /></el-icon>{{ t('Tunnel created') }}</strong>
      <code>{{ tunnel.type.toUpperCase() }} · {{ target }}</code>
    </div>
    <p>{{ t('Save these credentials for frpc. The Key is shown only once.') }}</p>
    <p v-if="tunnel.visitorKey">{{ t('Share only the service name and visitor key with the visitor. There is no public address.') }}</p>
    <section v-for="field in fields" :key="field.name">
      <div class="field-header">
        <strong>{{ t(field.label) }}</strong>
        <button type="button" :aria-label="t('Copy {field}', { field: t(field.label) })" @click="copy(field.name)">
          <el-icon aria-hidden="true"><Check v-if="copied === field.name" /><CopyDocument v-else /></el-icon>
          {{ t(copied === field.name ? 'Copied' : 'Copy') }}
        </button>
      </div>
      <code :id="'issued-tunnel-' + field.name" dir="ltr" tabindex="0">{{ tunnel[field.name] }}</code>
    </section>
    <p v-if="manual" role="alert">{{ t('Select the text and copy it manually.') }}</p>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Check, CircleCheckFilled, CopyDocument } from '@element-plus/icons-vue'
import { t } from '../i18n'
import type { IssuedTunnel } from '../types/server'

const { tunnel } = defineProps<{ tunnel: IssuedTunnel; target: string }>()
const fields = [{ name: 'id', label: 'Tunnel ID' }, { name: 'key', label: 'Tunnel Key' },
  ...(tunnel.visitorKey ? [{ name: 'visitorKey', label: 'Visitor key' }] as const : [])] as const
const copied = ref<'id' | 'key' | 'visitorKey'>()
const manual = ref(false)

async function copy(name: 'id' | 'key' | 'visitorKey') {
  manual.value = false
  copied.value = undefined
  try {
    await navigator.clipboard.writeText(tunnel[name] || '')
  } catch {
    // Clipboard API needs a secure context. Keep the value selected for manual copying on HTTP.
    const node = document.getElementById('issued-tunnel-' + name)
    const selection = window.getSelection()
    if (!node || !selection) return
    selection.selectAllChildren(node)
    try {
      manual.value = !document.execCommand?.('copy')
    } catch {
      manual.value = true
    }
    if (manual.value) return
    selection.removeAllRanges()
  }
  copied.value = name
}
</script>

<style lang="scss" scoped>
.credentials {
  @include flex-column;
  gap: 12px;
  line-height: 1.55;
  color: $color-text-secondary;
}
p { margin: 0; }
.result, .field-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 6px;
}
strong, button { display: inline-flex; align-items: center; gap: 6px; }
.result {
  flex-wrap: wrap;
  overflow-wrap: anywhere;
  color: var(--color-success);
  background: var(--color-success-light);
  padding: 12px;
  border-radius: 9px;
  .el-icon { font-size: 18px; }
}
.field-header { color: $color-text-primary; }
button {
  color: $color-primary;
  font: inherit;
  font-size: 13px;
  padding: 8px;
  border: none;
  border-radius: 6px;
  background: none;
  cursor: pointer;
  &:hover { background: var(--color-primary-light); }
}
code { font: 14px/1.55 var(--font-mono); }
section code {
  display: block;
  color: $color-text-primary;
  background: $color-bg-tertiary;
  border: 1px solid $color-border-light;
  padding: 10px 12px;
  border-radius: 8px;
  overflow-wrap: anywhere;
  user-select: all;
}
</style>

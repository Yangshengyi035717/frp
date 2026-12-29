<template>
  <span class="remote" v-if="address">
    <span class="value">
      <small v-if="['stcp', 'sudp', 'xtcp'].includes(type)">{{ t('Visitor required') }}</small>
      <small v-else-if="type === 'tcpmux'">HTTP CONNECT</small>
      <bdi ref="content" dir="ltr">{{ address }}</bdi>
    </span>
    <button type="button" :title="t('Copy address')" :aria-label="t('Copy address') + ': ' + address" @click.stop="copy">
      <el-icon><CopyDocument /></el-icon>
    </button>
  </span>
  <span v-else>—</span>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { CopyDocument } from '@element-plus/icons-vue'
import { t } from '../i18n-pages'

const props = defineProps<{ type: string; address: string }>()
const content = ref<HTMLElement>()
async function copy() {
  try {
    await navigator.clipboard.writeText(props.address)
  } catch {
    const selection = window.getSelection()
    if (content.value) selection?.selectAllChildren(content.value)
    try {
      if (!document.execCommand?.('copy')) throw new Error('Clipboard unavailable')
      selection?.removeAllRanges()
    } catch {
      ElMessage.info(t('Select and copy manually'))
      return
    }
  }
  ElMessage.success(t('Address copied'))
}
</script>

<style scoped>
.remote { display: inline-flex; align-items: center; min-width: 0; gap: 4px; vertical-align: middle; }
.value { min-width: 0; overflow-wrap: anywhere; white-space: normal; font: 500 13px/1.5 var(--font-mono); }
small { display: block; font: 12px/1.4 var(--font-sans, sans-serif); color: var(--color-text-secondary); }
button { display: inline-flex; padding: 5px; border: 0; background: none; color: var(--color-primary); cursor: pointer; }
button:hover { background: var(--color-primary-light); border-radius: 6px; }
</style>

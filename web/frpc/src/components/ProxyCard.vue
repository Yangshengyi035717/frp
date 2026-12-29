<template>
  <div class="list-row proxy-row" :class="{ 'has-actions': showActions }">
    <button class="row-link proxy-name" type="button" @click="$emit('click', proxy)">{{ proxy.name }}</button>
    <span class="type-tag" :class="proxy.type">{{ proxy.type.toUpperCase() }}</span>
    <span class="status-pill" :class="getProxyStatusClass(proxy.status)" :title="proxy.err || undefined">
      <span class="status-dot"></span>{{ proxyStatusLabel(proxy.status) }}
    </span>
    <span class="endpoints">
      <RemoteAddress class="endpoint" :type="proxy.type" :address="proxy.remote_addr" />
      <el-icon class="direction"><Right /></el-icon>
      <span class="endpoint">{{ localDisplay || '—' }}</span>
    </span>
    <span v-if="showSource" class="source-label">
      <el-icon><Coin v-if="proxy.source === 'store'" /><Document v-else /></el-icon>
      {{ sourceLabel(proxy.source === 'store' ? 'store' : 'config') }}
    </span>
    <div v-if="showActions" class="row-actions">
      <PopoverMenu :width="150" placement="bottom-end">
        <template #trigger>
          <ActionButton variant="outline" size="small" :aria-label="t('Actions for {name}', { name: proxy.name })">
            <el-icon><MoreFilled /></el-icon>
          </ActionButton>
        </template>
        <PopoverMenuItem v-if="proxy.status === 'disabled'" @click="$emit('toggle', proxy, true)">
          <el-icon><Open /></el-icon>{{ t('Enable') }}
        </PopoverMenuItem>
        <PopoverMenuItem v-else @click="$emit('toggle', proxy, false)">
          <el-icon><TurnOff /></el-icon>{{ t('Disable') }}
        </PopoverMenuItem>
        <PopoverMenuItem @click="$emit('edit', proxy)">
          <el-icon><Edit /></el-icon>{{ t('Edit') }}
        </PopoverMenuItem>
        <PopoverMenuItem danger @click="$emit('delete', proxy)">
          <el-icon><Delete /></el-icon>{{ t('Delete') }}
        </PopoverMenuItem>
      </PopoverMenu>
    </div>
    <el-icon v-else class="row-arrow"><ArrowRight /></el-icon>
  </div>
</template>

<script setup lang="ts">
import RemoteAddress from './RemoteAddress.vue'
import { computed } from 'vue'
import { ArrowRight, Coin, Delete, Document, Edit, MoreFilled, Open, Right, TurnOff } from '@element-plus/icons-vue'
import ActionButton from '@shared/components/ActionButton.vue'
import PopoverMenu from '@shared/components/PopoverMenu.vue'
import PopoverMenuItem from '@shared/components/PopoverMenuItem.vue'
import { proxyStatusLabel, sourceLabel } from '@shared/i18n'
import { t } from '../i18n-pages'
import { getProxyStatusClass, type ProxyStatus } from '../types'

const props = defineProps<{
  proxy: ProxyStatus
  showSource?: boolean
  showActions?: boolean
}>()

defineEmits<{
  click: [proxy: ProxyStatus]
  edit: [proxy: ProxyStatus]
  delete: [proxy: ProxyStatus]
  toggle: [proxy: ProxyStatus, enabled: boolean]
}>()

const localDisplay = computed(() => props.proxy.plugin ? 'plugin:' + props.proxy.plugin : props.proxy.local_addr)
</script>

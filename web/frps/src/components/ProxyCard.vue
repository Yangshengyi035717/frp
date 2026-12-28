<template>
  <router-link class="resource-row proxy-row" :to="proxyLink">
    <span>
      <span class="resource-identity">
        <strong>{{ proxy.name }}</strong>
        <span v-if="showType" class="type-tag" :class="proxy.type">
          {{ proxy.type.toUpperCase() }}
        </span>
      </span>
      <span v-if="proxy.clientID" class="row-note">
        <el-icon :aria-label="t('Client')"><Monitor /></el-icon>
        {{ proxy.user ? proxy.user + '.' + proxy.clientID : proxy.clientID }}
      </span>
    </span>
    <span class="resource-metrics">
      <span class="mono">
        <span class="metric-label">{{ t('Port') }}</span>
        {{ proxy.port || '—' }}
      </span>
      <span>
        <span class="metric-label">{{ t('Connections') }}</span>
        {{ proxy.conns }}
      </span>
      <span>
        <span class="metric-label">{{ t('Inbound today') }}</span>
        <el-icon class="inbound" aria-hidden="true"><Bottom /></el-icon>
        {{ formatFileSize(proxy.trafficIn) }}
      </span>
      <span>
        <span class="metric-label">{{ t('Outbound today') }}</span>
        <el-icon class="outbound" aria-hidden="true"><Top /></el-icon>
        {{ formatFileSize(proxy.trafficOut) }}
      </span>
    </span>
    <span class="status-pill" :class="proxy.status">
      <span class="status-dot"></span>
      {{ t(proxy.status === 'online' ? 'Online' : 'Offline') }}
    </span>
    <el-icon class="row-arrow" aria-hidden="true"><ArrowRight /></el-icon>
  </router-link>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { ArrowRight, Bottom, Monitor, Top } from '@element-plus/icons-vue'
import { t } from '../i18n'
import { formatFileSize } from '../utils/format'
import type { BaseProxy } from '../utils/proxy'

const props = defineProps<{ proxy: BaseProxy; showType?: boolean }>()
const route = useRoute()
const proxyLink = computed(() => ({
  name: 'ProxyDetail',
  params: { name: props.proxy.name },
  query:
    route.name === 'ClientDetail' && route.params.key
      ? { from: 'client', client: route.params.key }
      : undefined,
}))
</script>

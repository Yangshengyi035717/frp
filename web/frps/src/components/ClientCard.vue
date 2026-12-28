<template>
  <router-link
    class="resource-row client-row"
    :to="{ name: 'ClientDetail', params: { key: client.key } }"
  >
    <span class="resource-identity">
      <el-icon class="client-icon" aria-hidden="true"><Monitor /></el-icon>
      <span>
        <strong>{{ client.displayName }}</strong>
        <span v-if="client.hostname" class="row-note">{{ client.hostname }}</span>
      </span>
    </span>
    <span class="resource-metrics">
      <span class="mono">
        <span class="metric-label">{{ t('IP address') }}</span>
        {{ client.ip || '—' }}
      </span>
      <span>
        <span class="metric-label">{{ t('Version') }}</span>
        {{ client.version ? 'v' + client.version : '—' }}
        <span v-if="client.wireProtocolLabel" class="row-note">
          {{ client.wireProtocolLabel }}
        </span>
      </span>
      <span>
        <span class="metric-label">{{ t('Last activity') }}</span>
        {{ client.online ? client.lastConnectedAgo : client.disconnectedAgo || '—' }}
      </span>
    </span>
    <span class="status-pill" :class="client.online ? 'online' : 'offline'">
      <span class="status-dot"></span>
      {{ t(client.online ? 'Online' : 'Offline') }}
    </span>
    <el-icon class="row-arrow" aria-hidden="true"><ArrowRight /></el-icon>
  </router-link>
</template>

<script setup lang="ts">
import { ArrowRight, Monitor } from '@element-plus/icons-vue'
import { t } from '../i18n'
import type { Client } from '../utils/client'

defineProps<{ client: Client }>()
</script>

<template>
  <div class="server-overview">
    <header class="overview-header">
      <h1 class="page-title">{{ t('Server overview') }}</h1>
      <span v-if="updatedAt" class="timestamp">
        {{ t('Updated {time}', { time: updatedAt.toLocaleTimeString(locale) }) }}
      </span>
      <div class="overview-actions">
        <ActionButton v-if="data" size="small" aria-haspopup="dialog" @click="showPorts = true">
          <el-icon><Setting /></el-icon>{{ t('Port ranges') }}
        </ActionButton>
        <ActionButton v-if="data" size="small" variant="outline" aria-haspopup="dialog" @click="showTunnels = true">
          <el-icon aria-hidden="true"><Key /></el-icon>{{ t('Tunnels') }}
        </ActionButton>
        <ActionButton size="small" variant="outline" :aria-label="t('Refresh')" :disabled="loading" @click="fetchData">
          <el-icon :class="{ 'is-loading': loading }"><Refresh /></el-icon><span>{{ t('Refresh') }}</span>
        </ActionButton>
      </div>
    </header>
    <div v-if="failed" class="fetch-error panel" role="alert">
      <el-icon><Warning /></el-icon>{{ t('Could not refresh server data.') }}
    </div>
    <div v-if="!data && loading" v-loading="loading" class="loading" />
    <template v-if="data">
      <PortPolicyDialog v-model="showPorts" :active="data.config" @sync-active="syncActivePolicy" />
      <TunnelDialog v-model="showTunnels" @port-ranges="showPorts = true" @sync-active="syncActivePolicy" />
      <section class="stats">
        <StatCard :label="t('Connected clients')" :value="data.status.clientCounts.toLocaleString(locale)" type="clients" to="/clients" />
        <StatCard :label="t('Active proxies')" :value="proxyCount.toLocaleString(locale)" type="proxies" to="/proxies" />
        <StatCard :label="t('Connections')" :value="data.status.curConns.toLocaleString(locale)" type="connections" />
        <StatCard :label="t('Traffic today')" :value="formatFileSize(total)" type="traffic" />
      </section>

      <div class="charts">
        <section class="panel chart">
          <header>
            <h2>{{ t('Network traffic') }}</h2>
            <span class="badge">{{ t('Today') }}</span>
          </header>
          <div class="traffic-summary">
            <el-progress
              class="traffic-donut"
              type="circle"
              aria-hidden="true"
              :width="162"
              :stroke-width="17"
              stroke-linecap="butt"
              color="var(--chart-in)"
              :style="{ '--el-fill-color-light': total ? 'var(--chart-out)' : 'var(--color-bg-muted)' }"
              :percentage="inboundPercent"
            >
              <span class="total-label">{{ t('Total') }}</span>
              <strong>{{ formatFileSize(total) }}</strong>
            </el-progress>
            <dl class="legend">
              <div v-for="item in traffic" :key="item.label" :class="item.direction">
                <dt>
                  <el-icon><component :is="item.icon" /></el-icon>
                  {{ t(item.label) }}
                </dt>
                <dd>
                  {{ formatFileSize(item.value) }}
                  <span>{{ item.share.toLocaleString(locale, { style: 'percent', maximumFractionDigits: 1 }) }}</span>
                </dd>
              </div>
            </dl>
          </div>
        </section>

        <section class="panel chart">
          <header>
            <h2>{{ t('Proxy types') }}</h2>
            <router-link to="/proxies" class="view-all">{{ t('View all') }} <el-icon><ArrowRight /></el-icon></router-link>
          </header>
          <div v-if="protocols.length" class="protocols">
            <router-link v-for="[type, count] in protocols" :key="type" :to="'/proxies/' + type" class="protocol">
              <span class="protocol-label">{{ type.toUpperCase() }}</span>
              <el-progress :percentage="count / proxyCount * 100" :show-text="false" :stroke-width="8" color="var(--chart-in)" aria-hidden="true" />
              <strong>{{ count.toLocaleString(locale) }}</strong>
              <el-icon><ArrowRight /></el-icon>
            </router-link>
          </div>
          <p v-else class="no-data">{{ t('No active proxies') }}</p>
        </section>
      </div>

      <section class="panel configuration">
        <header>
          <h2><el-icon><Setting /></el-icon>{{ t('Server configuration') }}</h2>
          <span v-if="data.version" class="badge version">v{{ data.version }}</span>
        </header>
        <dl class="config-grid">
          <div v-for="[label, value] in configItems" :key="label">
            <dt>{{ label }}</dt>
            <dd>{{ value }}</dd>
          </div>
        </dl>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { ArrowRight, BottomLeft, Key, Refresh, Setting, TopRight, Warning } from '@element-plus/icons-vue'
import ActionButton from '@shared/components/ActionButton.vue'
import { locale } from '@shared/i18n'
import { t } from '../i18n'
import { formatFileSize } from '../utils/format'
import StatCard from '../components/StatCard.vue'
import PortPolicyDialog from '../components/PortPolicyDialog.vue'
import TunnelDialog from '../components/TunnelDialog.vue'
import { getServerInfo } from '../api/server'
import type { ActivePortPolicy, ServerInfo } from '../types/server'

const data = ref<ServerInfo>()
const showPorts = ref(false)
const showTunnels = ref(false)
const loading = ref(false)
const failed = ref(false)
const updatedAt = ref<Date>()
const protocols = computed(() =>
  Object.entries(data.value?.status.proxyTypeCount ?? {})
    .filter(([, count]) => count > 0)
    .sort((a, b) => b[1] - a[1]),
)
const proxyCount = computed(() => protocols.value.reduce((sum, [, count]) => sum + count, 0))
const inbound = computed(() => data.value?.status.totalTrafficIn ?? 0)
const outbound = computed(() => data.value?.status.totalTrafficOut ?? 0)
const total = computed(() => inbound.value + outbound.value)
const inboundPercent = computed(() => total.value ? inbound.value / total.value * 100 : 0)
const traffic = computed(() => [
  { label: 'Inbound', direction: 'in', icon: BottomLeft, value: inbound.value, share: inboundPercent.value / 100 },
  { label: 'Outbound', direction: 'out', icon: TopRight, value: outbound.value, share: total.value ? outbound.value / total.value : 0 },
] as const)

const configItems = computed(() => {
  const c = data.value?.config
  if (!c) return []
  const fields: [string, number | string][] = [[t('Bind port'), c.bindPort]]
  const ports = { KCP: c.kcpBindPort, QUIC: c.quicBindPort, HTTP: c.vhostHTTPPort, HTTPS: c.vhostHTTPSPort, TCPMux: c.tcpmuxHTTPConnectPort }
  for (const [protocol, port] of Object.entries(ports)) {
    if (port) fields.push([t('{protocol} port', { protocol }), port])
  }
  if (c.subdomainHost) fields.push([t('Subdomain host'), c.subdomainHost])
  fields.push([t('Max pool size'), c.maxPoolCount], [t('Ports per client'), c.maxPortsPerClient || t('Unlimited')])
  fields.push([t('Remote port assignment'), c.autoAssignPortsOnly ? t('Automatic only') : t('Automatic or manual')])
  fields.push([t('Allowed ports'), c.allowPortsStr || t('Unlimited')])
  fields.push([t('Force TLS'), c.tlsForce ? t('Enabled') : t('Disabled')])
  fields.push([t('Heartbeat timeout'), t('{seconds} s', { seconds: c.heartbeatTimeout })])
  return fields
})

let lastPolicyUpdate: ActivePortPolicy | undefined
function syncActivePolicy(policy: ActivePortPolicy) {
  lastPolicyUpdate = policy
  if (data.value) Object.assign(data.value.config, policy)
}

async function fetchData() {
  const policyAtStart = lastPolicyUpdate
  loading.value = true
  failed.value = false
  try {
    const snapshot = await getServerInfo()
    // A refresh started before a policy update can still supply fresh traffic data.
    if (lastPolicyUpdate !== policyAtStart) Object.assign(snapshot.config, lastPolicyUpdate)
    data.value = snapshot
    updatedAt.value = new Date()
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(fetchData)
</script>

<style scoped lang="scss">
.server-overview {
  @include flex-column;
  gap: 20px;
  font-variant-numeric: tabular-nums;
}

header, h2, .view-all, .fetch-error, .overview-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}
header { justify-content: space-between; }
.overview-header { flex-wrap: wrap; }
.overview-actions { flex-wrap: wrap; }
h2 { margin: 0; font-size: 17px; font-weight: 650; letter-spacing: -0.01em; }
h2 .el-icon { color: $color-text-muted; font-size: 19px; }
.timestamp { margin-left: auto; margin-right: 6px; font-size: 13px; color: $color-text-muted; }
.fetch-error { padding: 16px; color: $color-danger; }
.loading { min-height: 200px; }

.stats, .charts, .config-grid { display: grid; gap: 18px; }
.stats, .config-grid { grid-template-columns: repeat(4, minmax(0, 1fr)); }
.charts { grid-template-columns: repeat(2, minmax(0, 1fr)); }
.chart, .configuration { padding: 22px 24px; }
.chart { @include flex-column; gap: 20px; }
.badge {
  background: $color-bg-muted;
  color: $color-text-secondary;
  font-size: 12px;
  font-weight: 550;
  padding: 3px 9px;
  border-radius: 6px;
}

.traffic-summary {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: space-evenly;
  gap: 28px;
  padding: 0 8px;
}
.traffic-donut {
  flex: none;
  strong { display: block; color: $color-text-primary; font-size: 20px; margin-top: 6px; }
}
.total-label, dt { font-size: 13px; color: $color-text-muted; }
dl, dd { margin: 0; }
.legend {
  flex: 1;
  max-width: 248px;
  .in { --accent: var(--chart-in); }
  .out { --accent: var(--chart-out); border-top: 1px solid $color-border-lighter; padding-top: 14px; margin-top: 14px; }
  dt, dd { display: flex; align-items: center; gap: 6px; }
  dt .el-icon { color: var(--accent); font-size: 18px; }
  dd { font-size: 21px; font-weight: 650; margin-top: 3px; flex-wrap: wrap; }
  dd span { margin-left: auto; font-size: 13px; font-weight: 500; color: $color-text-secondary; }
}

.view-all { color: $color-primary; text-decoration: none; font-size: 13px; gap: 4px; }
.view-all:hover { text-decoration: underline; }
.protocols {
  @include flex-column;
  flex: 1;
  justify-content: center;
  gap: 4px;
  min-height: 164px;
}
.protocol {
  display: grid;
  grid-template-columns: 56px minmax(0, 1fr) auto 14px;
  align-items: center;
  text-decoration: none;
  gap: 12px;
  min-height: 30px;
  color: $color-text-primary;
  border-radius: 6px;
  --el-fill-color-light: var(--color-bg-muted);
  &:hover { background: $color-bg-hover; color: $color-primary; }
  .el-icon { color: $color-text-light; font-size: 13px; }
  strong { font-weight: 600; min-width: 30px; text-align: right; }
}
.protocol-label { font: 600 13px/1.5 var(--font-mono); }
.no-data { margin: auto; color: $color-text-muted; }
.version { font-family: var(--font-mono); color: $color-primary; background: var(--color-primary-light); }
.config-grid {
  margin-top: 18px;
  border-top: 1px solid $color-border-lighter;
  padding-top: 18px;
  overflow-wrap: anywhere;
  dd { margin-top: 4px; font-weight: 600; }
}

@media (max-width: 1000px) {
  .stats, .config-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .charts { grid-template-columns: minmax(0, 1fr); }
}
@include mobile {
  .stats, .charts, .server-overview { gap: 12px; }
  .overview-header { margin-bottom: 4px; }
  .timestamp { display: none; }
  h2 { font-size: 16px; }
  .chart, .configuration { padding: 16px; }
  .chart { gap: 16px; }
  .traffic-summary { gap: 14px; padding: 0; }
  .legend dd { font-size: 16px; }
  .legend dd span { font-size: 12px; }
  .protocols { min-height: 0; }
  .no-data { padding: 28px 0; }
}
@media (max-width: 480px) {
  .overview-actions {
    gap: 6px;
    .action-button { padding-inline: 10px; }
    .outline[aria-label] span { display: none; }
  }
  .traffic-donut {
    :deep(.el-progress-circle) { width: 32vw !important; height: 32vw !important; }
    strong { font-size: clamp(12px, 3.75vw, 16px); }
  }
}
</style>

<template>
  <div class="server-resources">
    <nav class="detail-path" :aria-label="t('Breadcrumb')">
      <button type="button" :aria-label="t('Go back')" @click="goBack">
        <el-icon><ArrowLeft /></el-icon>
      </button>
      <router-link :to="fromClient ? '/clients' : '/proxies'">
        {{ t(fromClient ? 'Clients' : 'Proxies') }}
      </router-link>
      <el-icon aria-hidden="true"><ArrowRight /></el-icon>
      <template v-if="fromClient || clientKey">
        <router-link :to="{ name: 'ClientDetail', params: { key: fromClient || clientKey } }">
          {{ fromClient || clientKey }}
        </router-link>
        <el-icon aria-hidden="true"><ArrowRight /></el-icon>
      </template>
      <span aria-current="page">{{ proxyName }}</span>
    </nav>

    <div v-loading="loading" class="detail-body">
      <template v-if="proxy">
        <section class="panel detail-card">
          <div class="detail-title">
            <h1>{{ proxy.name }}</h1>
            <span class="type-tag" :class="proxy.type">{{ proxy.type.toUpperCase() }}</span>
            <span class="status-pill" :class="proxy.status">
              <span class="status-dot"></span>
              {{ t(proxy.status === 'online' ? 'Online' : 'Offline') }}
            </span>
          </div>
          <div class="detail-meta">
            <router-link
              v-if="clientKey"
              :to="{ name: 'ClientDetail', params: { key: clientKey } }"
            >
              <el-icon :aria-label="t('Client')"><Monitor /></el-icon>
              {{ clientKey }}
            </router-link>
            <span v-if="proxy.lastStartTime">
              {{ t('Last started {time}', { time: proxy.lastStartTime }) }}
            </span>
            <span v-if="proxy.lastCloseTime">
              {{ t('Last closed {time}', { time: proxy.lastCloseTime }) }}
            </span>
          </div>
          <dl class="detail-fields">
            <div v-if="proxy.port">
              <dt>{{ t('Port') }}</dt>
              <dd>{{ proxy.port }}</dd>
            </div>
            <div>
              <dt>{{ t('Connections') }}</dt>
              <dd>{{ proxy.conns }}</dd>
            </div>
            <div>
              <dt>{{ t('Inbound today') }}</dt>
              <dd>
                <el-icon class="inbound" aria-hidden="true"><Bottom /></el-icon>
                {{ formatFileSize(proxy.trafficIn) }}
              </dd>
            </div>
            <div>
              <dt>{{ t('Outbound today') }}</dt>
              <dd>
                <el-icon class="outbound" aria-hidden="true"><Top /></el-icon>
                {{ formatFileSize(proxy.trafficOut) }}
              </dd>
            </div>
          </dl>
        </section>

        <section class="panel detail-card">
          <h2>{{ t('Configuration') }}</h2>
          <dl class="detail-fields">
            <div>
              <dt>{{ t('Encryption') }}</dt>
              <dd>{{ featureState(proxy.encryption) }}</dd>
            </div>
            <div>
              <dt>{{ t('Compression') }}</dt>
              <dd>{{ featureState(proxy.compression) }}</dd>
            </div>
            <div v-for="field in configFields" :key="field.label">
              <dt>{{ t(field.label) }}</dt>
              <dd>{{ Array.isArray(field.value) ? field.value.join(', ') : field.value }}</dd>
            </div>
          </dl>
          <dl v-if="proxy.annotations.size" class="detail-fields">
            <div v-for="[key, value] in proxy.annotations" :key="key">
              <dt>{{ key }}</dt>
              <dd class="mono">{{ value }}</dd>
            </div>
          </dl>
        </section>

        <section class="panel detail-card">
          <h2>{{ t('Traffic history') }}</h2>
          <Traffic :proxy-name="proxyName" />
        </section>
      </template>

      <div v-else-if="!loading" class="panel not-found">
        <h1 class="page-title">{{ t('Proxy not found') }}</h1>
        <p>{{ t('The proxy does not exist or has been removed.') }}</p>
        <router-link to="/proxies">{{ t('Back to Proxies') }}</router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import '../assets/css/resources.scss'
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowLeft, ArrowRight, Bottom, Monitor, Top } from '@element-plus/icons-vue'
import { t } from '../i18n'
import { formatFileSize } from '../utils/format'
import { getProxyByNameV2 } from '../api/proxy'
import { getServerInfo } from '../api/server'
import {
  BaseProxy,
  TCPProxy,
  UDPProxy,
  HTTPProxy,
  HTTPSProxy,
  TCPMuxProxy,
  STCPProxy,
  SUDPProxy,
} from '../utils/proxy'
import Traffic from '../components/Traffic.vue'
import type { ServerInfo } from '../types/server'

const route = useRoute()
const router = useRouter()
const proxyName = computed(() => route.params.name as string)
const fromClient = computed(() => {
  if (route.query.from === 'client' && route.query.client) {
    return route.query.client as string
  }
  return null
})
const proxy = ref<BaseProxy | null>(null)
const loading = ref(true)

const goBack = () => {
  if (window.history.length > 1) {
    router.back()
  } else {
    router.push('/proxies')
  }
}

let serverInfo: ServerInfo | null = null

const clientKey = computed(() => {
  const item = proxy.value
  if (!item?.clientID) return ''
  return item.user ? item.user + '.' + item.clientID : item.clientID
})

const featureState = (enabled: boolean) => {
  if (proxy.value?.status === 'offline') return t('Unavailable')
  return t(enabled ? 'Enabled' : 'Disabled')
}

const configFields = computed(() => {
  const item = proxy.value
  if (!item) return []
  const fields = [
    { label: 'Custom domains', value: item.customDomains },
    { label: 'Subdomain', value: item.subdomain },
    { label: 'Locations', value: item.locations },
    { label: 'Host rewrite', value: item.hostHeaderRewrite },
    { label: 'Multiplexer', value: item.multiplexer },
    { label: 'Route by HTTP user', value: item.routeByHTTPUser },
  ] as const
  return fields.filter(({ value }) => value?.length)
})

const fetchServerInfo = async () => {
  if (serverInfo) return serverInfo
  const res = await getServerInfo()
  serverInfo = res
  return serverInfo
}

const fetchProxy = async () => {
  const name = proxyName.value
  if (!name) {
    loading.value = false
    return
  }

  try {
    const data = await getProxyByNameV2(name)
    const info = await fetchServerInfo()
    const config = info.config
    const type = data.type || data.conf?.type || ''

    if (type === 'tcp') {
      proxy.value = new TCPProxy(data)
    } else if (type === 'udp') {
      proxy.value = new UDPProxy(data)
    } else if (type === 'http' && config.vhostHTTPPort) {
      proxy.value = new HTTPProxy(
        data,
        config.vhostHTTPPort,
        config.subdomainHost,
      )
    } else if (type === 'https' && config.vhostHTTPSPort) {
      proxy.value = new HTTPSProxy(
        data,
        config.vhostHTTPSPort,
        config.subdomainHost,
      )
    } else if (type === 'tcpmux' && config.tcpmuxHTTPConnectPort) {
      proxy.value = new TCPMuxProxy(
        data,
        config.tcpmuxHTTPConnectPort,
        config.subdomainHost,
      )
    } else if (type === 'stcp') {
      proxy.value = new STCPProxy(data)
    } else if (type === 'sudp') {
      proxy.value = new SUDPProxy(data)
    } else {
      proxy.value = new BaseProxy(data)
      proxy.value.type = type
    }
  } catch (error: any) {
    ElMessage.error(t('Failed to fetch proxy: {error}', { error: error.message }))
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchProxy()
})
</script>

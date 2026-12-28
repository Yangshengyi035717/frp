<template>
  <div class="server-resources">
    <nav class="detail-path" :aria-label="t('Breadcrumb')">
      <button type="button" :aria-label="t('Go back')" @click="goBack">
        <el-icon><ArrowLeft /></el-icon>
      </button>
      <router-link to="/clients">{{ t('Clients') }}</router-link>
      <el-icon aria-hidden="true"><ArrowRight /></el-icon>
      <span aria-current="page">{{ client?.displayName || route.params.key }}</span>
    </nav>

    <div v-loading="loading" class="detail-body">
      <template v-if="client">
        <section class="panel detail-card">
          <div class="detail-title">
            <el-icon class="client-icon" aria-hidden="true"><Monitor /></el-icon>
            <h1>{{ client.displayName }}</h1>
            <span class="status-pill" :class="client.online ? 'online' : 'offline'">
              <span class="status-dot"></span>
              {{ t(client.online ? 'Online' : 'Offline') }}
            </span>
          </div>
          <div v-if="client.hostname || client.ip || client.version" class="detail-meta">
            <span v-if="client.hostname">{{ client.hostname }}</span>
            <span v-if="client.ip" class="mono">{{ client.ip }}</span>
            <span v-if="client.version">v{{ client.version }}</span>
          </div>
          <dl class="detail-fields">
            <div>
              <dt>{{ t('Connections') }}</dt>
              <dd>{{ client.status.curConns }}</dd>
            </div>
            <div>
              <dt>{{ t('Run ID') }}</dt>
              <dd class="mono">{{ client.runID }}</dd>
            </div>
            <div v-if="client.wireProtocol">
              <dt>{{ t('Protocol') }}</dt>
              <dd>{{ client.wireProtocol }}</dd>
            </div>
            <div>
              <dt>{{ t('First connected') }}</dt>
              <dd>{{ client.firstConnectedAgo }}</dd>
            </div>
            <div>
              <dt>{{ t(client.online ? 'Connected' : 'Disconnected') }}</dt>
              <dd>
                {{ client.online ? client.lastConnectedAgo : client.disconnectedAgo || '—' }}
              </dd>
            </div>
          </dl>
        </section>

        <section class="panel resource-panel">
          <div class="resource-toolbar">
            <h2>{{ t('Proxies') }} <span class="resource-count">{{ total }}</span></h2>
            <el-input
              v-model="proxySearch"
              :aria-label="t('Search proxies')"
              :placeholder="t('Search proxies...')"
              :prefix-icon="Search"
              clearable
              class="search-input"
            />
          </div>
          <div v-loading="proxiesLoading" class="resource-results">
            <template v-if="proxies.length">
              <div class="resource-head resource-row proxy-row" aria-hidden="true">
                <span>{{ t('Proxy') }}</span>
                <span>{{ t('Port') }}</span>
                <span>{{ t('Connections') }}</span>
                <span>{{ t('Inbound today') }}</span>
                <span>{{ t('Outbound today') }}</span>
                <span>{{ t('Status') }}</span>
              </div>
              <ProxyCard
                v-for="proxy in proxies"
                :key="proxy.type + ':' + proxy.name"
                :proxy="proxy"
                show-type
              />
            </template>
            <el-empty
              v-else-if="!proxiesLoading"
              :image-size="74"
              :description="
                proxySearch.trim()
                  ? t('No proxies match “{query}”', { query: proxySearch })
                  : t('No proxies found')
              "
            />
          </div>
          <div v-if="total > 0" class="resource-pagination">
            <ElPagination
              :current-page="page"
              :page-size="pageSize"
              :page-sizes="[10, 20, 50, 100]"
              :total="total"
              :pager-count="5"
              layout="total, sizes, ->, prev, pager, next"
              @current-change="onPageChange"
              @size-change="onPageSizeChange"
            />
          </div>
        </section>
      </template>

      <div v-else-if="!loading" class="panel not-found">
        <h1 class="page-title">{{ t('Client not found') }}</h1>
        <p>{{ t('The client does not exist or has been removed.') }}</p>
        <router-link to="/clients">{{ t('Back to Clients') }}</router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import '../assets/css/resources.scss'
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElPagination } from 'element-plus'
import { ArrowLeft, ArrowRight, Monitor, Search } from '@element-plus/icons-vue'
import { t } from '../i18n'
import { Client } from '../utils/client'
import { getClientV2 } from '../api/client'
import { getProxiesV2 } from '../api/proxy'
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
import { getServerInfo } from '../api/server'
import ProxyCard from '../components/ProxyCard.vue'
import type { ProxyStatsInfo } from '../types/proxy'
import type { ServerInfo } from '../types/server'

const route = useRoute()
const router = useRouter()
const client = ref<Client | null>(null)
const loading = ref(true)

const goBack = () => {
  if (window.history.length > 1) {
    router.back()
  } else {
    router.push('/clients')
  }
}
const proxiesLoading = ref(false)
const proxies = ref<BaseProxy[]>([])
const proxySearch = ref('')
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
let requestSeq = 0
let searchDebounceTimer: number | null = null

let serverInfoPromise: Promise<ServerInfo> | null = null

const fetchServerInfo = (): Promise<ServerInfo> => {
  if (!serverInfoPromise) {
    serverInfoPromise = getServerInfo().catch((err) => {
      serverInfoPromise = null
      throw err
    })
  }
  return serverInfoPromise
}

const fetchClient = async (): Promise<boolean> => {
  const key = route.params.key as string
  if (!key) {
    loading.value = false
    return false
  }
  try {
    const data = await getClientV2(key)
    client.value = new Client(data)
    return true
  } catch (error: any) {
    ElMessage.error(t('Failed to fetch client: {error}', { error: error.message }))
    return false
  } finally {
    loading.value = false
  }
}

const convertProxy = async (
  proxy: ProxyStatsInfo,
): Promise<BaseProxy | null> => {
  const type = proxy.type || ''
  if (type === 'tcp') {
    return new TCPProxy(proxy)
  }
  if (type === 'udp') {
    return new UDPProxy(proxy)
  }
  if (type === 'http') {
    const info = await fetchServerInfo()
    if (info && info.config.vhostHTTPPort) {
      return new HTTPProxy(
        proxy,
        info.config.vhostHTTPPort,
        info.config.subdomainHost,
      )
    }
    return null
  }
  if (type === 'https') {
    const info = await fetchServerInfo()
    if (info && info.config.vhostHTTPSPort) {
      return new HTTPSProxy(
        proxy,
        info.config.vhostHTTPSPort,
        info.config.subdomainHost,
      )
    }
    return null
  }
  if (type === 'tcpmux') {
    const info = await fetchServerInfo()
    if (info && info.config.tcpmuxHTTPConnectPort) {
      return new TCPMuxProxy(
        proxy,
        info.config.tcpmuxHTTPConnectPort,
        info.config.subdomainHost,
      )
    }
    return null
  }
  if (type === 'stcp') {
    return new STCPProxy(proxy)
  }
  if (type === 'sudp') {
    return new SUDPProxy(proxy)
  }

  const bp = new BaseProxy(proxy)
  bp.type = type
  return bp
}

const convertProxies = async (items: ProxyStatsInfo[]): Promise<BaseProxy[]> => {
  const converted = await Promise.all(items.map((item) => convertProxy(item)))
  return converted.filter((item): item is BaseProxy => item !== null)
}

const fetchProxies = async () => {
  if (!client.value) return
  const seq = ++requestSeq
  proxiesLoading.value = true

  try {
    const q = proxySearch.value.trim()
    const data = await getProxiesV2({
      page: page.value,
      pageSize: pageSize.value,
      q: q || undefined,
      clientID: client.value.clientID,
      user: client.value.user,
    })
    if (seq !== requestSeq) return

    const maxPage = Math.max(1, Math.ceil(data.total / data.pageSize))
    if (data.items.length === 0 && data.total > 0 && data.page > maxPage) {
      page.value = maxPage
      await fetchProxies()
      return
    }

    const converted = await convertProxies(data.items)
    if (seq !== requestSeq) return

    proxies.value = converted
    total.value = data.total
    page.value = data.page
    pageSize.value = data.pageSize
  } catch (error: any) {
    if (seq !== requestSeq) return
    ElMessage.error(t('Failed to fetch proxies: {error}', { error: error.message }))
  } finally {
    if (seq === requestSeq) {
      proxiesLoading.value = false
    }
  }
}

const clearSearchDebounce = () => {
  if (searchDebounceTimer !== null) {
    window.clearTimeout(searchDebounceTimer)
    searchDebounceTimer = null
  }
}

const invalidateProxyRequests = () => {
  requestSeq++
  proxiesLoading.value = false
}

const resetPageAndFetch = () => {
  clearSearchDebounce()
  page.value = 1
  fetchProxies()
}

const onPageChange = (value: number) => {
  clearSearchDebounce()
  page.value = value
  fetchProxies()
}

const onPageSizeChange = (value: number) => {
  pageSize.value = value
  resetPageAndFetch()
}

watch(proxySearch, () => {
  clearSearchDebounce()
  invalidateProxyRequests()
  page.value = 1
  searchDebounceTimer = window.setTimeout(() => {
    searchDebounceTimer = null
    fetchProxies()
  }, 300)
})

onUnmounted(() => {
  clearSearchDebounce()
})

onMounted(async () => {
  const ok = await fetchClient()
  if (!ok || !client.value) return

  fetchProxies()
})
</script>

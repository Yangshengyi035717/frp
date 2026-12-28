<template>
  <div class="server-resources">
    <div class="resource-header">
      <h1 class="page-title">{{ t('Proxies') }}</h1>
      <div class="resource-actions">
        <ActionButton variant="outline" size="small" @click="refreshData">
          <el-icon aria-hidden="true"><Refresh /></el-icon>
          {{ t('Refresh') }}
        </ActionButton>
        <ActionButton
          variant="outline"
          size="small"
          danger
          @click="showClearDialog = true"
        >
          <el-icon aria-hidden="true"><Delete /></el-icon>
          {{ t('Clear Offline') }}
        </ActionButton>
      </div>
    </div>

    <section class="panel resource-panel" :aria-label="t('Proxies')">
      <div class="resource-toolbar">
        <div
          class="resource-filters protocol-filters"
          role="group"
          :aria-label="t('Proxy type')"
        >
          <button
            v-for="type in proxyTypes"
            :key="type"
            type="button"
            :aria-pressed="activeType === type"
            @click="activeType = type"
          >
            {{ type === 'all' ? t('All') : type.toUpperCase() }}
          </button>
        </div>
        <el-input
          v-model="searchText"
          :aria-label="t('Search proxies')"
          :placeholder="t('Search proxies...')"
          :prefix-icon="Search"
          clearable
          class="search-input"
        />
      </div>
      <div v-loading="loading" class="resource-results">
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
            :show-type="activeType === 'all'"
          />
        </template>
        <el-empty
          v-else-if="!loading"
          :image-size="74"
          :description="t('No proxies found')"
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

    <ConfirmDialog
      v-model="showClearDialog"
      :title="t('Clear Offline')"
      :message="t('Are you sure you want to clear all offline proxies?')"
      :confirm-text="t('Clear')"
      :cancel-text="t('Cancel')"
      danger
      @confirm="handleClearConfirm"
    />
  </div>
</template>

<script setup lang="ts">
import '../assets/css/resources.scss'
import { computed, ref, watch, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElPagination } from 'element-plus'
import { Delete, Refresh, Search } from '@element-plus/icons-vue'
import { t } from '../i18n'
import ActionButton from '@shared/components/ActionButton.vue'
import ConfirmDialog from '@shared/components/ConfirmDialog.vue'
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
import ProxyCard from '../components/ProxyCard.vue'
import {
  getProxiesV2,
  clearOfflineProxies as apiClearOfflineProxies,
} from '../api/proxy'
import { getServerInfo } from '../api/server'
import type { ProxyStatsInfo } from '../types/proxy'
import type { ServerInfo } from '../types/server'

const route = useRoute()
const router = useRouter()

const proxyTypes = ['all', 'tcp', 'udp', 'http', 'https', 'tcpmux', 'stcp', 'xtcp', 'sudp']

const activeType = computed({
  get: () => (route.params.type as string) || 'all',
  set: (type: string) => router.replace({ params: { type }, query: route.query }),
})
const proxies = ref<BaseProxy[]>([])
const loading = ref(false)
const searchText = ref('')
const showClearDialog = ref(false)
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
let requestSeq = 0
let searchDebounceTimer: number | null = null

// Server info cache - cache the Promise itself so concurrent first calls
// from Promise.all (convertProxies) don't kick off multiple HTTP requests.
let serverInfoPromise: Promise<ServerInfo> | null = null

const fetchServerInfo = (): Promise<ServerInfo> => {
  if (!serverInfoPromise) {
    serverInfoPromise = getServerInfo().catch((err) => {
      // Allow retry after failure
      serverInfoPromise = null
      throw err
    })
  }
  return serverInfoPromise
}

const convertProxy = async (
  proxy: ProxyStatsInfo,
): Promise<BaseProxy | null> => {
  const type = proxy.type || activeType.value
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
  // Fallback for types without a dedicated class (e.g. xtcp). Matches the
  // pattern in ProxyDetail.vue so the type tag and meta render correctly.
  const bp = new BaseProxy(proxy)
  bp.type = type
  return bp
}

const convertProxies = async (items: ProxyStatsInfo[]): Promise<BaseProxy[]> => {
  const converted = await Promise.all(items.map((item) => convertProxy(item)))
  return converted.filter((item): item is BaseProxy => item !== null)
}

const fetchData = async (silent = false) => {
  const seq = ++requestSeq
  if (!silent) loading.value = true

  try {
    const q = searchText.value.trim()
    const data = await getProxiesV2({
      page: page.value,
      pageSize: pageSize.value,
      type: activeType.value === 'all' ? undefined : activeType.value,
      q: q || undefined,
    })
    if (seq !== requestSeq) return

    const maxPage = Math.max(1, Math.ceil(data.total / data.pageSize))
    if (data.items.length === 0 && data.total > 0 && data.page > maxPage) {
      page.value = maxPage
      await fetchData(silent)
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
    ElMessage({
      showClose: true,
      message: t('Failed to fetch proxies: {error}', { error: error.message }),
      type: 'error',
    })
  } finally {
    if (seq === requestSeq) {
      loading.value = false
    }
  }
}

const clearSearchDebounce = () => {
  if (searchDebounceTimer !== null) {
    window.clearTimeout(searchDebounceTimer)
    searchDebounceTimer = null
  }
}

const resetPageAndFetch = () => {
  clearSearchDebounce()
  page.value = 1
  fetchData()
}

const refreshData = () => {
  fetchData()
}

const onPageChange = (value: number) => {
  clearSearchDebounce()
  page.value = value
  fetchData()
}

const onPageSizeChange = (value: number) => {
  pageSize.value = value
  resetPageAndFetch()
}

const handleClearConfirm = async () => {
  showClearDialog.value = false
  await clearOfflineProxies()
}

const clearOfflineProxies = async () => {
  try {
    await apiClearOfflineProxies()
    ElMessage({
      message: t('Successfully cleared offline proxies'),
      type: 'success',
    })
    fetchData()
  } catch (err: any) {
    ElMessage({
      message: t('Failed to clear offline proxies: {error}', { error: err.message }),
      type: 'warning',
    })
  }
}

const sanitizeClientQuery = () => {
  const hasClientQuery =
    Object.prototype.hasOwnProperty.call(route.query, 'clientID') ||
    Object.prototype.hasOwnProperty.call(route.query, 'user')
  if (!hasClientQuery) return

  const query = { ...route.query }
  delete query.clientID
  delete query.user
  router.replace({ query })
}

watch(activeType, resetPageAndFetch)

watch(searchText, () => {
  clearSearchDebounce()
  page.value = 1
  searchDebounceTimer = window.setTimeout(() => {
    searchDebounceTimer = null
    fetchData()
  }, 300)
})

watch(() => route.query, sanitizeClientQuery)

onUnmounted(() => {
  clearSearchDebounce()
})

// Initial fetch
sanitizeClientQuery()
fetchData()
</script>

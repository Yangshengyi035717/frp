<template>
  <div class="server-resources">
    <div class="resource-header">
      <h1 class="page-title">{{ t('Clients') }}</h1>
    </div>

    <section class="panel resource-panel" :aria-label="t('Clients')">
      <div class="resource-toolbar">
        <div class="resource-filters" role="group" :aria-label="t('Client status')">
          <button
            v-for="tab in statusTabs"
            :key="tab.value"
            type="button"
            :aria-pressed="statusFilter === tab.value"
            @click="statusFilter = tab.value"
          >
            {{ t(tab.label) }}
            <span v-if="statusFilter === tab.value" class="filter-count">{{ total }}</span>
          </button>
        </div>
        <el-input
          v-model="searchText"
          :aria-label="t('Search clients')"
          :placeholder="t('Search clients...')"
          :prefix-icon="Search"
          clearable
          class="search-input"
        />
      </div>
      <div v-loading="loading" class="resource-results">
        <template v-if="clients.length">
          <div class="resource-head resource-row client-row" aria-hidden="true">
            <span>{{ t('Client') }}</span>
            <span>{{ t('IP address') }}</span>
            <span>{{ t('Version') }}</span>
            <span>{{ t('Last activity') }}</span>
            <span>{{ t('Status') }}</span>
          </div>
          <ClientCard
            v-for="client in clients"
            :key="client.key"
            :client="client"
          />
        </template>
        <el-empty
          v-else-if="!loading"
          :image-size="74"
          :description="t('No clients found')"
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
  </div>
</template>

<script setup lang="ts">
import '../assets/css/resources.scss'
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { ElMessage, ElPagination } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import { t } from '../i18n'
import { Client } from '../utils/client'
import ClientCard from '../components/ClientCard.vue'
import { getClientsV2 } from '../api/client'

const clients = ref<Client[]>([])
const loading = ref(false)
const searchText = ref('')
const statusFilter = ref<'all' | 'online' | 'offline'>('all')
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)

let refreshTimer: number | null = null
let searchDebounceTimer: number | null = null
let requestSeq = 0

const statusTabs = [
  { value: 'all', label: 'All' },
  { value: 'online', label: 'Online' },
  { value: 'offline', label: 'Offline' },
] as const

const fetchData = async (silent = false) => {
  const seq = ++requestSeq
  if (!silent) loading.value = true
  try {
    const data = await getClientsV2({
      page: page.value,
      pageSize: pageSize.value,
      status: statusFilter.value,
      q: searchText.value.trim(),
    })
    if (seq !== requestSeq) return

    const maxPage = Math.max(1, Math.ceil(data.total / data.pageSize))
    if (data.items.length === 0 && data.total > 0 && data.page > maxPage) {
      page.value = maxPage
      await fetchData(silent)
      return
    }

    clients.value = data.items.map((item) => new Client(item))
    total.value = data.total
    page.value = data.page
    pageSize.value = data.pageSize
  } catch (error: any) {
    if (seq !== requestSeq) return
    ElMessage({
      showClose: true,
      message: t('Failed to fetch clients: {error}', { error: error.message }),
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

const onPageChange = (value: number) => {
  clearSearchDebounce()
  page.value = value
  fetchData()
}

const onPageSizeChange = (value: number) => {
  pageSize.value = value
  resetPageAndFetch()
}

const startAutoRefresh = () => {
  refreshTimer = window.setInterval(() => {
    fetchData(true)
  }, 5000)
}

const stopAutoRefresh = () => {
  if (refreshTimer !== null) {
    window.clearInterval(refreshTimer)
    refreshTimer = null
  }
}

watch(statusFilter, () => {
  resetPageAndFetch()
})

watch(searchText, () => {
  clearSearchDebounce()
  page.value = 1
  searchDebounceTimer = window.setTimeout(() => {
    searchDebounceTimer = null
    fetchData()
  }, 300)
})

onMounted(() => {
  fetchData()
  startAutoRefresh()
})

onUnmounted(() => {
  stopAutoRefresh()
  clearSearchDebounce()
})
</script>

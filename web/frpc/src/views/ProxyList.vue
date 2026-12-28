<template>
  <div class="client-list proxies-page">
    <header class="list-header">
      <h1 class="page-title">{{ t('Proxies') }}</h1>
      <div class="tab-buttons">
        <button class="tab-btn" :class="{ active: !isStore }" :aria-pressed="!isStore" @click="switchTab('status')">{{ t('Status') }}</button>
        <button class="tab-btn" :class="{ active: isStore }" :aria-pressed="isStore" @click="switchTab('store')">{{ t('Store') }}</button>
      </div>
      <div class="tab-actions">
        <ActionButton class="refresh-button" variant="outline" size="small" :aria-label="t('Refresh')" :disabled="loading" @click="refreshData">
          <el-icon :class="{ 'is-loading': loading }"><Refresh /></el-icon><span>{{ t('Refresh') }}</span>
        </ActionButton>
        <ActionButton v-if="isStore && proxyStore.storeEnabled" size="small" @click="router.push('/proxies/create')">
          <el-icon><Plus /></el-icon>{{ t('New Proxy') }}
        </ActionButton>
      </div>
    </header>

    <StatusPills v-if="!isStore" v-model="statusFilter" :items="proxyStore.proxies" />

    <section class="list-panel panel" v-loading="loading">
      <StoreDisabled v-if="isStore && proxyStore.storeChecked && !proxyStore.storeEnabled" />
      <div v-else-if="error && !loading" class="empty-state" role="alert">
        <el-icon><Warning /></el-icon>
        <p class="empty-text">{{ isStore ? t('Failed to load store proxies') : t('Failed to fetch status') }}</p>
        <p class="empty-hint">{{ error }}</p>
      </div>
      <template v-else-if="!isStore || proxyStore.storeEnabled">
        <div class="filter-bar">
          <el-input v-model="filters.search" class="search-input" clearable :prefix-icon="Search"
            :aria-label="t('Search proxies')" :placeholder="isStore ? t('Search proxies') : t('Search name, type or address')" />
          <FilterDropdown v-if="!isStore" v-model="sourceFilter" :label="t('Source')" :options="sourceOptions" :min-width="142" :is-mobile="isMobile" />
          <FilterDropdown v-model="filters.type" :label="t('Type')" :options="typeOptions" :min-width="130" :is-mobile="isMobile" />
        </div>
        <div v-if="filtered.length" class="proxy-list">
          <div class="list-row proxy-row list-head" :class="{ 'has-actions': isStore }">
            <span>{{ t('Proxy name') }}</span>
            <span>{{ t('Type') }}</span>
            <span>{{ t('Status') }}</span>
            <span>{{ t('Remote address') }}</span>
            <span></span>
            <span>{{ t('Local address') }}</span>
            <span v-if="!isStore">{{ t('Source') }}</span>
          </div>
          <ProxyCard v-for="p in filtered" :key="p.name" :proxy="p"
            :show-source="!isStore" :show-actions="isStore"
            @click="goToDetail(p.name)" @edit="handleEdit" @toggle="handleToggleProxy" @delete="handleDeleteProxy(p.name)" />
        </div>
        <div v-else-if="!loading" class="empty-state">
          <el-icon><Connection /></el-icon>
          <template v-if="filters.type || filters.search || (!isStore && (sourceFilter || statusFilter))">
            <p class="empty-text">{{ t('No matching proxies') }}</p>
            <ActionButton variant="outline" size="small" @click="clearFilters">{{ t('Reset filters') }}</ActionButton>
          </template>
          <p v-else-if="isStore" class="empty-text">{{ t('No stored proxies') }}</p>
          <template v-else>
            <p class="empty-text">{{ t('No proxies found') }}</p>
            <p class="empty-hint">{{ t('Proxies appear here once configured and connected.') }}</p>
          </template>
        </div>
      </template>
    </section>

    <ConfirmDialog v-model="deleteDialog.visible" :title="t('Delete Proxy')"
      :message="t('Delete “{name}”? This action cannot be undone.', { name: deleteDialog.name })"
      :confirm-text="t('Delete')" danger :loading="deleteDialog.loading" :is-mobile="isMobile" @confirm="doDelete" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, reactive, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Connection, Plus, Search, Refresh, Warning } from '@element-plus/icons-vue'
import ActionButton from '@shared/components/ActionButton.vue'
import FilterDropdown from '@shared/components/FilterDropdown.vue'
import ConfirmDialog from '@shared/components/ConfirmDialog.vue'
import { sourceLabel } from '@shared/i18n'
import { t, errorText } from '../i18n-pages'
import StatusPills from '../components/StatusPills.vue'
import StoreDisabled from '../components/StoreDisabled.vue'
import ProxyCard from '../components/ProxyCard.vue'
import { useProxyStore } from '../stores/proxy'
import { useResponsive } from '../composables/useResponsive'
import { normalizeProxyStatusGroup, PROXY_TYPES, type ProxyStatus } from '../types'
import '../assets/css/lists.scss'

const { isMobile } = useResponsive()
const route = useRoute()
const router = useRouter()
const proxyStore = useProxyStore()
const isStore = computed(() => route.query.tab === 'store')
const loading = computed(() => proxyStore.loading || (isStore.value && proxyStore.storeLoading))
const error = computed(() => isStore.value ? proxyStore.storeError : proxyStore.error)
const deleteDialog = reactive({ visible: false, loading: false, name: '' })

const switchTab = (tab: string) => {
  router.replace({ query: tab === 'status' ? {} : { tab } })
}

// Retain each tab's filters when switching between runtime and stored proxies.
const statusFilter = ref('')
const sourceFilter = ref('')
const runtimeFilters = reactive({ search: '', type: '' })
const storeFilters = reactive({ search: '', type: '' })
const filters = computed(() => isStore.value ? storeFilters : runtimeFilters)
const clearFilters = () => {
  filters.value.search = filters.value.type = ''
  if (!isStore.value) statusFilter.value = sourceFilter.value = ''
}
const sourceOptions = computed(() => ['config', 'store'].map(value => ({ label: sourceLabel(value), value })))
const typeOptions = computed(() => {
  const items = isStore.value ? proxyStore.storeProxies : proxyStore.proxies
  const types = new Set(items.map(p => p.type))
  const ordered = new Set([...PROXY_TYPES.filter(type => types.has(type)), ...types])
  return Array.from(ordered, value => ({ label: value.toUpperCase(), value }))
})
const filtered = computed(() => {
  const { type, search } = filters.value
  const query = search.trim().toLowerCase()
  if (isStore.value) {
    return proxyStore.storeProxies
      .filter(p => (!type || p.type === type) && p.name.toLowerCase().includes(query))
      .map(proxyStore.storeProxyWithStatus)
  }
  return proxyStore.proxies.filter(p => {
    if (type && p.type !== type) return false
    if (statusFilter.value && normalizeProxyStatusGroup(p.status) !== statusFilter.value) return false
    if (sourceFilter.value && (p.source || 'config') !== sourceFilter.value) return false
    return !query || [p.name, p.type, p.local_addr, p.remote_addr, p.plugin].some(
      value => value?.toLowerCase().includes(query),
    )
  })
})

function loadStatus() {
  proxyStore.fetchStatus().catch(err => ElMessage.error(errorText('Failed to get status: {error}', err)))
}
function loadStoreProxies() {
  proxyStore.fetchStoreProxies().catch(err => ElMessage.error(errorText('Failed to load store proxies: {error}', err)))
}
function refreshData() {
  loadStatus()
  if (isStore.value) loadStoreProxies()
}

const goToDetail = (name: string) => {
  router.push('/proxies/detail/' + encodeURIComponent(name))
}
const handleEdit = (proxy: ProxyStatus) => {
  router.push('/proxies/' + encodeURIComponent(proxy.name) + '/edit')
}
const handleToggleProxy = async (proxy: ProxyStatus, enabled: boolean) => {
  try {
    await proxyStore.toggleProxy(proxy.name, enabled)
    ElMessage.success(enabled ? t('Proxy enabled') : t('Proxy disabled'))
  } catch (err: any) {
    ElMessage.error(errorText('Operation failed: {error}', err))
  }
}
const handleDeleteProxy = (name: string) => {
  deleteDialog.name = name
  deleteDialog.visible = true
}
const doDelete = async () => {
  deleteDialog.loading = true
  try {
    await proxyStore.deleteProxy(deleteDialog.name)
    ElMessage.success(t('Proxy deleted'))
    deleteDialog.visible = false
    loadStatus()
  } catch (err: any) {
    ElMessage.error(errorText('Delete failed: {error}', err))
  } finally {
    deleteDialog.loading = false
  }
}

watch(isStore, enabled => {
  if (enabled) loadStoreProxies()
})
onMounted(refreshData)
</script>

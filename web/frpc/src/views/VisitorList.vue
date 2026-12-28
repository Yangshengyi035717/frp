<template>
  <div class="client-list visitors-page">
    <header class="list-header">
      <h1 class="page-title">{{ t('Visitors') }}</h1>
      <div class="tab-actions">
        <ActionButton class="refresh-button" variant="outline" size="small" :aria-label="t('Refresh')" :disabled="visitorStore.loading" @click="fetchData">
          <el-icon :class="{ 'is-loading': visitorStore.loading }"><Refresh /></el-icon><span>{{ t('Refresh') }}</span>
        </ActionButton>
        <ActionButton v-if="visitorStore.storeEnabled" size="small" @click="router.push('/visitors/create')">
          <el-icon><Plus /></el-icon>{{ t('New Visitor') }}
        </ActionButton>
      </div>
    </header>
    <section v-loading="visitorStore.loading" class="list-panel panel">
      <StoreDisabled v-if="visitorStore.storeChecked && !visitorStore.storeEnabled" />
      <div v-else-if="visitorStore.error && !visitorStore.loading" class="empty-state" role="alert">
        <el-icon><Warning /></el-icon>
        <p class="empty-text">{{ t('Failed to load store visitors') }}</p>
        <p class="empty-hint">{{ visitorStore.error }}</p>
      </div>
      <template v-else-if="visitorStore.storeEnabled">
        <div class="filter-bar">
          <el-input v-model="searchText" :placeholder="t('Search visitors')" :aria-label="t('Search visitors')" clearable class="search-input" :prefix-icon="Search" />
          <FilterDropdown v-model="typeFilter" :label="t('Type')" :options="typeOptions" :min-width="130" :is-mobile="isMobile" />
        </div>
        <template v-if="filteredVisitors.length">
          <div class="list-row visitor-row list-head">
            <span>{{ t('Visitor name') }}</span>
            <span>{{ t('Type') }}</span>
            <span>{{ t('Server name') }}</span>
            <span>{{ t('Bind address') }}</span>
          </div>
          <div v-for="v in filteredVisitors" :key="v.name" class="list-row visitor-row">
            <button class="row-link" type="button" @click="router.push('/visitors/detail/' + encodeURIComponent(v.name))">{{ v.name }}</button>
            <span class="type-tag" :class="v.type">{{ v.type.toUpperCase() }}</span>
            <span class="server-name"><span class="mobile-label">{{ t('Server name') }}</span>{{ v[v.type]?.serverName || '—' }}</span>
            <span class="bind-address endpoint"><span class="mobile-label">{{ t('Bind address') }}</span>{{ bindAddress(v) }}</span>
            <div class="row-actions">
              <PopoverMenu :width="150" placement="bottom-end">
                <template #trigger>
                  <ActionButton variant="outline" size="small" :aria-label="t('Actions for {name}', { name: v.name })">
                    <el-icon><MoreFilled /></el-icon>
                  </ActionButton>
                </template>
                <PopoverMenuItem @click="router.push('/visitors/' + encodeURIComponent(v.name) + '/edit')">
                  <el-icon><Edit /></el-icon>{{ t('Edit') }}
                </PopoverMenuItem>
                <PopoverMenuItem danger @click="handleDelete(v.name)">
                  <el-icon><Delete /></el-icon>{{ t('Delete') }}
                </PopoverMenuItem>
              </PopoverMenu>
            </div>
          </div>
        </template>
        <div v-else-if="!visitorStore.loading" class="empty-state">
          <el-icon><User /></el-icon>
          <template v-if="typeFilter || searchText">
            <p class="empty-text">{{ t('No matching visitors') }}</p>
            <ActionButton variant="outline" size="small" @click="clearFilters">{{ t('Reset filters') }}</ActionButton>
          </template>
          <p v-else class="empty-text">{{ t('No visitors found') }}</p>
        </div>
      </template>
    </section>
    <ConfirmDialog v-model="deleteDialog.visible" :title="t('Delete Visitor')"
      :message="t('Delete “{name}”? This action cannot be undone.', { name: deleteDialog.name })"
      :confirm-text="t('Delete')" danger :loading="deleteDialog.loading" :is-mobile="isMobile" @confirm="doDelete" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Search, Refresh, MoreFilled, Edit, Delete, Plus, User, Warning } from '@element-plus/icons-vue'
import ActionButton from '@shared/components/ActionButton.vue'
import FilterDropdown from '@shared/components/FilterDropdown.vue'
import PopoverMenu from '@shared/components/PopoverMenu.vue'
import PopoverMenuItem from '@shared/components/PopoverMenuItem.vue'
import ConfirmDialog from '@shared/components/ConfirmDialog.vue'
import StoreDisabled from '../components/StoreDisabled.vue'
import { t, errorText } from '../i18n-pages'
import { useVisitorStore } from '../stores/visitor'
import { useResponsive } from '../composables/useResponsive'
import { VISITOR_TYPES, type VisitorDefinition } from '../types'
import '../assets/css/lists.scss'

const { isMobile } = useResponsive()
const router = useRouter()
const visitorStore = useVisitorStore()
const searchText = ref('')
const typeFilter = ref('')
const deleteDialog = reactive({ visible: false, loading: false, name: '' })
const typeOptions = VISITOR_TYPES.map(value => ({ label: value.toUpperCase(), value }))
const filteredVisitors = computed(() => {
  const query = searchText.value.trim().toLowerCase()
  return visitorStore.storeVisitors.filter(v =>
    (!typeFilter.value || v.type === typeFilter.value) && v.name.toLowerCase().includes(query),
  )
})

function bindAddress(visitor: VisitorDefinition) {
  const block = visitor[visitor.type]
  if (!block?.bindPort || block.bindPort < 0) return '—'
  return (block.bindAddr || '127.0.0.1') + ':' + block.bindPort
}
function clearFilters() {
  searchText.value = typeFilter.value = ''
}
function fetchData() {
  visitorStore.fetchStoreVisitors().catch(err => ElMessage.error(errorText('Failed to load store visitors: {error}', err)))
}
function handleDelete(name: string) {
  deleteDialog.name = name
  deleteDialog.visible = true
}
async function doDelete() {
  deleteDialog.loading = true
  try {
    await visitorStore.deleteVisitor(deleteDialog.name)
    ElMessage.success(t('Visitor deleted'))
    deleteDialog.visible = false
  } catch (err: any) {
    ElMessage.error(errorText('Delete failed: {error}', err))
  } finally {
    deleteDialog.loading = false
  }
}

onMounted(fetchData)
</script>

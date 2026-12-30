<template>
  <div class="form-page proxy-detail-page">
    <router-link :to="listPath" class="breadcrumb-link">
      <el-icon><ArrowLeft /></el-icon>{{ t('Proxies') }}
    </router-link>

    <header v-if="proxy" class="form-header">
      <div>
        <div class="header-title-row">
          <h1 class="page-title">{{ proxy.name }}</h1>
          <span class="status-pill" :class="statusClass">
            <span class="status-dot"></span>
            {{ proxyStatusLabel(proxy.status) }}
          </span>
        </div>
        <p class="header-subtitle">
          {{ t('Source: {source} · Type: {type}', { source: sourceLabel(displaySource), type: proxy.type.toUpperCase() }) }}
        </p>
        <p v-if="proxy.remote_addr" class="header-subtitle">
          {{ t('Remote address') }}: <RemoteAddress :type="proxy.type" :address="proxy.remote_addr" />
        </p>
        <p v-if="hasShadowedStoreDef" class="source-note">
          {{ t('Showing active config proxy; a store definition with this name is currently inactive.') }}
        </p>
      </div>
      <div v-if="isStore" class="header-actions">
        <ActionButton @click="handleEdit">
          <el-icon><Edit /></el-icon>{{ t('Edit') }}
        </ActionButton>
      </div>
    </header>

    <div v-if="notFound" class="not-found panel">
      <p class="empty-text">{{ t('Proxy not found') }}</p>
      <p class="empty-hint">{{ t('The proxy "{name}" does not exist.', { name: proxyName }) }}</p>
      <ActionButton variant="outline" @click="router.push(listPath)">
        {{ t('Back to Proxies') }}
      </ActionButton>
    </div>

    <div v-else-if="proxy" v-loading="loading" class="detail-content">
      <!-- Error Banner -->
      <div v-if="proxy.err" class="error-banner">
        <el-icon class="error-icon"><Warning /></el-icon>
        <div>
          <div class="error-title">{{ t('Connection Error') }}</div>
          <div class="error-message">{{ proxy.err }}</div>
        </div>
      </div>

      <!-- Config Sections -->
      <ProxyFormLayout
        v-if="formData"
        :model-value="formData"
        readonly
      />
    </div>

    <div v-else v-loading="loading" class="loading-area"></div>

  </div>
</template>

<script setup lang="ts">
import RemoteAddress from '../components/RemoteAddress.vue'
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowLeft, Edit, Warning } from '@element-plus/icons-vue'
import { proxyStatusLabel, sourceLabel } from '@shared/i18n'
import { errorText, t } from '../i18n-pages'
import '../assets/css/form-page.scss'
import ActionButton from '@shared/components/ActionButton.vue'
import ProxyFormLayout from '../components/proxy-form/ProxyFormLayout.vue'
import { getProxyConfig, getStoreProxy } from '../api/frpc'
import { useProxyStore } from '../stores/proxy'
import { isHttpNotFound } from '../stores/store-availability'
import {
  getProxyStatusClass,
  storeProxyToForm,
  type ProxyStatus,
  type ProxyDefinition,
  type ProxyFormData,
} from '../types'

const route = useRoute()
const router = useRouter()
const proxyStore = useProxyStore()

const proxyName = route.params.name as string
const proxy = ref<ProxyStatus | null>(null)
const proxyConfig = ref<ProxyDefinition | null>(null)
const loading = ref(true)
const notFound = ref(false)
const isStore = ref(false)
const hasShadowedStoreDef = ref(false)
const listPath = computed(() => {
  const tab = route.query.tab
  const fromStore = tab === 'store' || (tab !== 'status' && isStore.value)
  return fromStore ? '/proxies?tab=store' : '/proxies'
})

onMounted(async () => {
  try {
    await proxyStore.fetchStatus()
    const found = proxyStore.proxies.find((p) => p.name === proxyName)

    let configDef: ProxyDefinition | null = null
    let configErr: any = null
    try {
      configDef = await getProxyConfig(proxyName)
      proxyConfig.value = configDef
    } catch (err: any) {
      if (!isHttpNotFound(err)) {
        configErr = err
      }
    }

    if (found) {
      isStore.value = found.source === 'store'
      proxy.value = found
      if (!isStore.value) {
        hasShadowedStoreDef.value = proxyStore.storeProxies.some(
          (p) => p.name === proxyName,
        )
      }
      if (configErr) {
        ElMessage.error(errorText('Failed to load proxy config: {error}', configErr))
      }
      return
    }

    if (configErr) {
      ElMessage.error(errorText('Failed to load proxy: {error}', configErr))
      return
    }

    // Proxy is not active in runtime status; check store definition
    let storeDef: ProxyDefinition | null = null
    try {
      storeDef = await getStoreProxy(proxyName)
      isStore.value = true
    } catch (err: any) {
      isStore.value = false
      if (!isHttpNotFound(err)) {
        ElMessage.error(errorText('Failed to load store proxy: {error}', err))
        if (!configDef) {
          return
        }
      }
    }

    const def = storeDef ?? configDef
    if (def) {
      proxyConfig.value = def
      const block = (def as any)[def.type]
      const localIP = block?.localIP || '127.0.0.1'
      const localPort = block?.localPort
      const enabled = block?.enabled !== false
      proxy.value = {
        name: def.name,
        type: def.type,
        status: enabled ? 'waiting' : 'disabled',
        err: '',
        local_addr: localPort != null ? `${localIP}:${localPort}` : '',
        remote_addr: proxyStore.storeProxyWithStatus(def).remote_addr,
        plugin: block?.plugin?.type || '',
        source: isStore.value ? 'store' : 'config',
      }
    } else {
      notFound.value = true
    }
  } catch (err: any) {
    ElMessage.error(errorText('Failed to load proxy: {error}', err))
  } finally {
    loading.value = false
  }
})

const displaySource = computed(() =>
  isStore.value ? 'store' : 'config',
)

const statusClass = computed(() => getProxyStatusClass(proxy.value?.status))

const formData = computed((): ProxyFormData | null => {
  if (!proxyConfig.value) return null
  const form = storeProxyToForm(proxyConfig.value)
  const port = proxy.value?.remote_addr?.match(/:(\d+)$/)?.[1]
  if (form.tunnelID && port) form.remotePort = Number(port)
  return form
})

const handleEdit = () => {
  router.push('/proxies/' + encodeURIComponent(proxyName) + '/edit')
}
</script>

<style scoped lang="scss">
.error-banner {
  display: flex;
  align-items: flex-start;
  gap: $spacing-md;
  padding: $spacing-lg $spacing-xl;
  background: var(--color-danger-light);
  border: 1px solid color-mix(in srgb, $color-danger 20%, transparent);
  border-radius: var(--radius-panel);
  margin-bottom: $spacing-lg;
  color: $color-danger;

  .error-icon {
    flex-shrink: 0;
    font-size: $font-size-xl;
  }

  .error-title {
    font-size: $font-size-md;
    font-weight: $font-weight-semibold;
  }

  .error-message {
    margin-top: $spacing-xs;
    font: 13px/1.5 var(--font-mono);
    color: $color-text-secondary;
  }
}
</style>

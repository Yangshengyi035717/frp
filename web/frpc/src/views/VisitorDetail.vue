<template>
  <div class="form-page visitor-detail-page">
    <router-link to="/visitors" class="breadcrumb-link">
      <el-icon><ArrowLeft /></el-icon>{{ t('Visitors') }}
    </router-link>

    <header v-if="visitor" class="form-header">
      <div>
        <h1 class="page-title">{{ visitor.name }}</h1>
        <p class="header-subtitle">
          {{ t('Source: {source} · Type: {type}', { source: sourceLabel(displaySource), type: visitor.type.toUpperCase() }) }}
        </p>
        <p v-if="hasShadowedStoreDef" class="source-note">
          {{ t('Showing active config visitor; a store definition with this name is currently inactive.') }}
        </p>
      </div>
      <div v-if="isStore" class="header-actions">
        <ActionButton @click="handleEdit">
          <el-icon><Edit /></el-icon>{{ t('Edit') }}
        </ActionButton>
      </div>
    </header>

    <div v-if="notFound" class="not-found panel">
      <p class="empty-text">{{ t('Visitor not found') }}</p>
      <p class="empty-hint">{{ t('The visitor "{name}" does not exist.', { name: visitorName }) }}</p>
      <ActionButton variant="outline" @click="router.push('/visitors')">
        {{ t('Back to Visitors') }}
      </ActionButton>
    </div>

    <div v-else-if="visitor" v-loading="loading" class="detail-content">
      <VisitorFormLayout
        v-if="formData"
        :model-value="formData"
        readonly
      />
    </div>

    <div v-else v-loading="loading" class="loading-area"></div>

  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowLeft, Edit } from '@element-plus/icons-vue'
import { sourceLabel } from '@shared/i18n'
import { errorText, t } from '../i18n-pages'
import '../assets/css/form-page.scss'
import ActionButton from '@shared/components/ActionButton.vue'
import VisitorFormLayout from '../components/visitor-form/VisitorFormLayout.vue'
import { getVisitorConfig, getStoreVisitor } from '../api/frpc'
import { isHttpNotFound } from '../stores/store-availability'
import type { VisitorDefinition, VisitorFormData } from '../types'
import { storeVisitorToForm } from '../types'

const route = useRoute()
const router = useRouter()

const visitorName = route.params.name as string
const visitor = ref<VisitorDefinition | null>(null)
const loading = ref(true)
const notFound = ref(false)
const isStore = ref(false)
const hasShadowedStoreDef = ref(false)

const displaySource = computed(() => (isStore.value ? 'store' : 'config'))

onMounted(async () => {
  try {
    const config = await getVisitorConfig(visitorName)
    visitor.value = config

    const configBlock = (config as any)[config.type]
    const configEnabled = configBlock?.enabled !== false

    // Only treat as store visitor if the store definition is active (or both are disabled)
    try {
      const storeDef = await getStoreVisitor(visitorName)
      const storeBlock = (storeDef as any)[storeDef.type]
      const storeDefEnabled = storeBlock?.enabled !== false

      if (storeDefEnabled || !configEnabled) {
        isStore.value = true
      } else {
        isStore.value = false
        hasShadowedStoreDef.value = true
      }
    } catch (err: any) {
      isStore.value = false
      if (!isHttpNotFound(err)) {
        ElMessage.error(errorText('Failed to check store visitor: {error}', err))
      }
    }
  } catch (err: any) {
    if (isHttpNotFound(err)) {
      notFound.value = true
    } else {
      ElMessage.error(errorText('Failed to load visitor: {error}', err))
    }
  } finally {
    loading.value = false
  }
})

const formData = computed<VisitorFormData | null>(() => {
  if (!visitor.value) return null
  return storeVisitorToForm(visitor.value)
})

const handleEdit = () => {
  router.push('/visitors/' + encodeURIComponent(visitorName) + '/edit')
}
</script>

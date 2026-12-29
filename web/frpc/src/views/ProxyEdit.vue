<template>
  <div class="form-page proxy-edit-page">
    <router-link to="/proxies?tab=store" class="breadcrumb-link">
      <el-icon><ArrowLeft /></el-icon>{{ t('Proxies') }}
    </router-link>
    <header class="form-header edit-header">
      <h1 class="page-title">{{ isEditing ? t('Edit Proxy') : t('New Proxy') }}</h1>
      <div class="header-actions">
        <ActionButton variant="outline" @click="goBack">{{ t('Cancel') }}</ActionButton>
        <ActionButton :loading="saving" @click="handleSave">
          {{ isEditing ? t('Update') : t('Create') }}
        </ActionButton>
      </div>
    </header>

    <div v-loading="pageLoading" class="edit-content">
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-position="top"
        @submit.prevent
      >
        <ProxyFormLayout v-model="form" :editing="isEditing" />
      </el-form>
    </div>

    <ConfirmDialog
      v-model="leaveDialogVisible"
      :title="t('Unsaved Changes')"
      :message="t('You have unsaved changes. Are you sure you want to leave?')"
      :is-mobile="isMobile"
      @confirm="handleLeaveConfirm"
      @cancel="handleLeaveCancel"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, nextTick } from 'vue'
import { useRoute, useRouter, onBeforeRouteLeave } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowLeft } from '@element-plus/icons-vue'
import { errorText, t, useValidationLocale } from '../i18n-pages'
import '../assets/css/form-page.scss'
import type { FormInstance, FormRules } from 'element-plus'
import {
  type ProxyFormData,
  createDefaultProxyForm,
  formToStoreProxy,
  storeProxyToForm,
} from '../types'
import { getStoreProxy } from '../api/frpc'
import { useProxyStore } from '../stores/proxy'
import ActionButton from '@shared/components/ActionButton.vue'
import ConfirmDialog from '@shared/components/ConfirmDialog.vue'
import ProxyFormLayout from '../components/proxy-form/ProxyFormLayout.vue'
import { useResponsive } from '../composables/useResponsive'

const { isMobile } = useResponsive()
const route = useRoute()
const router = useRouter()
const proxyStore = useProxyStore()

const isEditing = computed(() => !!route.params.name)
const pageLoading = ref(false)
const saving = ref(false)
const formRef = ref<FormInstance>()
const form = ref<ProxyFormData>(createDefaultProxyForm())
const dirty = ref(false)
const formSaved = ref(false)
const trackChanges = ref(false)

useValidationLocale(formRef)

const rules: FormRules = {
  name: [
    { required: true, message: () => t('Name is required'), trigger: 'blur' },
    { min: 1, max: 50, message: () => t('Length should be 1 to 50'), trigger: 'blur' },
  ],
  type: [{ required: true, message: () => t('Type is required'), trigger: 'change' }],
  localPort: [
    {
      validator: (_rule, value, callback) => {
        if (!form.value.pluginType && value == null) {
          callback(new Error(t('Local port is required')))
        } else {
          callback()
        }
      },
      trigger: 'blur',
    },
  ],
  customDomains: [
    {
      validator: (_rule, value, callback) => {
        if (
          ['http', 'https', 'tcpmux'].includes(form.value.type) &&
          (!value || value.length === 0) &&
          !form.value.subdomain
        ) {
          callback(new Error(t('Custom domains or subdomain is required')))
        } else {
          callback()
        }
      },
      trigger: 'blur',
    },
  ],
  healthCheckPath: [
    {
      validator: (_rule, value, callback) => {
        if (form.value.healthCheckType === 'http' && !value) {
          callback(new Error(t('Path is required for HTTP health check')))
        } else {
          callback()
        }
      },
      trigger: 'blur',
    },
  ],
}

const goBack = () => {
  router.back()
}

watch(() => form.value.type, () => {
  if (trackChanges.value) {
    form.value.tunnelID = ''
    form.value.tunnelKey = ''
  }
})

watch(
  () => form.value,
  () => {
    if (trackChanges.value) {
      dirty.value = true
    }
  },
  { deep: true },
)

const leaveDialogVisible = ref(false)
const leaveResolve = ref<((value: boolean) => void) | null>(null)

onBeforeRouteLeave(async () => {
  if (dirty.value && !formSaved.value) {
    leaveDialogVisible.value = true
    return new Promise<boolean>((resolve) => {
      leaveResolve.value = resolve
    })
  }
})

const handleLeaveConfirm = () => {
  leaveDialogVisible.value = false
  leaveResolve.value?.(true)
}

const handleLeaveCancel = () => {
  leaveDialogVisible.value = false
  leaveResolve.value?.(false)
}

const loadProxy = async () => {
  const name = route.params.name as string
  if (!name) return

  trackChanges.value = false
  dirty.value = false
  pageLoading.value = true
  try {
    const res = await getStoreProxy(name)
    form.value = storeProxyToForm(res)
    await nextTick()
  } catch (err: any) {
    ElMessage.error(errorText('Failed to load proxy: {error}', err))
    router.push('/proxies?tab=store')
  } finally {
    pageLoading.value = false
    nextTick(() => {
      trackChanges.value = true
    })
  }
}

const handleSave = async () => {
  if (!formRef.value || pageLoading.value || saving.value) return

  try {
    await formRef.value.validate()
  } catch {
    ElMessage.warning(t('Please fix the form errors'))
    return
  }

  saving.value = true
  try {
    const data = formToStoreProxy(form.value)
    if (isEditing.value) {
      await proxyStore.updateProxy(form.value.name, data)
      ElMessage.success(t('Proxy updated'))
    } else {
      await proxyStore.createProxy(data)
      ElMessage.success(t('Proxy created'))
    }
    form.value.tunnelKey = ''
    formSaved.value = true
    router.push('/proxies?tab=store')
  } catch (err: any) {
    ElMessage.error(errorText('Operation failed: {error}', err))
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  if (isEditing.value) {
    loadProxy()
  } else {
    trackChanges.value = true
  }
})

watch(
  () => route.params.name,
  (name, oldName) => {
    if (name === oldName) return
    if (name) {
      loadProxy()
      return
    }
    trackChanges.value = false
    form.value = createDefaultProxyForm()
    dirty.value = false
    nextTick(() => {
      trackChanges.value = true
    })
  },
)
</script>

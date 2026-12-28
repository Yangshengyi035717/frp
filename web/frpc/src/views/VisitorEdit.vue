<template>
  <div class="form-page visitor-edit-page">
    <router-link to="/visitors" class="breadcrumb-link">
      <el-icon><ArrowLeft /></el-icon>{{ t('Visitors') }}
    </router-link>
    <header class="form-header edit-header">
      <h1 class="page-title">{{ isEditing ? t('Edit Visitor') : t('New Visitor') }}</h1>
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
        :rules="formRules"
        label-position="top"
        @submit.prevent
      >
        <VisitorFormLayout v-model="form" :editing="isEditing" />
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
import ActionButton from '@shared/components/ActionButton.vue'
import ConfirmDialog from '@shared/components/ConfirmDialog.vue'
import VisitorFormLayout from '../components/visitor-form/VisitorFormLayout.vue'
import { useResponsive } from '../composables/useResponsive'
import type { FormInstance, FormRules } from 'element-plus'
import {
  type VisitorFormData,
  createDefaultVisitorForm,
  formToStoreVisitor,
  storeVisitorToForm,
} from '../types'
import { getStoreVisitor } from '../api/frpc'
import { useVisitorStore } from '../stores/visitor'

const { isMobile } = useResponsive()
const route = useRoute()
const router = useRouter()
const visitorStore = useVisitorStore()

const isEditing = computed(() => !!route.params.name)
const pageLoading = ref(false)
const saving = ref(false)
const formRef = ref<FormInstance>()
const form = ref<VisitorFormData>(createDefaultVisitorForm())
const dirty = ref(false)
const formSaved = ref(false)
const trackChanges = ref(false)

useValidationLocale(formRef)

const formRules: FormRules = {
  name: [
    { required: true, message: () => t('Name is required'), trigger: 'blur' },
    { min: 1, max: 50, message: () => t('Length should be 1 to 50'), trigger: 'blur' },
  ],
  type: [{ required: true, message: () => t('Type is required'), trigger: 'change' }],
  serverName: [
    { required: true, message: () => t('Server name is required'), trigger: 'blur' },
  ],
  bindPort: [
    { required: true, message: () => t('Bind port is required'), trigger: 'blur' },
    {
      validator: (_rule, value, callback) => {
        if (value == null) {
          callback(new Error(t('Bind port is required')))
          return
        }
        if (value > 65535) {
          callback(new Error(t('Bind port must be less than or equal to 65535')))
          return
        }
        if (form.value.type === 'sudp') {
          if (value < 1) {
            callback(new Error(t('SUDP bind port must be greater than 0')))
            return
          }
          callback()
          return
        }
        if (value === 0) {
          callback(new Error(t('Bind port cannot be 0')))
          return
        }
        callback()
      },
      trigger: 'blur',
    },
  ],
  pluginDestinationIP: [
    {
      validator: (_rule, value, callback) => {
        if (
          form.value.pluginType === 'virtual_net' &&
          (form.value.type === 'stcp' || form.value.type === 'xtcp') &&
          !value?.trim()
        ) {
          callback(new Error(t('Destination IP is required for virtual_net')))
          return
        }
        callback()
      },
      trigger: 'blur',
    },
  ],
}

const goBack = () => {
  router.back()
}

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

const loadVisitor = async () => {
  const name = route.params.name as string
  if (!name) return

  trackChanges.value = false
  dirty.value = false
  pageLoading.value = true
  try {
    const res = await getStoreVisitor(name)
    form.value = storeVisitorToForm(res)
    await nextTick()
  } catch (err: any) {
    ElMessage.error(errorText('Failed to load visitor: {error}', err))
    router.push('/visitors')
  } finally {
    pageLoading.value = false
    nextTick(() => {
      trackChanges.value = true
    })
  }
}

const handleSave = async () => {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
  } catch {
    ElMessage.warning(t('Please fix the form errors'))
    return
  }

  saving.value = true
  try {
    const data = formToStoreVisitor(form.value)
    if (isEditing.value) {
      await visitorStore.updateVisitor(form.value.name, data)
      ElMessage.success(t('Visitor updated'))
    } else {
      await visitorStore.createVisitor(data)
      ElMessage.success(t('Visitor created'))
    }
    formSaved.value = true
    router.push('/visitors')
  } catch (err: any) {
    ElMessage.error(errorText('Operation failed: {error}', err))
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  if (isEditing.value) {
    loadVisitor()
  } else {
    trackChanges.value = true
  }
})

watch(
  () => route.params.name,
  (name, oldName) => {
    if (name === oldName) return
    if (name) {
      loadVisitor()
      return
    }
    trackChanges.value = false
    form.value = createDefaultVisitorForm()
    dirty.value = false
    nextTick(() => {
      trackChanges.value = true
    })
  },
)
</script>

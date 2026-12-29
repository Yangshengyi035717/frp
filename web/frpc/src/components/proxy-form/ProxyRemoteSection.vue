<template>
  <template v-if="!readonly || form.tunnelID || ['tcp', 'udp'].includes(form.type)">
    <div v-if="readonly" class="field-row two-col">
      <ConfigField v-if="form.tunnelID" label="Tunnel ID" readonly :model-value="form.tunnelID" />
      <ConfigField v-if="['tcp', 'udp'].includes(form.type)" label="Remote Port" readonly
        :model-value="form.remotePort || t(form.tunnelID ? 'Assigned by frps' : 'Automatic')" />
    </div>
    <div v-else class="field-row three-col">
      <el-form-item :label="t('Tunnel ID')" prop="tunnelID"
        :rules="{ required: true, whitespace: true, trigger: 'blur', message: t('Enter the tunnel ID from frps') }">
        <el-input v-model="form.tunnelID" autocomplete="off" :spellcheck="false"
          :placeholder="t('Enter the tunnel ID from frps')" />
      </el-form-item>
      <el-form-item :label="t('Tunnel key')" prop="tunnelKey"
        :rules="{ required: true, whitespace: true, trigger: 'blur', message: t('Enter the tunnel key') }">
        <el-input v-model="form.tunnelKey" type="password" autocomplete="new-password"
          :placeholder="t(editing ? 'Re-enter the tunnel key' : 'Enter the tunnel key')" />
      </el-form-item>
      <el-form-item ref="portField" :label="t(privateService ? 'Private service · visitor required' : form.type === 'tcpmux' ? 'HTTP CONNECT target' : 'Remote address')" prop="remotePort"
        :rules="{ validator: () => !!form.assignedAddress, message: t('Identify the tunnel before saving.') }">
        <div class="port-lookup">
          <output :class="{ resolved: form.assignedAddress }" aria-live="polite">
            {{ form.assignedAddress || t('Assigned by frps') }}
          </output>
          <ActionButton size="small" variant="outline" :loading="loading"
            :disabled="!form.tunnelID.trim() || !form.tunnelKey.trim()" @click="identify">
            {{ t('Identify tunnel') }}
          </ActionButton>
        </div>
        <div v-if="failure" class="port-error" role="alert">{{ t(failure) }}</div>
      </el-form-item>
    </div>
  </template>
  <template v-if="readonly && ['http', 'https', 'tcpmux'].includes(form.type)">
    <div class="field-row two-col">
      <ConfigField label="Custom Domains" type="tags" v-model="form.customDomains"
        prop="customDomains" placeholder="example.com" :readonly="readonly" />
      <ConfigField v-if="form.type !== 'tcpmux'" label="Subdomain" type="text"
        v-model="form.subdomain" placeholder="test" :readonly="readonly" />
      <ConfigField v-if="form.type === 'tcpmux'" label="Multiplexer" type="select"
        v-model="form.multiplexer" :options="[{ label: 'HTTP CONNECT', value: 'httpconnect' }]" :readonly="readonly" />
    </div>
  </template>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import type { FormItemInstance } from 'element-plus'
import ActionButton from '@shared/components/ActionButton.vue'
import { t, type FormText } from '@/i18n-forms'
import { resolveTunnel } from '../../api/frpc'
import { HTTPError } from '../../api/http'
import { PROXY_TYPES, type ProxyFormData } from '../../types'
import ConfigField from '../ConfigField.vue'

const props = withDefaults(defineProps<{
  modelValue: ProxyFormData
  readonly?: boolean
  editing?: boolean
}>(), { readonly: false, editing: false })

const emit = defineEmits<{ 'update:modelValue': [value: ProxyFormData] }>()

const form = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
})
const portField = ref<FormItemInstance>()
const privateService = computed(() => ['stcp', 'sudp', 'xtcp'].includes(form.value.type))
const failure = ref<FormText>()
const loading = ref(false)
let request: AbortController | undefined

function resetLookup() {
  request?.abort()
  loading.value = false
  failure.value = undefined
  form.value.assignedAddress = undefined
  portField.value?.clearValidate()
}

watch([form, () => form.value.tunnelID, () => form.value.tunnelKey],
  resetLookup, { flush: 'sync' })
watch(() => form.value.type, () => { form.value.assignedAddress = undefined }, { flush: 'sync' })
onBeforeUnmount(() => request?.abort())

async function identify() {
  const { type, tunnelID, tunnelKey } = form.value
  resetLookup()
  request = new AbortController()
  const { signal } = request
  loading.value = true
  try {
    const route = await resolveTunnel({
      type: props.editing ? type : undefined, tunnelID: tunnelID.trim(), tunnelKey: tunnelKey.trim(),
    }, signal)
    if (signal.aborted) return
    if (!PROXY_TYPES.includes(route.type) || !route.address || (props.editing && type !== route.type)) {
      throw new Error('Invalid binding')
    }
    const numeric = ['tcp', 'udp'].includes(route.type)
    const privateRoute = ['stcp', 'sudp', 'xtcp'].includes(route.type)
    if (numeric && (!Number.isInteger(route.remotePort) || route.remotePort < 1 || route.remotePort > 65535)) {
      throw new Error('Invalid port')
    }
    if (privateRoute && (!route.serviceName || (props.editing && route.serviceName !== form.value.name))) {
      throw new Error('Invalid service')
    }
    if (!privateRoute && !numeric && (!route.domain || !route.entryPort)) throw new Error('Invalid domain')
    form.value.type = route.type
    form.value.remotePort = 0
    form.value.customDomains = route.domain ? [route.domain] : []
    form.value.locations = route.path ? [route.path] : []
    form.value.subdomain = ''
    form.value.multiplexer = 'httpconnect'
    if (route.serviceName) form.value.name = route.serviceName
    form.value.assignedAddress = route.address
    portField.value?.clearValidate()
  } catch (error) {
    if (signal.aborted) return
    failure.value = error instanceof HTTPError && [400, 403].includes(error.status)
      ? 'Check the tunnel ID, key and proxy type.'
      : 'Could not identify the tunnel. Check the frps connection and version.'
  } finally {
    if (!signal.aborted) loading.value = false
  }
}
</script>

<style scoped lang="scss">
@use '@/assets/css/form-layout';

.port-lookup {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  output {
    flex: 1;
    padding: 8px 10px;
    color: var(--color-text-muted);
    background: var(--color-bg-tertiary);
    border-radius: 6px;
    font-size: 13px;
    line-height: 20px;
    overflow-wrap: anywhere;
  }
  .resolved {
    color: var(--color-success);
    background: var(--color-success-light);
    font: 600 14px/20px var(--font-mono);
  }
}

.port-error {
  color: var(--color-danger);
  font-size: 12px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}
</style>

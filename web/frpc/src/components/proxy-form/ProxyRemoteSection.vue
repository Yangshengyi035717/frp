<template>
  <template v-if="form.type === 'tcp' || form.type === 'udp'">
    <div v-if="readonly" class="field-row two-col">
      <ConfigField v-if="form.tunnelID" label="Tunnel ID" readonly :model-value="form.tunnelID" />
      <ConfigField label="Remote Port" readonly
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
      <el-form-item ref="portField" :label="t('Remote Port')" prop="remotePort"
        :rules="{ validator: () => !!resolvedPort, message: t('Get the port bound to this tunnel before saving.') }">
        <div class="port-lookup">
          <output :class="{ resolved: resolvedPort }" aria-live="polite">
            {{ resolvedPort || t('Assigned by frps') }}
          </output>
          <ActionButton size="small" variant="outline" :loading="loading"
            :disabled="!form.tunnelID.trim() || !form.tunnelKey.trim()" @click="getPort">
            {{ t('Get port') }}
          </ActionButton>
        </div>
        <div v-if="failure" class="port-error" role="alert">{{ t(failure) }}</div>
      </el-form-item>
    </div>
  </template>
  <template v-if="['http', 'https', 'tcpmux'].includes(form.type)">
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
import type { ProxyFormData } from '../../types'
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
const resolvedPort = ref<number>()
const failure = ref<FormText>()
const loading = ref(false)
let request: AbortController | undefined

function resetLookup() {
  request?.abort()
  loading.value = false
  failure.value = undefined
  resolvedPort.value = undefined
  portField.value?.clearValidate()
}

watch([form, () => form.value.type, () => form.value.tunnelID, () => form.value.tunnelKey],
  resetLookup, { flush: 'sync' })
onBeforeUnmount(() => request?.abort())

async function getPort() {
  const { type, tunnelID, tunnelKey } = form.value
  if (type !== 'tcp' && type !== 'udp') return
  resetLookup()
  request = new AbortController()
  const { signal } = request
  loading.value = true
  try {
    const { remotePort } = await resolveTunnel({
      type, tunnelID: tunnelID.trim(), tunnelKey: tunnelKey.trim(),
    }, signal)
    if (signal.aborted) return
    if (!Number.isInteger(remotePort) || remotePort < 1 || remotePort > 65535) {
      throw new Error('Invalid server port')
    }
    resolvedPort.value = remotePort
    portField.value?.clearValidate()
  } catch (error) {
    if (signal.aborted) return
    failure.value = error instanceof HTTPError && [400, 403].includes(error.status)
      ? 'Check the tunnel ID, key and proxy type.'
      : 'Could not get the port. Check the frps connection and version.'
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

<template>
  <template v-if="['tcp', 'udp'].includes(form.type)">
    <div class="field-row two-col">
      <ConfigField v-if="readonly" label="Remote Port" readonly
        :model-value="form.remotePort || t('Automatic')" />
      <template v-else>
        <el-form-item :label="t('Remote Port')">
          <el-radio-group :model-value="automatic ? 'auto' : 'fixed'"
            @update:model-value="form.remotePort = $event === 'auto' ? 0 : undefined">
            <el-radio value="auto">{{ t('Automatic') }}</el-radio>
            <el-radio value="fixed">{{ t('Specify port') }}</el-radio>
          </el-radio-group>
          <div class="port-tip">{{ automatic
            ? t('frps assigns a free port from the allowed range.')
            : t('Use Automatic if frps enables autoAssignPortsOnly.') }}</div>
        </el-form-item>
        <el-form-item v-if="!automatic" :label="t('Port number')" prop="remotePort"
          :rules="{ required: true, type: 'integer', min: 1, max: 65535, trigger: 'blur', message: t('Enter an integer from 1 to 65535.') }">
          <el-input type="number" inputmode="numeric" min="1" max="65535" placeholder="1–65535"
            :model-value="form.remotePort" @update:model-value="form.remotePort = Number($event) || undefined" />
        </el-form-item>
      </template>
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
import { computed } from 'vue'
import { t } from '@/i18n-forms'
import type { ProxyFormData } from '../../types'
import ConfigField from '../ConfigField.vue'

const props = withDefaults(defineProps<{
  modelValue: ProxyFormData
  readonly?: boolean
}>(), { readonly: false })

const emit = defineEmits<{ 'update:modelValue': [value: ProxyFormData] }>()

const form = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
})
// Zero requests automatic allocation; undefined is a blank fixed-port draft.
const automatic = computed(() => form.value.remotePort === 0)
</script>

<style scoped lang="scss">
@use '@/assets/css/form-layout';

.port-tip {
  width: 100%;
  color: var(--color-text-muted);
  font-size: 12px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}
</style>

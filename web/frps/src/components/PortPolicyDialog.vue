<template>
  <BaseDialog
    v-model="open"
    :title="t('Remote port ranges')"
    width="min(540px, calc(100vw - 32px))"
    top="7vh"
    append-to-body
    :close-on-click-modal="false"
    :close-on-press-escape="!saving"
    :show-close="!saving"
  >
    <div class="policy">
      <div class="summary">
        <div>
          <strong>{{ t('In effect') }}</strong>
          <span>{{ t(current.autoAssignPortsOnly ? 'Automatic only' : 'Automatic or manual') }}</span>
        </div>
        <code>{{ current.allowPortsStr || t('Unlimited') }}</code>
        <template v-if="policy?.pendingRestart">
          <div class="pending">
            <strong>{{ t(canApply ? 'File settings (pending)' : 'After restart') }}</strong>
            <span>{{ t(policy.autoAssignPortsOnly ? 'Automatic only' : 'Automatic or manual') }}</span>
          </div>
          <code>{{ policy.allowPortsStr || t('Unlimited') }}</code>
        </template>
      </div>
      <p v-if="loading" role="status">{{ t('Loading…') }}</p>
      <template v-else-if="policy">
        <div>
          <label for="port-ranges">{{ t('Allowed ports') }} (TCP / UDP)</label>
          <textarea
            id="port-ranges" v-model="ranges" rows="2" placeholder="20000-20099, 21000"
            :disabled="saving" :spellcheck="false" :aria-invalid="!!validationError"
            aria-describedby="range-hint" @input="touched = true"
          />
          <p id="range-hint" :class="{ error: validationError }" aria-live="polite">
            {{ validationError || t('Separate ports or ranges with commas. Example: 20000-20099, 21000') }}
          </p>
        </div>
        <div>
          <div class="switch-row">
            <label for="automatic-only">{{ t('Automatic only') }}</label>
            <el-switch id="automatic-only" v-model="automatic" :aria-label="t('Automatic only')" :disabled="saving" />
          </div>
          <p>{{ automatic
            ? t('Clients must set remotePort = 0 or omit it. Fixed port requests will be rejected.')
            : t('Clients can request a fixed port in the range or let frps choose one.') }}</p>
        </div>
        <template v-if="!policy.editable">
          <p>{{ policy.readOnlyReason === 'auth'
            ? t('Set a dashboard password to enable saving.')
            : t('Saving requires a writable, non-templated TOML file.') }}
            {{ t('To configure manually, update these top-level TOML fields and restart frps.') }}</p>
          <pre v-if="parsed.normalized" tabindex="0">allowPorts = [{{ parsed.toml }}]{{ '\n' }}autoAssignPortsOnly = {{ automatic }}</pre>
        </template>
        <p v-else-if="!failure && canApply" class="notice" :class="{ saved: confirmed }" role="status">
          <strong>{{ t(confirmed ? 'Saved and applied.' : 'Changes take effect immediately on save.') }} </strong>
          {{ t('New or reconnecting proxies use the new rules. Existing proxies stay connected.') }}
        </p>
        <p v-else-if="!failure" class="notice" :class="confirmed ? 'saved' : 'restart'" role="status">
          <strong v-if="confirmed">{{ t('Saved.') }} </strong>
          <span v-if="!confirmed || policy.pendingRestart">{{ t('Restart frps manually to apply changes. Saving does not restart it.') }}</span>
        </p>
      </template>
      <p v-if="failure" class="error" role="alert">{{ t(failure) }}</p>
    </div>
    <template #footer>
      <ActionButton size="small" variant="outline" :disabled="saving" @click="open = false">{{ t('Close') }}</ActionButton>
      <ActionButton v-if="reloadNeeded" size="small" @click="load">{{ t('Reload') }}</ActionButton>
      <ActionButton v-else-if="policy?.editable" size="small" :disabled="!canSave" :loading="saving" @click="save">
        {{ t(canApply ? 'Save and apply' : 'Save') }}
      </ActionButton>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import ActionButton from '@shared/components/ActionButton.vue'
import BaseDialog from '@shared/components/BaseDialog.vue'
import { HTTPError } from '../api/http'
import { getPortPolicy, savePortPolicy } from '../api/server'
import { t } from '../i18n'
import type { ActivePortPolicy, PortPolicy, ServerInfoConfig } from '../types/server'
import { parsePortRanges } from '../utils/port-policy'

const props = defineProps<{ active: ServerInfoConfig }>()
const emit = defineEmits<{ syncActive: [policy: ActivePortPolicy] }>()
const open = defineModel<boolean>({ required: true })
const policy = ref<PortPolicy>()
const current = computed(() => ({
  allowPortsStr: policy.value?.activeAllowPortsStr ?? props.active.allowPortsStr,
  autoAssignPortsOnly: policy.value?.activeAutoAssignPortsOnly ?? props.active.autoAssignPortsOnly,
}))
const ranges = ref('')
const automatic = ref(false)
const loading = ref(false)
const saving = ref(false)
const touched = ref(false)
const saved = ref(false)
const failure = ref<Parameters<typeof t>[0]>()
const reloadNeeded = computed(() => !loading.value && (!policy.value || failure.value === conflict))
const parsed = computed(() => parsePortRanges(ranges.value))
const validationError = computed(() => parsed.value.error && (touched.value || ranges.value)
  ? t(parsed.value.error) : '')
const changed = computed(() => parsed.value.normalized !== policy.value?.allowPortsStr || automatic.value !== policy.value?.autoAssignPortsOnly)
const canApply = computed(() => policy.value?.editable && policy.value.hotReload)
const confirmed = computed(() => saved.value && !changed.value)
const canSave = computed(() => policy.value?.editable && parsed.value.normalized && !reloadNeeded.value && !saving.value &&
  (changed.value || (canApply.value && policy.value.pendingRestart)))
const conflict = 'The file changed. Reload it before editing again.'

function applyPolicy(data: PortPolicy) {
  policy.value = data
  ranges.value = data.allowPortsStr
  automatic.value = data.autoAssignPortsOnly
  touched.value = false
  if (data.activeAllowPortsStr !== undefined && data.activeAutoAssignPortsOnly !== undefined) {
    emit('syncActive', { allowPortsStr: data.activeAllowPortsStr, autoAssignPortsOnly: data.activeAutoAssignPortsOnly })
  }
}

let request = 0
async function load() {
  const seq = ++request
  loading.value = true
  saved.value = false
  policy.value = undefined
  failure.value = undefined
  try {
    const data = await getPortPolicy()
    if (seq === request) applyPolicy(data)
  } catch {
    if (seq === request) failure.value = 'Could not load the saved port policy.'
  } finally {
    if (seq === request) loading.value = false
  }
}

async function save() {
  if (!canSave.value || !policy.value || !parsed.value.normalized) return
  const seq = ++request
  saving.value = true
  saved.value = false
  failure.value = undefined
  try {
    const data = await savePortPolicy({
      allowPortsStr: parsed.value.normalized,
      autoAssignPortsOnly: automatic.value,
      revision: policy.value.revision,
    })
    if (seq !== request) return
    applyPolicy(data)
    saved.value = !data.hotReload || !data.pendingRestart
  } catch (error) {
    if (seq !== request) return
    const status = error instanceof HTTPError ? error.status : 0
    if (status === 409) failure.value = conflict
    else if (status === 403) failure.value = 'Saving is not allowed. Check dashboard access and config permissions.'
    else if (status === 400) failure.value = 'frps rejected the port ranges. Check your input.'
    else failure.value = 'Could not save the port policy. Check the file and retry.'
  } finally {
    if (seq === request) saving.value = false
  }
}

watch(open, value => {
  if (value) load()
  else {
    ++request
    saving.value = false
  }
}, { immediate: true })
</script>

<style scoped lang="scss">
.policy {
  @include flex-column;
  gap: 16px;
  color: $color-text-secondary;
  font-size: 13px;
  line-height: 1.55;
  overflow-wrap: anywhere;
  p, pre { margin: 0; }
  label { font-size: 14px; font-weight: 600; color: $color-text-primary; }
  code, textarea, pre { font: 14px/1.55 var(--font-mono); color: $color-text-primary; }
  .summary, pre, .notice { padding: 10px 12px; border-radius: 9px; background: $color-bg-tertiary; }
  pre { white-space: pre-wrap; user-select: all; font-size: 12px; }
  textarea {
    display: block;
    width: 100%;
    margin: 6px 0;
    padding: 9px 12px;
    border: 1px solid $color-border;
    border-radius: 8px;
    background: $color-bg-primary;
    resize: vertical;
    &[aria-invalid="true"] { border-color: $color-danger; }
  }
  .summary > div, .switch-row {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 4px 8px;
  }
  .pending { color: var(--color-warning); margin-top: 10px; }
  .notice { color: $color-text-primary; background: var(--color-primary-light); }
  .restart { color: var(--color-warning); background: var(--color-warning-light); }
  .saved { color: var(--color-success); background: var(--color-success-light); }
  .error { color: $color-danger; }
}
</style>

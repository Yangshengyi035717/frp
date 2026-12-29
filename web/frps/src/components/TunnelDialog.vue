<template>
  <BaseDialog
    v-model="open" :title="t('Tunnels')" width="min(600px, calc(100vw - 32px))" top="7vh" append-to-body
    :close-on-click-modal="false" :close-on-press-escape="!saving && !issued" :show-close="!saving && !issued"
  >
    <TunnelCredentials v-if="issued" :tunnel="issued" />
    <div v-else class="tunnels">
      <p v-if="loading" role="status">{{ t('Loading…') }}</p>
      <template v-else-if="list">
        <div class="summary">
          <div v-if="list.allowPortsStr" class="pool">
            <strong>{{ t('Allowed ports') }}</strong>
            <code>{{ list.allowPortsStr }}</code>
          </div>
          <div v-else class="pool">
            <span>{{ t('Set a port range before creating a tunnel.') }}</span>
            <ActionButton variant="outline" size="small" :disabled="saving" @click="open = false; emit('portRanges')">
              {{ t('Port ranges') }}
            </ActionButton>
          </div>
          <p v-if="list.enabled" class="required"><el-icon aria-hidden="true"><Lock /></el-icon>{{ t('Tunnel credentials required') }}</p>
        </div>
        <p v-if="!list.editable" class="notice">{{ t('Read only. Use the built-in dashboard with a password and start frps with -c.') }}</p>
        <section v-else-if="list.allowPortsStr">
          <div class="issue-row">
            <div>
              <strong id="tunnel-type-label">{{ t('Protocol') }}</strong>
              <div role="group" aria-labelledby="tunnel-type-label" class="protocols">
                <button v-for="type in protocols" :key="type" type="button" :aria-pressed="protocol === type" :disabled="saving" @click="protocol = type">
                  {{ type.toUpperCase() }}
                </button>
              </div>
            </div>
            <div>
              <label for="tunnel-port">{{ t('Port') }}</label>
              <input id="tunnel-port" v-model.trim="port" inputmode="numeric" autocomplete="off" :placeholder="t('Automatic')"
                :aria-invalid="!!validation" aria-describedby="tunnel-hint" :disabled="saving" @keyup.enter="askCreate" />
            </div>
            <ActionButton size="small" class="create" :loading="saving && !revoking" :disabled="!canCreate" @click="askCreate">
              <el-icon aria-hidden="true"><Plus /></el-icon>{{ t('Create tunnel') }}
            </ActionButton>
          </div>
          <p id="tunnel-hint" :class="{ error: validation }" aria-live="polite">
            {{ t(validation || (port ? 'One ID and Key per port.' : 'Automatic assignment skips ports in use by TCP or UDP.')) }}
          </p>
        </section>
        <section>
          <h3>{{ t('Issued tunnels') }} <span>{{ list.tunnels.length }}</span></h3>
          <ul v-if="list.tunnels.length">
            <li v-for="item in list.tunnels" :key="item.id">
              <span class="protocol" :class="item.type">{{ item.type.toUpperCase() }}</span>
              <div>
                <div class="port-status">
                  <strong>{{ item.remotePort }}</strong>
                  <span v-if="item.portConflict" class="conflict">{{ t('Port conflict') }}</span>
                  <span v-else-if="item.active" class="active">{{ t('Tunnel active') }}</span>
                  <span v-else-if="item.allowed && item.active === false" class="idle">{{ t('Waiting for client') }}</span>
                  <span v-if="!item.allowed" class="outside">{{ t('Outside the allowed range') }}</span>
                </div>
                <code>{{ item.id }}</code>
              </div>
              <ActionButton v-if="list.editable" size="small" variant="outline" danger :disabled="saving"
                :loading="saving && revoking?.id === item.id" @click="revoking = item; confirming = true">
                {{ t('Revoke') }}
              </ActionButton>
            </li>
          </ul>
          <p v-else class="empty">{{ t('No tunnels yet') }}</p>
        </section>
      </template>
      <p v-if="error" class="error" role="alert">{{ t(error) }}</p>
    </div>
    <template #footer>
      <ActionButton v-if="issued" size="small" @click="load">{{ t('I saved the Key') }}</ActionButton>
      <template v-else>
        <ActionButton size="small" variant="outline" :disabled="saving" @click="open = false">{{ t('Close') }}</ActionButton>
        <ActionButton size="small" :disabled="saving || loading" :variant="error ? 'primary' : 'outline'" @click="load">
          <el-icon aria-hidden="true"><Refresh /></el-icon>{{ t(error ? 'Reload' : 'Refresh') }}
        </ActionButton>
      </template>
    </template>
  </BaseDialog>
  <ConfirmDialog
    v-model="confirming" :danger="!!revoking" :is-mobile="isMobile"
    :title="revoking ? t('Revoke {protocol} tunnel on port {port}?', { protocol: revoking.type.toUpperCase(), port: revoking.remotePort }) : t('Require tunnel credentials?')"
    :message="revoking
      ? t('This ID and Key will stop working for new registrations and reconnects. Existing connections stay open. Tunnel credentials will still be required.')
      : t('After you create the first tunnel, all new and reconnecting TCP/UDP proxies need an ID and Key, even if you revoke every tunnel. Existing connections stay open.')"
    :confirm-text="t(revoking ? 'Revoke' : 'Enable and create')" @confirm="changeTunnel"
  />
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Lock, Plus, Refresh } from '@element-plus/icons-vue'
import ActionButton from '@shared/components/ActionButton.vue'
import BaseDialog from '@shared/components/BaseDialog.vue'
import ConfirmDialog from '@shared/components/ConfirmDialog.vue'
import TunnelCredentials from './TunnelCredentials.vue'
import { HTTPError } from '../api/http'
import { createTunnel, getTunnels, revokeTunnel } from '../api/server'
import { t } from '../i18n'
import type { ActivePortPolicy, IssuedTunnel, Tunnel, TunnelList } from '../types/server'
import { parsePortRanges } from '../utils/port-policy'
import { useResponsive } from '../composables/useResponsive'

const { isMobile } = useResponsive()
const open = defineModel<boolean>({ required: true })
const emit = defineEmits<{ portRanges: []; syncActive: [policy: ActivePortPolicy] }>()
const protocols = ['tcp', 'udp'] as const
const protocol = ref<Tunnel['type']>('tcp')
const port = ref('')
const unavailablePort = ref<number>()
const list = ref<TunnelList>()
const issued = ref<IssuedTunnel>()
const revoking = ref<Tunnel>()
const confirming = ref(false)
const loading = ref(false)
const saving = ref(false)
const error = ref<Parameters<typeof t>[0]>()
let revision = 0

const pool = computed(() => parsePortRanges(list.value?.allowPortsStr || '').ranges)
const validation = computed(() => {
  if (!port.value) return undefined
  const value = Number(port.value)
  if (!/^\d{1,5}$/.test(port.value) || !pool.value?.some(({ start, end }) => value >= start && value <= end)) {
    return 'Choose an available port in the allowed range.'
  }
  if (list.value?.tunnels.some(item => item.remotePort === value)) return 'This port is already assigned.'
  if (unavailablePort.value === value) return 'This port is unavailable. Choose another or leave it blank.'
  return undefined
})
const canCreate = computed(() => list.value?.editable && list.value.allowPortsStr && !validation.value && !saving.value && !loading.value && !error.value)

async function load() {
  const seq = ++revision
  issued.value = undefined
  revoking.value = undefined
  error.value = undefined
  port.value = ''
  unavailablePort.value = undefined
  loading.value = true
  try {
    const data = await getTunnels()
    if (seq !== revision) return
    list.value = data
    emit('syncActive', { allowPortsStr: data.allowPortsStr, autoAssignPortsOnly: data.autoAssignPortsOnly })
  } catch {
    if (seq !== revision) return
    list.value = undefined
    error.value = 'Could not load tunnels.'
  } finally {
    if (seq === revision) loading.value = false
  }
}

function askCreate() {
  if (!canCreate.value || confirming.value || saving.value) return
  revoking.value = undefined
  if (!list.value?.enabled) confirming.value = true
  else changeTunnel()
}

async function changeTunnel() {
  if (saving.value || !list.value?.editable || (!revoking.value && !canCreate.value)) return
  confirming.value = false
  saving.value = true
  error.value = undefined
  const seq = ++revision
  try {
    if (revoking.value) {
      await revokeTunnel(revoking.value.id)
      if (seq === revision) {
        saving.value = false
        await load()
      }
    } else {
      const result = await createTunnel({ type: protocol.value, remotePort: Number(port.value) })
      if (seq === revision) issued.value = result
    }
  } catch (e) {
    if (seq !== revision) return
    const failure = e instanceof HTTPError ? e : undefined
    const status = failure?.status
    if (status === 403) error.value = 'Tunnel changes are not allowed. Check dashboard access.'
    else if (status === 409 && !revoking.value && failure?.message === 'no available tunnel port') {
      if (port.value) unavailablePort.value = Number(port.value)
      else error.value = 'No free ports in the allowed range. Free a port or expand the range.'
    } else if (status === 400 || status === 409) error.value = 'The port is unavailable or the list has changed. Reload and try again.'
    else error.value = 'Could not update tunnels. Reload the list and check the configuration directory permissions.'
  } finally {
    if (seq === revision) saving.value = false
  }
}

watch(open, value => {
  if (value) {
    protocol.value = 'tcp'
    load()
  } else {
    ++revision
    confirming.value = saving.value = loading.value = false
    issued.value = revoking.value = list.value = undefined
  }
}, { immediate: true })
</script>

<style scoped lang="scss">
.tunnels {
  @include flex-column;
  gap: 18px;
  color: $color-text-secondary;
  font-size: 13px;
  line-height: 1.55;
  overflow-wrap: anywhere;
}
p, ul, h3 { margin: 0; }
strong, label, h3 { font-size: 14px; font-weight: 600; color: $color-text-primary; }
code { font: 13px/1.5 var(--font-mono); user-select: all; }
.summary, .notice { padding: 12px; border-radius: 9px; background: $color-bg-tertiary; }
.pool, .required, .protocols, h3, li { display: flex; align-items: center; gap: 8px; }
.pool { justify-content: space-between; flex-wrap: wrap; }
.pool code { font-size: 14px; }
.required { margin-top: 5px; color: var(--color-success); gap: 4px; }
.notice { background: var(--color-warning-light); color: var(--color-warning); }
.issue-row {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  gap: 12px;
  align-items: end;
}
.protocols, input { height: 36px; margin-top: 6px; border-radius: 8px; }
.protocols {
  background: $color-bg-muted;
  gap: 0;
  padding: 3px;
  button {
    color: $color-text-secondary;
    background: none;
    border: 0;
    border-radius: 6px;
    height: 30px;
    flex: 1;
    min-width: 52px;
    padding-inline: 14px;
    font-weight: 600;
    white-space: nowrap;
    cursor: pointer;
    &[aria-pressed='true'] { background: $color-bg-primary; color: $color-primary; box-shadow: var(--shadow-panel); }
  }
}
input {
  display: block;
  width: 100%;
  padding: 0 10px;
  color: $color-text-primary;
  background: $color-bg-primary;
  border: 1px solid $color-border;
  &[aria-invalid='true'] { border-color: $color-danger; }
}
#tunnel-hint { margin-top: 6px; }
.error { color: $color-danger; }
h3 { padding-bottom: 8px; border-bottom: 1px solid $color-border-light; }
h3 span { font-weight: 500; color: $color-text-muted; }
.empty { padding: 20px 0 8px; color: $color-text-muted; text-align: center; }
ul { padding: 0; max-height: min(300px, 32vh); overflow-y: auto; }
li {
  gap: 12px;
  padding: 10px 0;
  + li { border-top: 1px solid $color-border-lighter; }
  > div { flex: 1; min-width: 0; }
  code { display: block; }
}
.protocol {
  font: 600 12px/1.6 var(--font-mono);
  padding: 3px 7px;
  border-radius: 6px;
  color: $color-primary;
  background: var(--color-primary-light);
  &.udp { color: var(--color-violet); background: var(--color-violet-light); }
}
.port-status {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 2px 10px;
  span { display: inline-flex; align-items: center; gap: 5px; font-size: 12px; }
  span::before { content: ''; width: 6px; height: 6px; border-radius: 50%; background: currentColor; }
  .active { color: var(--color-success); }
  .idle { color: $color-text-secondary; }
  .outside { color: var(--color-warning); }
  .conflict { color: $color-danger; }
}
@media (max-width: 540px) {
  .issue-row { grid-template-columns: auto minmax(0, 1fr); gap: 10px; }
  .protocols button { padding-inline: 9px; }
  .create { grid-column: 1 / -1; }
  li { gap: 8px; }
}
</style>

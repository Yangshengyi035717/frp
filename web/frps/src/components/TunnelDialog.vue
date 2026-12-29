<template>
  <BaseDialog
    v-model="open" :title="t('Tunnels')" width="min(720px, calc(100vw - 32px))" top="7vh" append-to-body
    :close-on-click-modal="false" :close-on-press-escape="!saving && !issued" :show-close="!saving && !issued"
  >
    <TunnelCredentials v-if="issued" :tunnel="issued" :target="target(issued)" />
    <div v-else class="tunnels">
      <p v-if="loading" role="status">{{ t('Loading…') }}</p>
      <template v-else-if="list">
        <div class="summary">
          <div v-if="numeric && list.allowPortsStr" class="pool">
            <strong>{{ t('Allowed ports') }}</strong>
            <code>{{ list.allowPortsStr }}</code>
          </div>
          <div v-else-if="numeric" class="pool">
            <span>{{ t('Set a port range before creating a tunnel.') }}</span>
            <ActionButton variant="outline" size="small" :disabled="saving" @click="open = false; emit('portRanges')">
              {{ t('Port ranges') }}
            </ActionButton>
          </div>
          <div v-else class="pool">
            <strong>{{ t(isDomain ? 'Domain name' : 'Private service') }}</strong>
            <code v-if="entryPort">{{ t('Shared listener · {port}', { port: entryPort }) }}</code>
          </div>
          <p v-if="list.enabled" class="required"><el-icon aria-hidden="true"><Lock /></el-icon>{{ t('Tunnel credentials required') }}</p>
        </div>
        <p v-if="!list.editable" class="notice">{{ t('Read only. Use the built-in dashboard with a password and start frps with -c.') }}</p>
        <section v-else>
          <div class="pool">
            <strong id="tunnel-type-label">{{ t('Protocol') }}</strong>
            <button v-if="list.enabled && !editing" type="button" class="link" :disabled="saving" :aria-expanded="policyOpen" @click="policyOpen = !policyOpen">
              {{ t('Protocol access') }}
            </button>
          </div>
          <template v-if="policyOpen">
            <div class="policy">
              <label v-for="type in protocols" :key="type">
                <input v-model="allowed" type="checkbox" :value="type" :disabled="saving" />{{ type.toUpperCase() }}
              </label>
            </div>
            <div class="pool">
              <span>{{ t('Changes apply to new registrations and reconnects only.') }}</span>
              <ActionButton size="small" :loading="saving" @click="savePolicy">{{ t('Save changes') }}</ActionButton>
            </div>
          </template>
          <template v-else>
            <div role="group" aria-labelledby="tunnel-type-label" class="protocols">
              <button v-for="type in protocols" :key="type" type="button" :aria-pressed="protocol === type" :disabled="saving || !!editing" @click="protocol = type">
                {{ type.toUpperCase() }}
              </button>
            </div>
            <div v-if="!numeric || list.allowPortsStr || editing" class="issue-row">
              <label v-if="numeric" for="tunnel-port">{{ t('Port') }}
                <input id="tunnel-port" v-model.trim="port" inputmode="numeric" autocomplete="off" :placeholder="t('Automatic')"
                  :aria-invalid="!!validation" aria-describedby="tunnel-hint" :disabled="locked" @keyup.enter="askCreate" />
              </label>
              <template v-else-if="isDomain">
                <label>{{ t('Domain name') }}
                  <input id="tunnel-domain" v-model.trim="domain" maxlength="254" placeholder="app.example.com" :disabled="locked" @keyup.enter="askCreate" />
                </label>
                <label v-if="protocol === 'http'">{{ t('HTTP path') }}
                  <input id="tunnel-path" v-model.trim="path" maxlength="256" placeholder="/" :disabled="locked" @keyup.enter="askCreate" />
                </label>
              </template>
              <label v-else>{{ t('Private service') }}
                <input id="tunnel-service" v-model.trim="service" maxlength="64" placeholder="dev-service" :disabled="locked" @keyup.enter="askCreate" />
              </label>
              <ActionButton size="small" class="create" :loading="saving && !revoking" :disabled="!canCreate" @click="askCreate">
                <el-icon v-if="!editing" aria-hidden="true"><Plus /></el-icon>{{ t(editing ? 'Save changes' : 'Create tunnel') }}
              </ActionButton>
            </div>
            <div v-if="editing" class="pool editing">
              <label><input v-model="enabled" type="checkbox" :disabled="saving" />{{ t('Allow registration') }}</label>
              <button class="link" type="button" :disabled="saving" @click="resetForm()">{{ t('Close') }}</button>
            </div>
            <p id="tunnel-hint" :class="{ error: validation || unavailable }" aria-live="polite">
              <template v-if="unavailable">{{ t('This protocol is disabled.') }}</template>
              <template v-else-if="editing?.active">{{ t('Stop the client before changing an active binding.') }}</template>
              <template v-else-if="numeric && list.allowPortsStr">{{ t(validation || (port ? 'One ID and Key per port.' : 'Automatic assignment skips ports in use by TCP or UDP.')) }}</template>
              <template v-else-if="isDomain && !entryPort">{{ t('Enable {field} in frps.toml and restart frps.', { field: listener }) }}</template>
              <template v-else-if="isDomain">{{ t(protocol === 'tcpmux' ? 'Use the frps HTTP CONNECT listener and this domain as the target.' : 'Point the domain to frps. HTTPS requires TLS on the local service.') }}</template>
              <template v-else-if="!numeric">{{ t('Use a unique name (letters, digits, dot, underscore or hyphen). Visitors use this name to connect.') }}</template>
            </p>
          </template>
        </section>
        <section>
          <h3>{{ t('Issued tunnels') }} <span>{{ list.tunnels.length }}</span></h3>
          <ul v-if="list.tunnels.length">
            <li v-for="item in list.tunnels" :key="item.id">
              <span class="protocol" :class="item.type">{{ item.type.toUpperCase() }}</span>
              <div>
                <div class="port-status">
                  <strong>{{ target(item) }}</strong>
                  <span v-if="item.portConflict" class="conflict">{{ t('Port conflict') }}</span>
                  <span v-else-if="item.active" class="active">{{ t('Tunnel active') }}</span>
                  <span v-else-if="item.allowed && item.active === false" class="idle">{{ t('Waiting for client') }}</span>
                  <span v-if="!item.allowed" class="outside">{{ t(item.remotePort && !item.disabled && !list.disabledTypes?.includes(item.type) ? 'Outside the allowed range' : 'Unavailable') }}</span>
                </div>
                <code>{{ item.id }}</code>
              </div>
              <ActionButton v-if="list.editable" size="small" variant="outline" danger :disabled="saving"
                :loading="saving && revoking?.id === item.id" @click="revoking = item; confirming = true">
                {{ t('Revoke') }}
              </ActionButton>
              <button v-if="list.editable" type="button" class="link" :disabled="saving" @click="resetForm(item)">{{ t('Edit binding') }}</button>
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
    :title="revoking ? t('Revoke {protocol} tunnel for {target}?', { protocol: revoking.type.toUpperCase(), target: target(revoking) }) : t('Require tunnel credentials?')"
    :message="revoking
      ? t('This ID and Key will stop working for new registrations and reconnects. Existing connections stay open. Tunnel credentials will still be required.')
      : t('After you create the first tunnel, all new and reconnecting proxies need an ID and Key, even if you revoke every tunnel. Existing connections stay open.')"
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
import { createTunnel, getTunnels, revokeTunnel, updateTunnel, setTunnelPolicy } from '../api/server'
import { t } from '../i18n'
import { tunnelProtocols as protocols, type ActivePortPolicy, type IssuedTunnel, type Tunnel, type TunnelList, type TunnelRequest } from '../types/server'
import { parsePortRanges } from '../utils/port-policy'
import { useResponsive } from '../composables/useResponsive'

const { isMobile } = useResponsive()
const open = defineModel<boolean>({ required: true })
const emit = defineEmits<{ portRanges: []; syncActive: [policy: ActivePortPolicy] }>()
const editing = ref<Tunnel>()
const domain = ref('')
const path = ref('')
const service = ref('')
const enabled = ref(true)
const allowed = ref<Tunnel['type'][]>([])
const policyOpen = ref(false)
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

const locked = computed(() => saving.value || editing.value?.active)
const numeric = computed(() => ['tcp', 'udp'].includes(protocol.value))
const isDomain = computed(() => ['http', 'https', 'tcpmux'].includes(protocol.value))
const listener = computed(() => protocol.value === 'http' ? 'vhostHTTPPort' : protocol.value === 'https' ? 'vhostHTTPSPort' : 'tcpmuxHTTPConnectPort')
const entryPort = computed(() => list.value?.entryPorts?.[protocol.value])
const unavailable = computed(() => list.value?.disabledTypes?.includes(protocol.value))
function target(item: TunnelRequest) {
  if (item.serviceName) return item.serviceName
  if (!item.domain) return ':' + item.remotePort
  const port = list.value?.entryPorts?.[item.type]
  const standard = (item.type === 'http' && port === 80) || (item.type === 'https' && port === 443)
  const prefix = item.type === 'tcpmux' ? '' : item.type + '://'
  return prefix + item.domain + (port && !standard ? ':' + port : '') + (item.path || '')
}
function resetForm(item?: Tunnel) {
  policyOpen.value = false
  editing.value = item
  if (item) protocol.value = item.type
  enabled.value = !item?.disabled
  domain.value = item?.domain || ''
  path.value = item?.path || ''
  service.value = item?.serviceName || ''
  port.value = item?.remotePort ? String(item.remotePort) : ''
  unavailablePort.value = undefined
  error.value = undefined
}
const pool = computed(() => parsePortRanges(list.value?.allowPortsStr || '').ranges)
const validation = computed(() => {
  if (!numeric.value || !port.value || Number(port.value) === editing.value?.remotePort) return undefined
  const value = Number(port.value)
  if (!/^\d{1,5}$/.test(port.value) || !pool.value?.some(({ start, end }) => value >= start && value <= end)) {
    return 'Choose an available port in the allowed range.'
  }
  if (list.value?.tunnels.some(item => item.remotePort === value)) return 'This port is already assigned.'
  if (unavailablePort.value === value) return 'This port is unavailable. Choose another or leave it blank.'
  return undefined
})
const canCreate = computed(() => {
  if (!list.value?.editable || saving.value || loading.value || validation.value || error.value) return false
  if (editing.value && !enabled.value) return true
  if (unavailable.value) return false
  if (numeric.value) return !!list.value.allowPortsStr
  if (isDomain.value) return !!entryPort.value && !!domain.value
  return !!service.value
})

function binding(): TunnelRequest {
  const type = protocol.value
  if (numeric.value) return { type, remotePort: Number(port.value) }
  if (isDomain.value) return { type, domain: domain.value, path: type === 'http' ? path.value || '/' : undefined }
  return { type, serviceName: service.value }
}

async function savePolicy() {
  if (saving.value) return
  saving.value = true
  const seq = ++revision
  try {
    await setTunnelPolicy(protocols.filter(type => !allowed.value.includes(type)))
    if (seq === revision) {
      saving.value = false
      await load()
    }
  } catch {
    if (seq === revision) {
      saving.value = false
      error.value = 'Could not update tunnels. Reload the list and check the configuration directory permissions.'
    }
  }
}

async function load() {
  const seq = ++revision
  issued.value = undefined
  revoking.value = undefined
  error.value = undefined
  resetForm()
  loading.value = true
  try {
    const data = await getTunnels()
    if (seq !== revision) return
    list.value = data
    allowed.value = protocols.filter(p => !data.disabledTypes?.includes(p))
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
    if (revoking.value || editing.value) {
      if (revoking.value) await revokeTunnel(revoking.value.id)
      else if (editing.value) await updateTunnel(editing.value.id, { ...binding(), disabled: !enabled.value })
      if (seq === revision) {
        saving.value = false
        await load()
      }
    } else {
      const result = await createTunnel(binding())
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
    } else if (!numeric.value && (status === 400 || status === 409)) error.value = 'Invalid or duplicate binding. Check the domain, path or service name.'
    else if (status === 400 || status === 409) error.value = 'The port is unavailable or the list has changed. Reload and try again.'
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
  margin-top: 12px;
  grid-auto-flow: column;
  grid-auto-columns: minmax(0, 1fr);
  .create { justify-self: end; }
  gap: 12px;
  align-items: end;
}
.protocols, input:not([type=checkbox]) { height: 36px; margin-top: 6px; border-radius: 8px; }
.link { border: 0; padding: 3px; background: none; color: $color-primary; cursor: pointer; font-size: 13px; }
.policy, .editing { margin: 12px 0; }
.policy { display: grid; grid-template-columns: repeat(4,1fr); gap: 10px; }
input[type=checkbox] { accent-color: $color-primary; margin-right: 6px; }
.protocols {
  display: grid;
  grid-template-columns: repeat(8, 1fr);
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
    padding-inline: 4px;
    font-weight: 600;
    white-space: nowrap;
    cursor: pointer;
    &[aria-pressed='true'] { background: $color-bg-primary; color: $color-primary; box-shadow: var(--shadow-panel); }
  }
}
input:not([type=checkbox]) {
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
@media (max-width: 680px) {
  .protocols { height: auto; grid-template-columns: repeat(4, 1fr); }
  .policy { grid-template-columns: repeat(2, 1fr); }
  .issue-row { grid-auto-flow: row; gap: 10px; .create { justify-self: stretch; } }
  li { flex-wrap: wrap; > div { min-width: 65%; } }
  .protocols button { padding-inline: 9px; }
  .create { grid-column: 1 / -1; }
  li { gap: 8px; }
}
</style>

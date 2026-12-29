<template>
  <button
    type="button"
    class="update-trigger"
    :class="{ available: hasUpdate }"
    :aria-label="hasUpdate ? t('Update available: {version}', { version: status?.latest || '' }) : t('Check for updates')"
    :title="t('Check for updates')"
    aria-haspopup="dialog"
    :aria-expanded="open"
    @click="openDialog"
  >
    <el-icon :class="{ spin: active === 'auto' || active === 'check' }"><Refresh /></el-icon>
    <span v-if="hasUpdate" class="dot" aria-hidden="true"></span>
  </button>

  <BaseDialog
    v-model="open"
    :title="t('Check for updates')"
    width="min(600px, calc(100vw - 32px))"
    top="6vh"
    append-to-body
  >
    <div class="update-content" :aria-busy="busy">
      <div class="update-hero" :class="visual.tone">
        <span class="hero-icon"><el-icon :class="{ spin: visual.tone === 'busy' }"><component :is="visual.icon" /></el-icon></span>
        <div>
          <h3>{{ visual.title }}</h3>
          <p v-if="visual.alert" class="hero-detail" role="alert">{{ visual.detail }}</p>
          <p v-else class="hero-detail">{{ visual.detail }}</p>
        </div>
      </div>

      <div v-if="status" class="versions">
        <div class="version-card">
          <span>{{ t('Installed version') }}</span>
          <strong>{{ status.current }}</strong>
        </div>
        <el-icon class="version-arrow" aria-hidden="true"><Right /></el-icon>
        <div class="version-card latest" :class="{ fresh: status.state === 'available' }">
          <span>{{ t('Latest stable release') }}</span>
          <strong>{{ status.latest || '—' }}</strong>
        </div>
      </div>

      <div v-if="status?.state === 'available'" class="release-card">
        <span class="file-icon"><el-icon><Download /></el-icon></span>
        <div class="release-info">
          <span>{{ t('Update package') }}</span>
          <code>{{ status.file }}</code>
        </div>
        <span v-if="status.size" class="release-size">{{ formatSize(status.size) }}</span>
      </div>

      <p v-if="status?.state === 'pending'" class="update-note pending">
        {{ t('The old executable is kept as {file}.', { file: backupFile }) }}
      </p>
      <div v-else-if="status?.state === 'available' && !status.allowUpdate" class="update-note">
        <strong>{{ t('Program replacement is off') }}</strong>
        <p>{{ t('Back up your files, add this line at the top of {product}.toml and restart {product} to enable upgrades:', { product }) }}</p>
        <code>webServer.allowUpdate = true</code>
      </div>
      <p v-if="downloaded" class="update-note success" role="status">
        {{ t('The archive passed verification and was handed to your browser. The installed program is unchanged.') }}
      </p>
      <p v-if="status && actionError" class="update-note error" role="alert">{{ errorMessage }}</p>

      <div class="auto-row">
        <div class="auto-copy">
          <label for="update-auto">{{ t('Automatic checks') }}</label>
          <p>{{ t('Check GitHub when this page opens and every 12 hours. Tunnel connections are not interrupted.') }}</p>
        </div>
        <el-switch
          id="update-auto"
          :model-value="auto && !blocked"
          :disabled="blocked || busy"
          :aria-label="t('Automatic checks')"
          @update:model-value="setAuto"
        />
      </div>
    </div>
    <template #footer>
      <div class="update-footer">
        <ActionButton size="small" variant="outline" :disabled="busy" @click="open = false">{{ t('Close') }}</ActionButton>
        <ActionButton
          size="small"
          variant="outline"
          :loading="busy && (active === 'auto' || active === 'check')"
          :loading-text="t('Checking…')"
          :disabled="busy || blocked || status?.state === 'pending'"
          @click="manualCheck"
        >
          <el-icon><Refresh /></el-icon>{{ t('Check again') }}
        </ActionButton>
        <ActionButton
          v-if="hasUpdate"
          size="small"
          :variant="status?.allowUpdate ? 'outline' : 'primary'"
          :loading="busy && active === 'download'"
          :loading-text="t('Downloading…')"
          :disabled="busy"
          @click="download"
        >
          <el-icon><Download /></el-icon>{{ t('Download new version') }}
        </ActionButton>
        <ActionButton
          v-if="hasUpdate && status?.allowUpdate"
          size="small"
          :loading="busy && active === 'install'"
          :loading-text="t('Upgrading…')"
          :disabled="busy"
          @click="confirming = true"
        >
          {{ t('Upgrade program') }}
        </ActionButton>
      </div>
    </template>
  </BaseDialog>

  <BaseDialog
    v-model="confirming"
    :title="t('Upgrade to {version}?', { version: status?.latest || '' })"
    width="min(460px, calc(100vw - 32px))"
    top="18vh"
    append-to-body
    :close-on-click-modal="!busy"
    :close-on-press-escape="!busy"
    :show-close="!busy"
  >
    <div class="confirm-copy">
      <p>{{ t('This replaces the running {product} program with the verified release and keeps the old program as {file}. Restart {product} manually to use the new version.', { product, file: backupFile }) }}</p>
    </div>
    <template #footer>
      <div class="update-footer">
        <ActionButton size="small" variant="outline" :disabled="busy" @click="confirming = false">{{ t('Cancel') }}</ActionButton>
        <ActionButton
          size="small"
          danger
          :loading="busy"
          :loading-text="t('Upgrading…')"
          :disabled="busy"
          data-testid="confirm-upgrade"
          @click="install"
        >
          {{ t('Upgrade now') }}
        </ActionButton>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  ArrowUpBold, CircleCheck, Download, Loading, Refresh, Right, WarningFilled,
} from '@element-plus/icons-vue'
import ActionButton from './ActionButton.vue'
import BaseDialog from './BaseDialog.vue'
import { createTranslator } from '../i18n'
import { dashboardFetch } from '../session'

type UpdateState = 'idle' | 'current' | 'ahead' | 'available' | 'failed' | 'pending'
type Action = 'auto' | 'check' | 'download' | 'install' | 'read'
type Payload = { version: string; sha256: string; confirm?: boolean }

interface UpdateStatus {
  product: 'frpc' | 'frps'
  platform: string
  current: string
  latest?: string
  file?: string
  sha256?: string
  size?: number
  state: UpdateState
  allowUpdate: boolean
  error?: string
}

const props = defineProps<{ product: 'frpc' | 'frps' }>()
const preferenceKey = 'frp.update.auto'
const autoInterval = 12 * 60 * 60 * 1000

const messages = {
  'Check for updates': ['检查更新', 'アップデートを確認'],
  'Update available: {version}': ['有可用更新：{version}', 'アップデートがあります：{version}'],
  'Automatic checks': ['自动检查更新', '自動チェック'],
  'Check GitHub when this page opens and every 12 hours. Tunnel connections are not interrupted.': [
    '打开此页面时及之后每 12 小时检查一次 GitHub，不会中断隧道连接。',
    'このページを開いたときと、その後12時間ごとにGitHubを確認します。トンネル接続は中断されません。',
  ],
  Close: ['关闭', '閉じる'],
  'Check again': ['重新检查', '再確認'],
  'Checking…': ['检查中…', '確認中…'],
  'Download new version': ['下载新版', '新しいバージョンをダウンロード'],
  'Downloading…': ['正在下载…', 'ダウンロード中…'],
  'Upgrade program': ['升级程序', 'プログラムをアップグレード'],
  'Upgrading…': ['正在升级…', 'アップグレード中…'],
  'Installed version': ['当前版本', 'インストール済み'],
  'Latest stable release': ['最新正式版', '最新の安定版'],
  'Update package': ['更新包', 'アップデートパッケージ'],
  'Checking for updates…': ['正在检查更新…', 'アップデートを確認中…'],
  'Connecting to GitHub to find the latest stable release.': [
    '正在连接 GitHub 获取最新正式版。',
    'GitHubに接続して最新の安定版を確認しています。',
  ],
  "You're up to date": ['已是最新版本', '最新です'],
  'This is the latest stable release for this platform.': [
    '当前已是此平台的最新正式版。',
    'このプラットフォームの最新安定版です。',
  ],
  "You're running a newer build": ['当前版本高于已发布版本', 'より新しいビルドを使用しています'],
  'The installed version is newer than the latest published stable release.': [
    '已安装的版本比 GitHub 上最新的正式版还新。',
    'インストール済みのバージョンは公開中の最新安定版より新しいです。',
  ],
  'A new version is available': ['发现新版本', '新しいバージョンがあります'],
  'Download the archive or upgrade {product} here. Restart manually after upgrading.': [
    '可单独下载更新包，也可直接升级 {product}。升级后请手动重启。',
    'パッケージのダウンロード、または {product} のアップグレードができます。更新後は手動で再起動してください。',
  ],
  'You can download the verified archive and update {product} manually.': [
    '可下载经过校验的更新包，手动替换 {product} 并重启。',
    '検証済みのパッケージをダウンロードして {product} を手動で更新できます。',
  ],
  'Update pending restart': ['升级完成，等待重启', 'アップグレード完了、再起動待ち'],
  'Restart {product} manually to run version {version}.': [
    '请手动重启 {product}，之后将运行 {version}。',
    '新しいバージョン {version} を有効にするには、{product} を手動で再起動してください。',
  ],
  'Update check failed': ['检查更新失败', 'アップデートの確認に失敗しました'],
  'Updates not checked yet': ['尚未检查更新', 'まだアップデートを確認していません'],
  'Select Check again to look for the latest stable release.': [
    '点击「重新检查」查找最新正式版。',
    '「再確認」をクリックして最新の安定版を探します。',
  ],
  'Update check unavailable': ['更新检查不可用', 'アップデートを確認できません'],
  'Set webServer.password in the configuration and restart this program. Update checks are not available without a dashboard password.': [
    '请在配置中设置 webServer.password 并重启此程序。未设置面板密码时无法检查更新。',
    '設定で webServer.password を設定し、このプログラムを再起動してください。ダッシュボードのパスワードがないと更新を確認できません。',
  ],
  'The old executable is kept as {file}.': [
    '旧程序已保留为 {file}。',
    '以前の実行ファイルは {file} として保存されています。',
  ],
  'Program replacement is off': ['程序升级默认关闭', 'プログラムの置き換えは無効です'],
  'Back up your files, add this line at the top of {product}.toml and restart {product} to enable upgrades:': [
    '如需在面板升级，请先备份文件，在 {product}.toml 开头加入以下配置并重启 {product}：',
    '有効にするには、ファイルをバックアップして {product}.toml の先頭に次の行を追加し、{product} を再起動してください：',
  ],
  'The archive passed verification and was handed to your browser. The installed program is unchanged.': [
    '更新包已通过校验并交给浏览器保存，已安装的程序未被修改。',
    'パッケージは検証され、ブラウザに渡されました。インストール済みのプログラムは変更されていません。',
  ],
  'Upgrade to {version}?': ['升级到 {version}？', '{version} にアップグレードしますか？'],
  'This replaces the running {product} program with the verified release and keeps the old program as {file}. Restart {product} manually to use the new version.': [
    '将用经过校验的更新包替换正在运行的 {product} 程序，旧程序保留为 {file}。请手动重启 {product} 以运行新版本。',
    '{product} の実行ファイルを検証済みのパッケージで置き換え、以前のプログラムを {file} として保存します。新しいバージョンを使うには {product} を手動で再起動してください。',
  ],
  'Upgrade now': ['立即升级', '今すぐアップグレード'],
  'GitHub rate limit reached. Try again later.': [
    '已达到 GitHub 请求频率限制，请稍后再试。',
    'GitHub のリクエスト上限に達しました。しばらくしてから再試行してください。',
  ],
  'No update package is available for this platform.': [
    '最新正式版中没有适用于此平台的更新包。',
    'このプラットフォーム向けの更新パッケージはありません。',
  ],
  'This platform or build does not support automatic updates.': [
    '当前平台或构建不支持此更新方式。',
    'このプラットフォームまたはビルドは自動アップデートに対応していません。',
  ],
  'GitHub returned invalid release information.': [
    'GitHub 返回的版本信息无效。',
    'GitHubから無効なリリース情報が返されました。',
  ],
  'The downloaded archive failed verification. Nothing was saved.': [
    '更新包校验失败，未保存任何文件。',
    'ダウンロードしたパッケージの検証に失敗しました。ファイルは保存されていません。',
  ],
  'Could not reach GitHub. Check the network and try again.': [
    '无法连接 GitHub，请检查网络后重试。',
    'GitHubに接続できません。ネットワークを確認して再試行してください。',
  ],
  'The release information changed. Check again before continuing.': [
    '版本信息已变化，请重新检查后再操作。',
    'リリース情報が更新されました。再確認してから操作してください。',
  ],
  'Program upgrades are disabled in the configuration.': [
    '配置中未允许程序升级。',
    '設定でプログラムのアップグレードが許可されていません。',
  ],
  'The program could not be replaced. Check the operating system, directory permissions and the backup file, then try again.': [
    '无法替换程序，请检查操作系统、目录权限和备份文件后重试。',
    'プログラムを置き換えられませんでした。OS、ディレクトリの権限、バックアップファイルを確認して再試行してください。',
  ],
  'Your session has expired. Sign in again.': [
    '会话已过期，请重新登录。',
    'セッションの有効期限が切れました。再度ログインしてください。',
  ],
  'Another update operation is in progress. Try again shortly.': [
    '已有更新操作正在进行，请稍后重试。',
    '別のアップデート処理が進行中です。しばらくしてから再試行してください。',
  ],
  'Could not read the update response. Try again.': [
    '无法读取更新结果，请重试。',
    'アップデートの応答を読み取れませんでした。再試行してください。',
  ],
  'Could not complete the update request. Try again.': [
    '更新请求未完成，请重试。',
    'アップデート要求を完了できませんでした。再試行してください。',
  ],
} as const
type MessageKey = keyof typeof messages
const t = createTranslator(messages)

const errorKeys = {
  limited: 'GitHub rate limit reached. Try again later.',
  missing: 'No update package is available for this platform.',
  unsupported: 'This platform or build does not support automatic updates.',
  invalid: 'GitHub returned invalid release information.',
  checksum: 'The downloaded archive failed verification. Nothing was saved.',
  network: 'Could not reach GitHub. Check the network and try again.',
  stale: 'The release information changed. Check again before continuing.',
  disabled: 'Program upgrades are disabled in the configuration.',
  install: 'The program could not be replaced. Check the operating system, directory permissions and the backup file, then try again.',
  session: 'Your session has expired. Sign in again.',
  concurrent: 'Another update operation is in progress. Try again shortly.',
  response: 'Could not read the update response. Try again.',
} as const satisfies Record<string, MessageKey>

const open = ref(false)
const confirming = ref(false)
const status = ref<UpdateStatus>()
const active = ref<Action>()
const busy = computed(() => active.value !== undefined)
const actionError = ref('')
const downloaded = ref(false)
const blocked = ref(false)
const auto = ref(readAutoPreference())
let autoTimer: ReturnType<typeof setTimeout> | undefined
let controller: AbortController | undefined
let disposed = false

class RequestError extends Error {
  constructor(readonly code: string) {
    super(code)
  }
}

function readAutoPreference() {
  try {
    return localStorage.getItem(preferenceKey) !== '0'
  } catch {
    return true
  }
}

function isUpdateStatus(value: unknown): value is UpdateStatus {
  if (!value || typeof value !== 'object') return false
  const data = value as Record<string, unknown>
  const optionalString = (field: string) => data[field] === undefined || typeof data[field] === 'string'
  const states: readonly string[] = ['idle', 'current', 'ahead', 'available', 'failed', 'pending']
  if (data.product !== props.product || typeof data.platform !== 'string' || typeof data.current !== 'string' ||
    !data.current || typeof data.state !== 'string' || !states.includes(data.state) || typeof data.allowUpdate !== 'boolean' ||
    !optionalString('latest') || !optionalString('error')) return false
  if (data.state === 'available') {
    if (typeof data.latest !== 'string' || !/^\d+\.\d+\.\d+-ui\.\d+$/.test(data.latest)) return false
    const matchesPlatform = (data.platform === 'windows/amd64' && data.file === 'frp_' + data.latest + '_windows_amd64.zip') ||
      (data.platform === 'linux/amd64' && data.file === props.product + '_' + data.latest + '_linux_amd64.tar.gz')
    return matchesPlatform &&
      typeof data.sha256 === 'string' && /^[a-f0-9]{64}$/.test(data.sha256) &&
      typeof data.size === 'number' && Number.isSafeInteger(data.size) && data.size > 0 && data.size <= 64 * 1024 * 1024
  }
  return true
}

async function readStatus(response: Response): Promise<UpdateStatus | undefined> {
  try {
    const data: unknown = await response.json()
    return isUpdateStatus(data) ? data : undefined
  } catch {
    return undefined
  }
}

function messageKey(code: string): MessageKey {
  return Object.prototype.hasOwnProperty.call(errorKeys, code)
    ? errorKeys[code as keyof typeof errorKeys] : 'Could not complete the update request. Try again.'
}

const errorMessage = computed(() => t(messageKey(actionError.value)))
const hasUpdate = computed(() => status.value?.state === 'available')
const backupFile = computed(() => {
  const suffix = status.value?.platform.startsWith('windows/') ? '.exe' : ''
  return props.product + suffix + '.' + (status.value?.current || '') + '.bak'
})

function formatSize(size: number) {
  if (size < 1024) return size + ' B'
  if (size < 1024 * 1024) return (size / 1024).toFixed(1) + ' KiB'
  return (size / 1024 / 1024).toFixed(1) + ' MiB'
}

const visual = computed<{ icon: typeof Refresh; tone: string; title: string; detail: string; alert: boolean }>(() => {
  if (blocked.value) {
    return {
      icon: WarningFilled, tone: 'danger', title: t('Update check unavailable'), alert: true,
      detail: t('Set webServer.password in the configuration and restart this program. Update checks are not available without a dashboard password.'),
    }
  }
  if (!status.value) {
    if (busy.value) {
      return {
        icon: Loading, tone: 'busy', title: t('Checking for updates…'), detail: t('Connecting to GitHub to find the latest stable release.'), alert: false,
      }
    }
    return {
      icon: WarningFilled, tone: 'danger', title: t('Update check failed'), detail: errorMessage.value, alert: true,
    }
  }
  const current = status.value
  switch (current.state) {
    case 'available':
      return {
        icon: ArrowUpBold, tone: 'available', title: t('A new version is available'), alert: false,
        detail: current.allowUpdate
          ? t('Download the archive or upgrade {product} here. Restart manually after upgrading.', { product: props.product })
          : t('You can download the verified archive and update {product} manually.', { product: props.product }),
      }
    case 'current':
      return {
        icon: CircleCheck, tone: 'success', title: t("You're up to date"), alert: false,
        detail: t('This is the latest stable release for this platform.'),
      }
    case 'ahead':
      return {
        icon: CircleCheck, tone: 'success', title: t("You're running a newer build"), alert: false,
        detail: t('The installed version is newer than the latest published stable release.'),
      }
    case 'pending':
      return {
        icon: CircleCheck, tone: 'pending', title: t('Update pending restart'), alert: false,
        detail: t('Restart {product} manually to run version {version}.', { product: props.product, version: current.latest || '' }),
      }
    case 'failed':
      return {
        icon: WarningFilled, tone: 'danger', title: t('Update check failed'), alert: true,
        detail: t(messageKey(current.error || '')),
      }
    default:
      if (busy.value) {
        return {
          icon: Loading, tone: 'busy', title: t('Checking for updates…'), detail: t('Connecting to GitHub to find the latest stable release.'), alert: false,
        }
      }
      return {
        icon: Refresh, tone: 'idle', title: t('Updates not checked yet'), alert: false,
        detail: t('Select Check again to look for the latest stable release.'),
      }
  }
})

async function send(action: Action, selection?: Payload) {
  if (busy.value || disposed || blocked.value || status.value?.state === 'pending') return
  const current = new AbortController()
  controller = current
  active.value = action
  actionError.value = ''
  downloaded.value = false
  try {
    const options: RequestInit = { signal: current.signal }
    if (action !== 'read') {
      options.method = 'POST'
      options.headers = { 'Content-Type': 'application/json' }
      options.body = JSON.stringify({ action, ...selection })
    }
    const response = await dashboardFetch('/api/update', options)
    if (action === 'download' && response.ok) {
      await saveArchive(response)
      return
    }
    const data = await readStatus(response)
    if (disposed) return
    if (data) status.value = data
    if (response.ok) {
      if (!data) throw new RequestError('response')
    } else if (response.status === 403 && !data) {
      status.value = undefined
      blocked.value = true
    } else if (response.status === 401) {
      actionError.value = 'session'
    } else if (response.status === 409 && !data) {
      actionError.value = 'concurrent'
    } else {
      actionError.value = data?.error || 'response'
    }
  } catch (error) {
    if (disposed) return
    actionError.value = error instanceof RequestError ? error.code : 'network'
  } finally {
    active.value = undefined
    controller = undefined
    if (blocked.value || status.value?.state === 'pending') clearTimeout(autoTimer)
  }
}

async function digestMatches(data: ArrayBuffer, expected: string) {
  const subtle = globalThis.crypto?.subtle
  // Web Crypto is unavailable on plain HTTP dashboards. The server has already
  // verified the package; HTTPS adds an independent browser-side check.
  if (!subtle) return true
  try {
    const digest = new Uint8Array(await subtle.digest('SHA-256', data))
    return Array.from(digest, byte => byte.toString(16).padStart(2, '0')).join('') === expected
  } catch {
    return false
  }
}

async function saveArchive(response: Response) {
  const current = status.value
  if (!current || current.state !== 'available' || !current.file || !current.sha256 || !current.size) {
    throw new RequestError('stale')
  }
  if (response.headers.get('Content-Type')?.split(';')[0].trim().toLowerCase() !== 'application/octet-stream') {
    throw new RequestError('response')
  }
  const data = await response.arrayBuffer()
  if (data.byteLength !== current.size || !(await digestMatches(data, current.sha256))) {
    throw new RequestError('checksum')
  }
  if (disposed) return
  const blob = new Blob([data], { type: 'application/octet-stream' })
  const link = document.createElement('a')
  const href = URL.createObjectURL(blob)
  try {
    link.href = href
    link.download = current.file
    link.style.display = 'none'
    document.body.appendChild(link)
    link.click()
  } finally {
    link.remove()
    URL.revokeObjectURL(href)
  }
  downloaded.value = true
}

async function runAuto() {
  clearTimeout(autoTimer)
  // Never change the selected version while the user is confirming an upgrade.
  if (auto.value && !confirming.value) await send('auto')
  if (auto.value && !blocked.value && !disposed && status.value?.state !== 'pending') {
    autoTimer = setTimeout(runAuto, autoInterval)
  }
}

async function setAuto(enabled: boolean) {
  if (blocked.value || busy.value) return
  auto.value = enabled
  try {
    localStorage.setItem(preferenceKey, enabled ? '1' : '0')
  } catch {
    // The switch still applies while this page stays open.
  }
  await runAuto()
}

function openDialog() {
  open.value = true
  manualCheck()
}

function manualCheck() {
  void send('check')
}

function download() {
  if (!hasUpdate.value || !status.value?.latest || !status.value.sha256) return
  void send('download', { version: status.value.latest, sha256: status.value.sha256 })
}

function install() {
  if (!confirming.value || !hasUpdate.value || !status.value?.allowUpdate || busy.value || !status.value.latest || !status.value.sha256) return
  confirming.value = false
  void send('install', { version: status.value.latest, sha256: status.value.sha256, confirm: true })
}

onMounted(async () => {
  if (auto.value) await runAuto()
  else await send('read')
})

onBeforeUnmount(() => {
  disposed = true
  clearTimeout(autoTimer)
  controller?.abort()
})
</script>

<style scoped lang="scss">
.update-trigger {
  @include flex-center;
  position: relative;
  flex: none;
  width: 36px;
  height: 36px;
  padding: 0;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: $color-text-secondary;
  font-size: 19px;
  cursor: pointer;
  transition: color $transition-fast, background $transition-fast;

  &:hover, &.available { color: $color-primary; }
  &:hover { background: $color-bg-hover; }
  .spin { animation: update-spin 0.8s linear infinite; }
  .dot {
    position: absolute;
    top: 6px;
    right: 6px;
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: #ee6a5f;
    box-shadow: 0 0 0 2px $color-bg-primary;
  }
}

@keyframes update-spin {
  to { transform: rotate(360deg); }
}

.update-content {
  @include flex-column;
  gap: 14px;
  color: $color-text-secondary;
  font-size: 13px;
  line-height: 1.6;
  overflow-wrap: anywhere;
  p, h3 { margin: 0; }
}

.update-hero {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 15px 16px;
  border: 1px solid $color-border-light;
  border-radius: 13px;
  background: $color-bg-tertiary;
  color: $color-text-secondary;

  .hero-icon {
    @include flex-center;
    flex: none;
    width: 40px;
    height: 40px;
    border-radius: 12px;
    background: $color-bg-muted;
    color: $color-text-secondary;
    font-size: 22px;
  }
  h3 {
    margin-top: 1px;
    color: $color-text-primary;
    font-size: 16px;
    font-weight: 650;
    line-height: 1.45;
  }
  .hero-detail { margin-top: 2px; font-size: 13px; }
  .spin { animation: update-spin 0.8s linear infinite; }

  &.available {
    border-color: color-mix(in srgb, $color-primary 23%, $color-border-light);
    background: color-mix(in srgb, var(--color-primary-light) 65%, $color-bg-primary);
    .hero-icon { background: $color-bg-primary; color: $color-primary; }
    h3 { color: $color-primary; }
  }
  &.success {
    border-color: color-mix(in srgb, var(--color-success) 20%, $color-border-light);
    background: color-mix(in srgb, var(--color-success-light) 75%, $color-bg-primary);
    .hero-icon { background: $color-bg-primary; color: var(--color-success); }
    h3 { color: var(--color-success); }
  }
  &.pending {
    border-color: color-mix(in srgb, var(--color-warning) 20%, $color-border-light);
    background: color-mix(in srgb, var(--color-warning-light) 80%, $color-bg-primary);
    .hero-icon { background: $color-bg-primary; color: var(--color-warning); }
    h3 { color: var(--color-warning); }
  }
  &.danger {
    border-color: color-mix(in srgb, $color-danger 20%, $color-border-light);
    background: color-mix(in srgb, $color-danger-light 75%, $color-bg-primary);
    .hero-icon { background: $color-bg-primary; color: $color-danger; }
    h3 { color: $color-danger; }
  }
  &.busy {
    .hero-icon { background: var(--color-primary-light); color: $color-primary; }
    h3 { color: $color-text-primary; }
  }
}

.versions {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 18px minmax(0, 1fr);
  align-items: center;
  gap: 8px;
}

.version-card {
  min-width: 0;
  padding: 10px 12px;
  border: 1px solid $color-border-light;
  border-radius: 11px;
  background: $color-bg-primary;
  span { display: block; font-size: 12px; color: $color-text-muted; }
  strong {
    display: block;
    margin-top: 3px;
    color: $color-text-primary;
    font: 600 15px/1.45 var(--font-mono);
    letter-spacing: -0.02em;
  }
  &.fresh {
    border-color: color-mix(in srgb, $color-primary 36%, $color-border-light);
    background: color-mix(in srgb, var(--color-primary-light) 38%, $color-bg-primary);
    strong { color: $color-primary; }
  }
}
.version-arrow { justify-self: center; color: $color-text-light; font-size: 16px; }

.release-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border: 1px solid $color-border-light;
  border-radius: 11px;
  background: $color-bg-tertiary;
  .file-icon {
    @include flex-center;
    flex: none;
    width: 36px;
    height: 36px;
    border-radius: 10px;
    background: var(--color-primary-light);
    color: $color-primary;
    font-size: 18px;
  }
  .release-info { flex: 1; min-width: 0; }
  .release-info > span { display: block; font-size: 12px; color: $color-text-muted; }
  code {
    display: block;
    color: $color-text-primary;
    font: 12.5px/1.6 var(--font-mono);
    word-break: break-word;
    user-select: all;
  }
  .release-size {
    flex: none;
    padding: 2px 7px;
    border-radius: 6px;
    background: $color-bg-muted;
    color: $color-text-secondary;
    font-size: 12px;
    white-space: nowrap;
  }
}

.update-note {
  padding: 11px 12px;
  border: 1px solid $color-border-light;
  border-radius: 10px;
  background: $color-bg-tertiary;
  font-size: 13px;
  strong { display: block; margin-bottom: 3px; color: $color-text-primary; font-size: 14px; }
  p { margin: 0; }
  code {
    display: inline-block;
    max-width: 100%;
    margin: 7px 0 5px;
    padding: 4px 9px;
    border: 1px solid $color-border-light;
    border-radius: 6px;
    background: $color-bg-primary;
    color: $color-text-primary;
    font: 12px/1.6 var(--font-mono);
    user-select: all;
  }
  &.success { border-color: transparent; background: var(--color-success-light); color: var(--color-success); }
  &.pending { border-color: transparent; background: var(--color-warning-light); color: var(--color-warning); }
  &.error { border-color: transparent; background: $color-danger-light; color: $color-danger; }
}

.auto-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-top: 2px;
  padding-top: 13px;
  border-top: 1px solid $color-border-lighter;
  .auto-copy { min-width: 0; }
  label { display: block; color: $color-text-primary; font-size: 13px; font-weight: 600; cursor: pointer; }
  p { margin-top: 2px; color: $color-text-muted; font-size: 12px; line-height: 1.55; }
  .el-switch { flex: none; }
}

.update-footer {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 8px;
  width: 100%;
  :deep(.action-button) { gap: 5px; }
  :deep(.el-icon) { font-size: 14px; }
}
.confirm-copy p { margin: 0; color: $color-text-secondary; font-size: 14px; line-height: 1.7; overflow-wrap: anywhere; }

@media (max-width: 479px) {
  .versions { grid-template-columns: minmax(0, 1fr); gap: 6px; }
  .version-arrow { transform: rotate(90deg); font-size: 14px; }
  .version-card strong { font-size: 14px; }
  .update-footer :deep(.action-button) { flex: 1 1 auto; }
}

@include mobile {
  .update-trigger { width: 32px; }
  .update-hero { padding: 13px; gap: 10px; }
  .update-hero .hero-icon { width: 36px; height: 36px; border-radius: 10px; font-size: 20px; }
  .release-card { gap: 9px; padding: 10px; }
}

@media (max-width: 359px) {
  .update-trigger { width: 30px; font-size: 17px; }
}
</style>

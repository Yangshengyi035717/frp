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
    <el-icon :class="{ spin: active === 'auto' || active === 'check' || (inProgress && !actionError) }"><Refresh /></el-icon>
    <span v-if="hasUpdate" class="dot" aria-hidden="true"></span>
  </button>

  <BaseDialog
    v-model="open"
    :title="t('Check for updates')"
    width="min(600px, calc(100vw - 32px))"
    top="6vh"
    append-to-body
  >
    <div class="update-content">
      <div class="update-hero" :class="visual.tone" aria-live="polite">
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
        <div class="version-card latest" :class="{ fresh: hasUpdate }">
          <span>{{ t('Latest stable release') }}</span>
          <strong>{{ status.latest || '—' }}</strong>
        </div>
      </div>

      <div v-if="status && hasUpdate" class="release-card">
        <span class="file-icon"><el-icon><FolderOpened v-if="status.archivePath" /><Download v-else /></el-icon></span>
        <div class="release-info">
          <span>{{ status.archivePath ? t('Saved on the {product} host', { product }) : t('Update package') }}</span>
          <code>{{ status.archivePath || status.file }}</code>
        </div>
        <span v-if="status.state !== 'downloading' && status.size" class="release-size">{{ formatSize(status.size) }}</span>
        <div v-if="status.state === 'downloading' && status.size" class="transfer">
          <span>{{ formatSize(status.received ?? 0) }} / {{ formatSize(status.size) }}</span>
          <strong>{{ Math.floor((status.received ?? 0) * 100 / status.size) }}%</strong>
          <progress :aria-label="t('Download progress')" :value="status.received ?? 0" :max="status.size" />
          <div v-if="transferStats" class="transfer-stats">
            <span>{{ transferStats.rate }}</span>
            <span>{{ transferStats.estimate }}</span>
          </div>
        </div>
      </div>

      <div v-if="status?.state === 'available' && !status.allowUpdate" class="update-note">
        <strong>{{ t('Dashboard updates are disabled') }}</strong>
        <p>{{ t('Back up your files, add this line at the top of {product}.toml and restart {product} to enable upgrades:', { product }) }}</p>
        <code>webServer.allowUpdate = true</code>
      </div>

      <div class="auto-row">
        <div class="auto-copy">
          <label for="update-auto">{{ t('Automatic checks') }}</label>
          <p>{{ t('Check GitHub when this page opens and every 12 hours. Tunnel connections are not interrupted.') }}</p>
        </div>
        <el-switch
          id="update-auto"
          :model-value="auto && !blocked"
          :disabled="blocked || busy || inProgress"
          :aria-label="t('Automatic checks')"
          @update:model-value="setAuto"
        />
      </div>
    </div>
    <template #footer>
      <div class="update-footer">
        <ActionButton size="small" variant="outline" @click="open = false">
          {{ status?.state === 'downloading' && !actionError && !cancelling ? t('Continue in background') : t('Close') }}
        </ActionButton>
        <ActionButton
          v-if="status?.state === 'downloading' && status.allowUpdate && status.downloadId && !actionError"
          size="small"
          variant="outline"
          danger
          data-testid="cancel-download"
          :loading="cancelling"
          :loading-text="t('Cancelling…')"
          @click="cancelDownload"
        >
          {{ t('Cancel download') }}
        </ActionButton>
        <ActionButton
          v-if="!inProgress || actionError"
          size="small"
          variant="outline"
          :loading="busy && (active === 'auto' || active === 'check')"
          :loading-text="t('Checking…')"
          :disabled="busy || blocked"
          @click="manualCheck"
        >
          <el-icon><Refresh /></el-icon>{{ inProgress ? t('Refresh status') : t('Check again') }}
        </ActionButton>
        <ActionButton
          v-if="status?.state === 'available' && status.allowUpdate && actionError !== 'rollback'"
          size="small"
          data-testid="download-update"
          :loading="active === 'download'"
          :loading-text="t('Downloading…')"
          :disabled="busy"
          @click="download"
        >
          <el-icon><Download /></el-icon>{{ product === 'frps' ? t('Download to server') : t('Download to client') }}
        </ActionButton>
        <ActionButton
          v-if="status?.state === 'ready' && status.allowUpdate && actionError !== 'rollback'"
          size="small"
          data-testid="restart-update"
          :loading="active === 'restart'"
          :loading-text="t('Preparing update…')"
          :disabled="busy"
          @click="confirming = true"
        >
          <el-icon><Refresh /></el-icon>{{ t('Restart and update') }}
        </ActionButton>
      </div>
    </template>
  </BaseDialog>

  <BaseDialog
    v-model="confirming"
    :title="t('Restart {product} and update to {version}?', { product, version: status?.latest || '' })"
    width="min(460px, calc(100vw - 32px))"
    top="18vh"
    append-to-body
    :close-on-click-modal="!busy"
    :close-on-press-escape="!busy"
    :show-close="!busy"
  >
    <div class="confirm-copy">
      <p>{{ t('The current program will be backed up as {file} before {product} is replaced and restarted.', { product, file: backupFile }) }}</p>
      <p>{{ t('Tunnels will disconnect briefly. Sign in again after the restart to check the running version.') }}</p>
    </div>
    <template #footer>
      <div class="update-footer">
        <ActionButton size="small" variant="outline" :disabled="busy" @click="confirming = false">{{ t('Cancel') }}</ActionButton>
        <ActionButton
          size="small"
          danger
          :loading="busy"
          :loading-text="t('Preparing update…')"
          :disabled="busy"
          data-testid="confirm-upgrade"
          @click="restart"
        >
          {{ t('Restart and update') }}
        </ActionButton>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  ArrowUpBold, CircleCheck, Download, FolderOpened, Loading, Refresh, Right, WarningFilled,
} from '@element-plus/icons-vue'
import ActionButton from './ActionButton.vue'
import BaseDialog from './BaseDialog.vue'
import { createTranslator } from '../i18n'
import { dashboardFetch } from '../session'

const releaseStates = ['available', 'downloading', 'ready', 'restarting'] as const
const states = ['idle', 'current', 'ahead', 'failed', ...releaseStates] as const
type UpdateState = typeof states[number]
type Action = 'auto' | 'check' | 'download' | 'cancel' | 'restart' | 'read'
type Payload = { version: string; sha256: string; downloadId?: string; confirm?: boolean }

interface UpdateStatus {
  product: 'frpc' | 'frps'
  platform: string
  current: string
  latest?: string
  file?: string
  sha256?: string
  size?: number
  received?: number
  speed?: number
  downloadId?: string
  cancelling?: boolean
  archivePath?: string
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
  'Download to server': ['下载到服务器', 'サーバーにダウンロード'],
  'Download to client': ['下载到客户端', 'クライアントにダウンロード'],
  'Downloading…': ['正在下载…', 'ダウンロード中…'],
  'Download progress': ['下载进度', 'ダウンロードの進捗'],
  'About {seconds}s left': ['预计还需 {seconds} 秒', '残り約 {seconds} 秒'],
  'About {minutes}m {seconds}s left': ['预计还需 {minutes} 分 {seconds} 秒', '残り約 {minutes} 分 {seconds} 秒'],
  'Cancel download': ['取消下载', 'ダウンロードをキャンセル'],
  'Cancelling…': ['正在取消…', 'キャンセル中…'],
  'Cancelling download…': ['正在取消下载…', 'ダウンロードをキャンセルしています…'],
  'Waiting for {product} to confirm. Tunnels stay connected.': [
    '正在等待 {product} 确认，隧道连接不会中断。',
    '{product} からの応答を待っています。トンネル接続は維持されます。',
  ],
  'Download cancelled': ['下载已取消', 'ダウンロードをキャンセルしました'],
  'Continue in background': ['后台继续下载', 'バックグラウンドで続行'],
  'Refresh status': ['刷新状态', '状態を再確認'],
  'Restart and update': ['重启并更新', '再起動して更新'],
  'Preparing update…': ['正在准备更新…', '更新を準備中…'],
  'Saved on the {product} host': ['保存位置（{product} 所在主机）', '保存先（{product} の実行ホスト）'],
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
  '{product} will save the verified package in its program directory. Tunnels stay connected until you restart.': [
    '{product} 会将校验通过的更新包保存到程序目录。确认重启前不会中断隧道。',
    '{product} が検証済みパッケージをプログラムディレクトリに保存します。再起動するまでトンネル接続は維持されます。',
  ],
  'Enable dashboard updates to download and restart {product} here.': [
    '启用面板更新后，即可在这里下载新版并重启 {product}。',
    'ダッシュボード更新を有効にすると、ここから新版をダウンロードして {product} を再起動できます。',
  ],
  '{product} is downloading the update': ['{product} 正在下载更新包', '{product} がパッケージをダウンロード中です'],
  'Closing this dialog will not interrupt the download or restart {product}.': [
    '关闭弹窗不会中断下载，也不会自动重启 {product}。',
    'この画面を閉じてもダウンロードは続き、{product} が自動的に再起動することはありません。',
  ],
  'Verifying and saving the package…': ['正在校验并保存更新包…', 'パッケージを検証して保存しています…'],
  'Package verified and saved': ['更新包已校验并保存', 'パッケージの検証と保存が完了しました'],
  'Saved package retained': ['已保留下载好的更新包', '保存済みのパッケージを保持しています'],
  'Before restarting, {product} must reach GitHub and verify this release again.': [
    '重启前，{product} 仍需连接 GitHub 并重新核对版本。',
    '再起動前に {product} が GitHub に接続してリリースを再確認する必要があります。',
  ],
  'SHA-256 verified. Restart {product} when you are ready to apply the update.': [
    'SHA-256 校验通过。请在方便时重启 {product} 以应用更新。',
    'SHA-256 を確認しました。都合の良いときに {product} を再起動して更新を適用してください。',
  ],
  'Waiting for {product} to restart…': ['正在等待 {product} 重启…', '{product} の再起動を待っています…'],
  'The dashboard may be unavailable briefly. Sign in again to verify the running version.': [
    '面板可能会短暂离线。请重新登录，核对当前运行版本。',
    'ダッシュボードが一時的に利用できなくなります。再度ログインして実行中のバージョンを確認してください。',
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
  'Dashboard updates are disabled': ['面板更新未启用', 'ダッシュボード更新は無効です'],
  'Back up your files, add this line at the top of {product}.toml and restart {product} to enable upgrades:': [
    '如需在面板升级，请先备份文件，在 {product}.toml 开头加入以下配置并重启 {product}：',
    '有効にするには、ファイルをバックアップして {product}.toml の先頭に次の行を追加し、{product} を再起動してください：',
  ],
  'Restart {product} and update to {version}?': [
    '重启 {product} 并更新到 {version}？',
    '{product} を再起動して {version} に更新しますか？',
  ],
  'The current program will be backed up as {file} before {product} is replaced and restarted.': [
    '当前程序将备份为 {file}，随后替换并重启 {product}。',
    '現在のプログラムを {file} としてバックアップし、{product} を置き換えて再起動します。',
  ],
  'Tunnels will disconnect briefly. Sign in again after the restart to check the running version.': [
    '隧道连接将短暂中断。重启后请重新登录面板，核对当前运行版本。',
    'トンネル接続が一時的に切断されます。再起動後に再度ログインして実行中のバージョンを確認してください。',
  ],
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
  'Package verification failed. Check the release and download it again.': [
    '更新包校验失败，请重新检查版本并下载。',
    'パッケージの検証に失敗しました。バージョンを確認して再度ダウンロードしてください。',
  ],
  'Could not save the package. Check free space, write access and conflicting files with the same name.': [
    '无法保存更新包。请检查磁盘空间、程序目录写入权限，以及是否存在同名但内容不同的文件。',
    'パッケージを保存できません。空き容量、書き込み権限、同名ファイルの競合を確認してください。',
  ],
  'The configuration check failed. Review the configuration and service logs before restarting.': [
    '配置检查失败，请核对配置文件和服务日志后再重启。',
    '設定の確認に失敗しました。再起動前に設定ファイルとサービスログを確認してください。',
  ],
  'Update status unavailable': ['暂时无法确认更新状态', '更新状態を確認できません'],
  'Update failed': ['更新失败', '更新に失敗しました'],
  'Manual recovery required': ['需要手动检查程序文件', '手動での復旧が必要です'],
  'The service did not restart with the selected version. The previous version is still running. Check the service logs.': [
    '新版未能启动，旧版仍在运行。请检查服务日志。',
    '新しいバージョンを起動できませんでした。以前のバージョンが実行中です。サービスログを確認してください。',
  ],
  'The old process is still running, but the original file could not be restored safely. Check the program and its backup before restarting.': [
    '旧进程仍在运行，但无法安全恢复原文件。请在重启前检查程序文件和备份。',
    '以前のプロセスは実行中ですが、元のファイルを安全に復元できませんでした。再起動前にプログラムとバックアップを確認してください。',
  ],
  'The operation timed out. Refresh the status or check the service logs before trying again.': [
    '等待更新结果超时，请先刷新状态或检查服务日志，再决定是否重试。',
    '確認がタイムアウトしました。再試行の前に状態を更新するか、サービスログを確認してください。',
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
  checksum: 'Package verification failed. Check the release and download it again.',
  save: 'Could not save the package. Check free space, write access and conflicting files with the same name.',
  config: 'The configuration check failed. Review the configuration and service logs before restarting.',
  restart: 'The service did not restart with the selected version. The previous version is still running. Check the service logs.',
  rollback: 'The old process is still running, but the original file could not be restored safely. Check the program and its backup before restarting.',
  timeout: 'The operation timed out. Refresh the status or check the service logs before trying again.',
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
const inProgress = computed(() => status.value?.state === 'downloading' || status.value?.state === 'restarting')
const cancelling = computed(() => active.value === 'cancel' || status.value?.cancelling === true)
const cancelled = ref(false)
const actionError = ref('')
const blocked = ref(false)
const auto = ref(readAutoPreference())
let autoTimer: ReturnType<typeof setTimeout> | undefined
let pollTimer: ReturnType<typeof setTimeout> | undefined
let pollUntil = 0
let controller: AbortController | undefined
let disposed = false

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
  if (data.product !== props.product || typeof data.platform !== 'string' || typeof data.current !== 'string' ||
    !data.current || !states.some(state => state === data.state) || typeof data.allowUpdate !== 'boolean' ||
    !optionalString('latest') || !optionalString('error') || !optionalString('archivePath') || !optionalString('downloadId') ||
    (data.cancelling !== undefined && typeof data.cancelling !== 'boolean')) return false
  if (releaseStates.some(state => state === data.state)) {
    if (typeof data.latest !== 'string' || !/^\d+\.\d+\.\d+-ui\.\d+$/.test(data.latest)) return false
    if (data.state !== 'available' && !data.allowUpdate) return false
    if (data.state === 'ready' && !data.archivePath) return false
    const matchesPlatform = (data.platform === 'windows/amd64' && data.file === 'frp_' + data.latest + '_windows_amd64.zip') ||
      (data.platform === 'linux/amd64' && data.file === props.product + '_' + data.latest + '_linux_amd64.tar.gz')
    return matchesPlatform &&
      typeof data.sha256 === 'string' && /^[a-f0-9]{64}$/.test(data.sha256) &&
      typeof data.size === 'number' && Number.isSafeInteger(data.size) && data.size > 0 && data.size <= 64 * 1024 * 1024 &&
      (data.received === undefined || (typeof data.received === 'number' && Number.isSafeInteger(data.received) &&
        data.received >= 0 && data.received <= data.size))
  }
  return true
}

async function readStatus(response: Response): Promise<UpdateStatus | undefined> {
  if (response.headers.get('Content-Type')?.split(';')[0].trim().toLowerCase() !== 'application/json') return
  try {
    const data: unknown = await response.json()
    return isUpdateStatus(data) ? data : undefined
  } catch (error) {
    // A lost response body is a transport failure, not malformed release metadata.
    if (!(error instanceof SyntaxError)) throw error
    return undefined
  }
}

function messageKey(code: string): MessageKey {
  return Object.prototype.hasOwnProperty.call(errorKeys, code)
    ? errorKeys[code as keyof typeof errorKeys] : 'Could not complete the update request. Try again.'
}

const errorMessage = computed(() => t(messageKey(actionError.value)))
const hasUpdate = computed(() => releaseStates.some(state => state === status.value?.state))
const backupFile = computed(() => {
  const suffix = status.value?.platform.startsWith('windows/') ? '.exe' : ''
  return props.product + suffix + '.' + (status.value?.current || '') + '.bak'
})

function formatSize(size: number) {
  if (size < 1024) return size + ' B'
  if (size < 1024 * 1024) return (size / 1024).toFixed(1) + ' KiB'
  return (size / 1024 / 1024).toFixed(1) + ' MiB'
}

const transferStats = computed(() => {
  const current = status.value
  if (current?.state !== 'downloading' || cancelling.value || actionError.value ||
    !current.size || !current.received || current.received >= current.size ||
    !current.speed || !Number.isFinite(current.speed) || current.speed < 1) return
  const seconds = Math.ceil((current.size - current.received) / current.speed)
  return {
    rate: formatSize(Math.round(current.speed)) + '/s',
    estimate: seconds < 60 ? t('About {seconds}s left', { seconds })
      : t('About {minutes}m {seconds}s left', { minutes: Math.floor(seconds / 60), seconds: seconds % 60 }),
  }
})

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
  if (current.state === 'ready' && ['network', 'limited'].includes(actionError.value)) {
    return {
      icon: WarningFilled, tone: 'idle', title: t('Saved package retained'), alert: true,
      detail: errorMessage.value + ' ' + t('Before restarting, {product} must reach GitHub and verify this release again.', { product: props.product }),
    }
  }
  if (actionError.value) {
    return {
      icon: WarningFilled, tone: 'danger', detail: errorMessage.value, alert: true,
      title: actionError.value === 'rollback' ? t('Manual recovery required')
        : inProgress.value ? t('Update status unavailable') : t('Update failed'),
    }
  }
  switch (current.state) {
    case 'available':
      return {
        icon: ArrowUpBold, tone: 'available', alert: false,
        title: cancelled.value ? t('Download cancelled') : t('A new version is available'),
        detail: current.allowUpdate
          ? t('{product} will save the verified package in its program directory. Tunnels stay connected until you restart.', { product: props.product })
          : t('Enable dashboard updates to download and restart {product} here.', { product: props.product }),
      }
    case 'downloading':
      if (cancelling.value) {
        return {
          icon: Loading, tone: 'busy', title: t('Cancelling download…'), alert: false,
          detail: t('Waiting for {product} to confirm. Tunnels stay connected.', { product: props.product }),
        }
      }
      return {
        icon: Loading, tone: 'busy', alert: false,
        title: current.received === current.size
          ? t('Verifying and saving the package…')
          : t('{product} is downloading the update', { product: props.product }),
        detail: t('Closing this dialog will not interrupt the download or restart {product}.', { product: props.product }),
      }
    case 'ready':
      return {
        icon: CircleCheck, tone: 'success', title: t('Package verified and saved'), alert: false,
        detail: t('SHA-256 verified. Restart {product} when you are ready to apply the update.', { product: props.product }),
      }
    case 'restarting':
      return {
        icon: Loading, tone: 'busy', title: t('Waiting for {product} to restart…', { product: props.product }), alert: false,
        detail: t('The dashboard may be unavailable briefly. Sign in again to verify the running version.'),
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

// Poll only after the previous request has completed. A lost restart response
// must never result in a second POST: the process may already be restarting.
function schedulePoll() {
  if (disposed || !inProgress.value || actionError.value) {
    pollUntil = 0
    return
  }
  const restarting = status.value?.state === 'restarting'
  if (!pollUntil) pollUntil = Date.now() + (restarting ? 45_000 : 240_000)
  const remaining = pollUntil - Date.now()
  if (remaining <= 0) {
    actionError.value = 'timeout'
    pollUntil = 0
    return
  }
  pollTimer = setTimeout(() => void send('read'), Math.min(restarting ? 1000 : 500, remaining))
}

async function send(action: Action, selection?: Payload) {
  if (disposed || blocked.value || (inProgress.value && action !== 'read' && action !== 'cancel')) return
  // Cancellation may preempt a slow GET, never another write. Ignore the
  // superseded request even if the fetch implementation delivers a late reply.
  if (busy.value && !(action === 'cancel' && active.value === 'read')) return
  controller?.abort()
  clearTimeout(pollTimer)
  const previous = status.value
  const current = new AbortController()
  controller = current
  active.value = action
  actionError.value = ''
  cancelled.value = false
  const timeout = setTimeout(() => current.abort(), inProgress.value ? 5000 : 60_000)
  current.signal.addEventListener('abort', () => clearTimeout(timeout), { once: true })
  try {
    const options: RequestInit = { signal: current.signal }
    if (action !== 'read') {
      options.method = 'POST'
      options.headers = { 'Content-Type': 'application/json' }
      options.body = JSON.stringify({ action, ...selection })
    }
    const response = await dashboardFetch('/api/update', options)
    const data = await readStatus(response)
    if (disposed || controller !== current) return
    if (data) {
      status.value = data
      if (data.state !== previous?.state || data.downloadId !== previous?.downloadId) pollUntil = 0
      // A conflicting write can still return an authoritative snapshot of work
      // started in another tab. Follow that operation without replaying the POST.
      const following = response.status === 409 && (data.error === 'stale' || data.error === 'concurrent') &&
        (inProgress.value || (action === 'cancel' && data.state === 'ready'))
      if (!following && data.state !== 'failed') actionError.value = data.error || (response.ok ? '' : 'response')
      cancelled.value = previous?.state === 'downloading' && !!previous.downloadId &&
        data.state === 'available' && data.sha256 === previous.sha256 && !actionError.value
      if (previous?.state === 'restarting' && data.state !== 'restarting' &&
        data.current !== previous.latest && !data.error) actionError.value = 'restart'
    } else if (response.status === 403) {
      status.value = undefined
      blocked.value = true
    } else if (response.status === 401) {
      // dashboardFetch also tells mountDashboard to reload the login screen.
      actionError.value = 'session'
    } else if (response.status === 409) {
      if (!inProgress.value) actionError.value = 'concurrent'
    } else if (response.status >= 500) {
      throw new Error('Service unavailable')
    } else {
      actionError.value = 'response'
    }
  } catch {
    if (disposed || controller !== current) return
    if (previous && (action === 'restart' || action === 'download')) {
      status.value = { ...previous, state: action === 'restart' ? 'restarting' : 'downloading' }
    } else if (previous && action === 'cancel') {
      // The host may already be cancelling. Wait for a GET before enabling another attempt.
      status.value = { ...previous, cancelling: true }
    } else if (previous?.state === 'downloading') {
      // Do not keep displaying a stale rate during a connectivity interruption.
      status.value = { ...previous, speed: undefined }
    } else if (!inProgress.value) {
      actionError.value = 'request'
    }
  } finally {
    clearTimeout(timeout)
    if (!disposed && controller === current) {
      active.value = undefined
      controller = undefined
      if (blocked.value) clearTimeout(autoTimer)
      schedulePoll()
    }
  }
}

async function runAuto() {
  clearTimeout(autoTimer)
  // Never change the selected version while the user is confirming an upgrade.
  if (auto.value && !confirming.value) await send('auto')
  if (auto.value && !blocked.value && !disposed) {
    autoTimer = setTimeout(runAuto, autoInterval)
  }
}

async function setAuto(enabled: boolean) {
  if (blocked.value || busy.value || inProgress.value) return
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
  if (!inProgress.value || actionError.value) manualCheck()
}

function manualCheck() {
  void send(inProgress.value ? 'read' : 'check')
}

function download() {
  if (status.value?.state !== 'available' || !status.value.allowUpdate || !status.value.latest || !status.value.sha256) return
  void send('download', { version: status.value.latest, sha256: status.value.sha256 })
}

function cancelDownload() {
  const current = status.value
  if (current?.state !== 'downloading' || !current.allowUpdate || cancelling.value || actionError.value ||
    !current.downloadId || !current.latest || !current.sha256) return
  void send('cancel', { version: current.latest, sha256: current.sha256, downloadId: current.downloadId })
}

function restart() {
  if (!confirming.value || status.value?.state !== 'ready' || !status.value.allowUpdate || busy.value || !status.value.latest || !status.value.sha256) return
  confirming.value = false
  void send('restart', { version: status.value.latest, sha256: status.value.sha256, confirm: true })
}

onMounted(async () => {
  if (auto.value) await runAuto()
  else await send('read')
})

onBeforeUnmount(() => {
  disposed = true
  clearTimeout(autoTimer)
  clearTimeout(pollTimer)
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
  flex-wrap: wrap;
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

.transfer {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  min-width: 0;
  align-items: center;
  gap: 6px;
  flex-basis: 100%;
  font: 12px/1.5 var(--font-mono);
  strong { color: $color-primary; font-size: 14px; }
  .transfer-stats {
    grid-column: 1 / -1;
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 2px 10px;
    color: $color-text-secondary;
  }
  progress {
    grid-column: 1 / -1;
    width: 100%;
    height: 7px;
    appearance: none;
    overflow: hidden;
    border: 0;
    border-radius: 7px;
    background: $color-bg-muted;
    &::-webkit-progress-bar { background: $color-bg-muted; }
    &::-webkit-progress-value { background: $color-primary; border-radius: inherit; }
    &::-moz-progress-bar { background: $color-primary; border-radius: inherit; }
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
.confirm-copy p + p { margin-top: 10px; color: $color-text-primary; }

@media (prefers-reduced-motion: reduce) {
  .update-hero .spin, .update-trigger .spin { animation: none; }
}

@media (max-width: 479px) {
  .versions { grid-template-columns: minmax(0, 1fr); gap: 6px; }
  .version-arrow { transform: rotate(90deg); font-size: 14px; }
  .version-card strong { font-size: 14px; }
  .update-footer :deep(.action-button) { flex: 1 1 auto; max-width: 100%; white-space: normal; }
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

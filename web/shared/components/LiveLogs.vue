<template>
  <div class="logs-page">
    <header class="logs-header">
      <div class="logs-title">
        <h1 class="page-title">{{ t('Logs') }}</h1>
        <span
          class="status-pill"
          :class="{ running: status === 'Live', waiting: status === 'Reconnecting', error: blocked }"
          role="status"
        >
          <span class="status-dot"></span>{{ t(status) }}
        </span>
      </div>
      <ActionButton v-if="blocked" size="small" variant="outline" @click="resume">
        <el-icon><Refresh /></el-icon>{{ t('Refresh') }}
      </ActionButton>
      <div v-else class="logs-actions">
        <ActionButton
          size="small"
          variant="outline"
          :disabled="!limit"
          @click="status === 'Paused' ? resume() : pause()"
        >
          <el-icon><VideoPlay v-if="status === 'Paused'" /><VideoPause v-else /></el-icon>
          {{ status === 'Paused' ? t('Resume') : t('Pause') }}
        </ActionButton>
        <ActionButton size="small" :disabled="!visible.length" @click="download">
          <el-icon><Download /></el-icon>{{ t('Download shown ({count})', { count: visible.length }) }}
        </ActionButton>
      </div>
    </header>

    <section class="logs-panel panel">
      <div v-if="blocked" role="alert" class="empty-state">
        <el-icon><Warning /></el-icon>
        {{ status === 'Password required'
          ? t('Set webServer.password in the {product} configuration to view logs.', { product })
          : t('Log history is unavailable for this instance.') }}
      </div>
      <template v-else>
        <div class="logs-toolbar">
          <el-input
            v-model="query"
            class="search-input"
            :aria-label="t('Search logs')"
            :placeholder="t('Search logs')"
            :prefix-icon="Search"
            clearable
          />
          <label class="level-filter">
            <select v-model="level" :aria-label="t('Log level')">
              <option value="">{{ t('All levels') }}</option>
              <option v-for="item in levels" :key="item" :value="item">{{ item.toUpperCase() }}</option>
            </select>
            <el-icon><ArrowDown /></el-icon>
          </label>
          <span v-if="limit" class="history-limit">{{ t('{product} · Latest {limit} entries', { product, limit }) }}</span>
        </div>
        <div v-if="historyReset" class="history-reset" role="alert">
          <el-icon><Warning /></el-icon>
          <span>{{ t('Log history was reset. Some entries may be missing.') }}</span>
          <button type="button" :aria-label="t('Dismiss')" @click="historyReset = false">
            <el-icon><Close /></el-icon>
          </button>
        </div>
        <div
          ref="viewport"
          class="logs-view"
          role="region"
          :aria-label="t('Logs')"
          tabindex="0"
          @scroll="onScroll"
        >
          <div v-if="!visible.length" class="empty-state">
            {{ entries.length ? t('No matching entries') : limit ? t('No logs yet') : t(status) }}
          </div>
          <div v-for="entry in visible" :key="entry.id" class="log-line" :data-level="entry.level">
            <span class="timestamp">{{ entry.timestamp }}</span><span class="marker">{{ entry.marker }}</span>{{ entry.message }}
          </div>
        </div>
      </template>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, shallowRef, watch } from 'vue'
import { ArrowDown, Close, Download, Refresh, Search, VideoPause, VideoPlay, Warning } from '@element-plus/icons-vue'
import { createTranslator } from '../i18n'
import { dashboardFetch } from '../session'
import ActionButton from './ActionButton.vue'

const props = defineProps<{ product: 'frpc' | 'frps' }>()
const t = createTranslator({
  Connecting: ['连接中', '接続中'],
  Live: ['实时', 'ライブ'],
  Paused: ['已暂停', '一時停止中'],
  Reconnecting: ['正在重连', '再接続中'],
  'Password required': ['需要密码', 'パスワードが必要です'],
  Unavailable: ['不可用', '利用不可'],
  Pause: ['暂停', '一時停止'],
  Resume: ['继续', '再開'],
  'Download shown ({count})': ['下载当前结果 ({count})', '表示分を保存 ({count})'],
  'Set webServer.password in the {product} configuration to view logs.': [
    '请在 {product} 配置中设置 webServer.password 后查看日志。',
    'ログを表示するには、{product} の設定で webServer.password を指定してください。',
  ],
  'Log history is unavailable for this instance.': ['当前实例未提供日志记录。', 'このインスタンスではログ履歴を利用できません。'],
  'Search logs': ['搜索日志', 'ログを検索'],
  'Log level': ['日志级别', 'ログレベル'],
  'All levels': ['全部级别', '全レベル'],
  '{product} · Latest {limit} entries': ['{product} · 最近 {limit} 条', '{product} · 最新 {limit} 件'],
  'Log history was reset. Some entries may be missing.': [
    '日志记录已重置，部分日志可能缺失。',
    'ログ履歴がリセットされました。一部のログが欠けている可能性があります。',
  ],
  Dismiss: ['关闭提示', '通知を閉じる'],
  'No matching entries': ['没有匹配的日志', '一致するログはありません'],
  'No logs yet': ['暂无日志', 'ログはまだありません'],
})

const levels = ['error', 'warn', 'info', 'debug', 'trace'] as const
interface LogEntry {
  id: number
  level: typeof levels[number]
  line: string
}
interface LogPage {
  entries: LogEntry[]
  cursor: string
  reset: boolean
  limit: number
}

// Only style a recognized prefix. Search and export always use the original line.
function formatEntry(entry: LogEntry) {
  const prefix = /^(\d{4}-\d\d-\d\d \d\d:\d\d:\d\d(?:\.\d+)? )(\[[A-Z]\] )/.exec(entry.line)
  return { ...entry, timestamp: prefix?.[1], marker: prefix?.[2], message: entry.line.slice(prefix?.[0].length) }
}

type Status = 'Connecting' | 'Live' | 'Paused' | 'Reconnecting' | 'Password required' | 'Unavailable'
const status = ref<Status>('Connecting')
const blocked = computed(() => status.value === 'Password required' || status.value === 'Unavailable')
const entries = shallowRef<ReturnType<typeof formatEntry>[]>([])
const historyReset = ref(false)
const limit = ref(0)
const query = ref('')
const level = ref('')
const visible = computed(() => {
  const search = query.value.trim().toLowerCase()
  return entries.value.filter(entry =>
    (!level.value || entry.level === level.value) && (!search || entry.line.toLowerCase().includes(search)),
  )
})

let cursor = ''
let controller: AbortController
let timer: number | undefined

function schedulePoll() {
  timer = window.setTimeout(poll, 1500)
}

async function poll() {
  const request = new AbortController()
  controller = request
  const { signal } = request
  // A stalled response (including its body) must not stop the live feed.
  timer = window.setTimeout(() => {
    request.abort()
    status.value = 'Reconnecting'
    schedulePoll()
  }, 15_000)
  try {
    const path = '../api/logs' + (cursor ? '?after=' + encodeURIComponent(cursor) : '')
    const response = await dashboardFetch(path, { signal })
    if (signal.aborted) return
    if (response.status === 403 || response.status === 503) {
      status.value = response.status === 403 ? 'Password required' : 'Unavailable'
      historyReset.value = false
      entries.value = []
      limit.value = 0
      cursor = ''
      return
    }
    if (!response.ok) throw new Error('Log request failed')
    const page: LogPage = await response.json()
    if (signal.aborted) return
    if (page.reset || page.entries.length || limit.value !== page.limit) {
      const incoming = page.entries.map(formatEntry)
      // The initial snapshot also sets reset; only a lost cursor signals a gap.
      if (cursor && page.reset) historyReset.value = true
      entries.value = (page.reset ? incoming : entries.value.concat(incoming)).slice(-page.limit)
    }
    cursor = page.cursor
    limit.value = page.limit
    status.value = 'Live'
  } catch {
    if (signal.aborted) return
    status.value = 'Reconnecting'
  } finally {
    if (!signal.aborted) window.clearTimeout(timer)
  }
  schedulePoll()
}

const viewport = ref<HTMLElement>()
function follow() {
  if (viewport.value && status.value !== 'Paused') viewport.value.scrollTop = viewport.value.scrollHeight
}
function onScroll() {
  const view = viewport.value
  if (view && status.value !== 'Paused' && view.scrollHeight - view.clientHeight - view.scrollTop > 8) pause()
}

// Freeze the whole snapshot, not just scrollTop: the rolling window evicts older rows.
function pause() {
  window.clearTimeout(timer)
  controller.abort()
  status.value = 'Paused'
}
function resume() {
  status.value = 'Connecting'
  follow()
  poll()
}
watch(visible, follow, { flush: 'post' })
onMounted(resume)
onUnmounted(pause)

function download() {
  const text = visible.value.map(entry => entry.line).join('\n') + '\n'
  const link = document.createElement('a')
  link.href = URL.createObjectURL(new Blob([text], { type: 'text/plain;charset=utf-8' }))
  link.download = props.product + '-' + new Date().toISOString().replace(/[:.]/g, '-') + '.log'
  link.click()
  URL.revokeObjectURL(link.href)
}
</script>

<style scoped lang="scss">
.logs-page {
  @include flex-column;
  height: 100%;
  min-height: 420px;
  gap: 22px;
  font-variant-numeric: tabular-nums;
}

.logs-header, .logs-title, .logs-actions, .logs-toolbar, .level-filter {
  display: flex;
  align-items: center;
  gap: 10px;
}

.logs-header {
  justify-content: space-between;
  flex-wrap: wrap;
}

.logs-panel {
  @include flex-column;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.logs-toolbar {
  padding: 16px 20px;
  border-bottom: 1px solid $color-border-light;
  .search-input { width: min(370px, 44%); }
  .history-limit { margin-left: auto; font-size: $font-size-sm; color: $color-text-muted; }
}

.level-filter {
  position: relative;
  select {
    appearance: none;
    padding: 0 32px 0 12px;
    height: 36px;
    cursor: pointer;
    font-size: $font-size-sm;
    background: $color-bg-primary;
    color: $color-text-secondary;
    border: 1px solid $color-border;
    border-radius: $radius-md;
    &:hover { border-color: $color-primary; }
  }
  .el-icon { position: absolute; right: 11px; font-size: 12px; pointer-events: none; color: $color-text-muted; }
}

.history-reset {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 12px;
  color: var(--color-warning);
  background: var(--color-warning-light);
  font-size: $font-size-sm;
  button {
    @include flex-center;
    flex: none;
    margin-left: auto;
    width: 32px;
    height: 32px;
    color: inherit;
    border: 0;
    background: transparent;
    cursor: pointer;
  }
}

.logs-view {
  flex: 1;
  overflow: auto;
  overflow-anchor: none;
  scrollbar-width: thin;
  scrollbar-color: $color-border transparent;
  padding-block: 12px;
  outline-offset: -2px;
}

.log-line {
  padding: 3px 20px;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  font: 13px/1.65 var(--font-mono);
  .timestamp { color: $color-text-muted; }
  .marker { color: $color-primary; font-weight: 600; }
  &[data-level='warn'] { background: var(--color-warning-light); .marker { color: var(--color-warning); } }
  &[data-level='error'] { background: $color-danger-light; .marker { color: $color-danger; } }
  &[data-level='debug'] .marker { color: var(--color-violet); }
  &[data-level='trace'] .marker { color: var(--color-teal); }
  &:hover { box-shadow: inset 3px 0 $color-primary; }
}

.empty-state {
  @include flex-center;
  flex-direction: column;
  height: 100%;
  padding: 20px;
  gap: 10px;
  color: $color-text-muted;
  text-align: center;
  overflow-wrap: anywhere;
  .el-icon { font-size: 28px; color: var(--color-warning); }
}

@include mobile {
  .logs-page { gap: 16px; }
  .logs-toolbar {
    padding: 12px;
    flex-wrap: wrap;
    .search-input { flex: 1; min-width: 0; }
    .history-limit { width: 100%; font-size: 12px; }
  }
  .log-line { padding: 5px 12px; font-size: 12px; }
  .logs-actions { gap: 6px; .action-button { padding-inline: 9px; gap: 5px; } }
}
</style>

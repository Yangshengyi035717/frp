import { ref } from 'vue'

export const languages = { 'zh-CN': '简体中文', en: 'English', ja: '日本語' }
export type Locale = keyof typeof languages
const preferenceKey = 'frp.locale'

export function detectLocale(language: string): Locale {
  switch (language.toLowerCase().split('-')[0]) {
    case 'zh': return 'zh-CN'
    case 'ja': return 'ja'
    default: return 'en'
  }
}

function initialLocale(): Locale {
  try {
    const saved = localStorage.getItem(preferenceKey)
    if (saved && Object.prototype.hasOwnProperty.call(languages, saved)) return saved as Locale
  } catch {
    // Storage can be disabled in embedded browsers.
  }
  return detectLocale(navigator.language)
}

export const locale = ref<Locale>(initialLocale())

export function setLocale(next: Locale) {
  locale.value = next
  try {
    localStorage.setItem(preferenceKey, next)
  } catch {
    // Keep the in-memory preference for this session.
  }
}

// English keys keep the original UI copy next to its translations.
type Translation = readonly [zh: string, ja: string]
const common = {
  Language: ['语言', '言語'],
  Navigation: ['主导航', 'メインナビゲーション'],
  'Dark mode': ['深色模式', 'ダークモード'],
  'Sign out': ['退出登录', 'ログアウト'],
  'Sign out?': ['确认退出登录？', 'ログアウトしますか？'],
  'Unsaved changes will be lost.': ['尚未保存的更改将会丢失。', '保存していない変更は失われます。'],
  'Could not sign out. Please try again.': ['退出失败，请重试。', 'ログアウトできませんでした。もう一度お試しください。'],
  Clients: ['客户端', 'クライアント'],
  Proxies: ['代理', 'プロキシ'],
  Overview: ['概览', '概要'],
  Config: ['配置', '設定'],
  Logs: ['日志', 'ログ'],
  Visitors: ['访客', 'ビジター'],
  Client: ['客户端', 'クライアント'],
  Server: ['服务端', 'サーバー'],
  Refresh: ['刷新', '更新'],
  All: ['全部', 'すべて'],
  Type: ['类型', '種類'],
  Status: ['状态', '状態'],
  Source: ['来源', 'ソース'],
  Store: ['存储', 'ストア'],
  Online: ['在线', 'オンライン'],
  Offline: ['离线', 'オフライン'],
  Connections: ['连接数', '接続数'],
  Traffic: ['流量', '通信量'],
  Inbound: ['入站', '受信'],
  Outbound: ['出站', '送信'],
  Name: ['名称', '名前'],
  Edit: ['编辑', '編集'],
  Delete: ['删除', '削除'],
  Cancel: ['取消', 'キャンセル'],
  Confirm: ['确认', '確認'],
  Save: ['保存', '保存'],
  Create: ['创建', '作成'],
  Enabled: ['已启用', '有効'],
  Disabled: ['已禁用', '無効'],
  'Unknown error': ['未知错误', '不明なエラー'],
  'Search...': ['搜索…', '検索…'],
  'No proxies found': ['未找到代理', 'プロキシが見つかりません'],
  'Back to Proxies': ['返回代理列表', 'プロキシ一覧に戻る'],
  Running: ['运行中', '稼働中'],
  Error: ['异常', 'エラー'],
  Waiting: ['等待中', '待機中'],
  Closed: ['已关闭', '停止中'],
  'New Proxy': ['新建代理', 'プロキシを作成'],
  'New Visitor': ['新建访客', 'ビジターを作成'],
  'Wait start': ['等待启动', '起動待ち'],
  'Start error': ['启动失败', '起動エラー'],
  'Check failed': ['检查失败', 'チェック失敗'],
  New: ['新建', '新規'],
} satisfies Record<string, Translation>

export function createTranslator<K extends string>(entries: Record<K, Translation>) {
  const messages: Record<string, Translation> = { ...common, ...entries }
  return (key: K | keyof typeof common, params?: Record<string, string | number>) => {
    const lang = locale.value
    const text = lang === 'en' ? key : messages[key]?.[lang === 'zh-CN' ? 0 : 1] ?? key
    if (!params) return text
    return text.replace(/\{(\w+)\}/g, (token, name) => String(params[name] ?? token))
  }
}

export const t = createTranslator<never>({})

export function sourceLabel(source: string) {
  if (locale.value === 'en') return source
  return source === 'store' ? t('Store') : t('Config')
}

const phases = {
  running: 'Running', error: 'Error', waiting: 'Waiting', closed: 'Closed',
  disabled: 'Disabled', new: 'New', 'wait start': 'Wait start',
  'start error': 'Start error', 'check failed': 'Check failed',
} as const

export function proxyStatusLabel(status: string) {
  const value = status.trim().toLowerCase()
  if (locale.value === 'en' || !Object.prototype.hasOwnProperty.call(phases, value)) return status
  return t(phases[value as keyof typeof phases])
}

import { computed, ref, watch, type Ref } from 'vue'
import type { FormInstance } from 'element-plus'
import { createTranslator, locale } from '@shared/i18n'

export const t = createTranslator({
  'Proxy name': ['代理名称', 'プロキシ名'],
  'Remote address': ['远程访问地址', 'リモートアドレス'],
  'Length should be 1 to 64': ['长度应为 1 至 64 个字符', '1〜64 文字で入力してください'],
  'Visitor required': ['需访问端配对', 'ビジターが必要'],
  'Copy address': ['复制地址', 'アドレスをコピー'],
  'Address copied': ['已复制地址', 'コピーしました'],
  'Select and copy manually': ['请手动复制已选中的地址', '選択したアドレスを手動でコピーしてください'],
  'Local address': ['本地地址', 'ローカルアドレス'],
  'Search name, type or address': ['搜索名称、类型或地址', '名前、種類、アドレスで検索'],
  'Search proxies': ['搜索代理', 'プロキシを検索'],
  'Search visitors': ['搜索访客', 'ビジターを検索'],
  'Reset filters': ['重置筛选', '絞り込みを解除'],
  'No stored proxies': ['存储中暂无代理', 'ストアにプロキシがありません'],
  'No visitors found': ['未找到访客', 'ビジターが見つかりません'],
  'No matching visitors': ['没有匹配的访客', '一致するビジターがありません'],
  'No matching proxies': ['没有匹配的代理', '一致するプロキシがありません'],
  'Store is disabled': ['存储未启用', 'ストアが無効です'],
  'Add this section to the frpc configuration to enable the store.': [
    '将以下内容添加到 frpc 配置以启用存储。',
    'ストアを有効にするには、以下を frpc の設定に追加してください。',
  ],
  'Proxies appear here once configured and connected.': [
    '代理配置并连接后会显示在这里。',
    'プロキシを設定して接続すると、ここに表示されます。',
  ],
  'Failed to load store proxies': ['无法加载存储中的代理', 'ストア内のプロキシを読み込めませんでした'],
  'Failed to load store visitors': ['无法加载存储中的访客', 'ストア内のビジターを読み込めませんでした'],
  'Failed to get status: {error}': ['获取状态失败：{error}', '状態の取得に失敗しました：{error}'],
  'Failed to load store proxies: {error}': ['加载存储中的代理失败：{error}', 'ストア内のプロキシを読み込めませんでした：{error}'],
  'Failed to load store visitors: {error}': ['加载存储中的访客失败：{error}', 'ストア内のビジターを読み込めませんでした：{error}'],
  'Actions for {name}': ['操作 {name}', '{name} の操作'],
  'Delete Proxy': ['删除代理', 'プロキシを削除'],
  'Delete Visitor': ['删除访客', 'ビジターを削除'],
  'Delete “{name}”? This action cannot be undone.': ['确定删除“{name}”吗？此操作无法撤销。', '「{name}」を削除しますか？この操作は元に戻せません。'],
  'Delete failed: {error}': ['删除失败：{error}', '削除できませんでした：{error}'],
  'Visitor name': ['访客名称', 'ビジター名'],
  'Server name': ['目标代理名称', '接続先プロキシ名'],
  'Bind address': ['监听地址', '待ち受けアドレス'],
  'Visitor deleted': ['访客已删除', 'ビジターを削除しました'],
  'Proxy deleted': ['代理已删除', 'プロキシを削除しました'],
  'Proxy enabled': ['代理已启用', 'プロキシを有効にしました'],
  'Proxy disabled': ['代理已禁用', 'プロキシを無効にしました'],
  Enable: ['启用', '有効にする'],
  Disable: ['禁用', '無効にする'],
  'Source: {source} · Type: {type}': ['来源：{source} · 类型：{type}', 'ソース：{source} · 種類：{type}'],
  'Showing active config proxy; a store definition with this name is currently inactive.': [
    '当前显示配置中生效的代理，存储中的同名代理未生效。',
    '設定で有効なプロキシを表示しています。ストア内の同名のプロキシは無効です。',
  ],
  'Showing active config visitor; a store definition with this name is currently inactive.': [
    '当前显示配置中生效的访客，存储中的同名访客未生效。',
    '設定で有効なビジターを表示しています。ストア内の同名のビジターは無効です。',
  ],
  'Proxy not found': ['未找到代理', 'プロキシが見つかりません'],
  'The proxy "{name}" does not exist.': ['代理“{name}”不存在。', 'プロキシ「{name}」は存在しません。'],
  'Visitor not found': ['未找到访客', 'ビジターが見つかりません'],
  'The visitor "{name}" does not exist.': ['访客“{name}”不存在。', 'ビジター「{name}」は存在しません。'],
  'Back to Visitors': ['返回访客列表', 'ビジター一覧に戻る'],
  'Connection Error': ['连接错误', '接続エラー'],
  'Failed to load proxy config: {error}': ['加载代理配置失败：{error}', 'プロキシ設定の読み込みに失敗しました：{error}'],
  'Failed to load proxy: {error}': ['加载代理失败：{error}', 'プロキシの読み込みに失敗しました：{error}'],
  'Failed to load store proxy: {error}': ['加载存储中的代理失败：{error}', 'ストア内のプロキシの読み込みに失敗しました：{error}'],
  'Failed to check store visitor: {error}': ['检查存储中的访客失败：{error}', 'ストア内のビジターの確認に失敗しました：{error}'],
  'Failed to load visitor: {error}': ['加载访客失败：{error}', 'ビジターの読み込みに失敗しました：{error}'],

  'Edit Proxy': ['编辑代理', 'プロキシを編集'],
  'Edit Visitor': ['编辑访客', 'ビジターを編集'],
  Update: ['更新', '更新'],
  'Unsaved Changes': ['有未保存的更改', '未保存の変更'],
  'You have unsaved changes. Are you sure you want to leave?': [
    '更改尚未保存，确定要离开吗？',
    '変更が保存されていません。このページを離れますか？',
  ],
  'Name is required': ['请输入名称', '名前を入力してください'],
  'Length should be 1 to 50': ['名称长度应为 1 至 50 个字符', '名前は 1～50 文字で入力してください'],
  'Type is required': ['请选择类型', '種類を選択してください'],
  'Local port is required': ['请输入本地端口', 'ローカルポートを入力してください'],
  'Custom domains or subdomain is required': ['请填写自定义域名或子域名', 'カスタムドメインまたはサブドメインを入力してください'],
  'Path is required for HTTP health check': ['请填写 HTTP 健康检查路径', 'HTTP ヘルスチェックのパスを入力してください'],
  'Server name is required': ['请输入目标代理名称', '接続先プロキシ名を入力してください'],
  'Bind port is required': ['请输入监听端口', '待ち受けポートを入力してください'],
  'Bind port must be less than or equal to 65535': ['监听端口不能超过 65535', '待ち受けポートには 65535 以下の値を指定してください'],
  'SUDP bind port must be greater than 0': ['SUDP 监听端口必须大于 0', 'SUDP の待ち受けポートには 0 より大きい値を指定してください'],
  'Bind port cannot be 0': ['监听端口不能为 0', '待ち受けポートに 0 は指定できません'],
  'Destination IP is required for virtual_net': ['使用 virtual_net 时必须填写目标 IP', 'virtual_net には宛先 IP の指定が必要です'],
  'Please fix the form errors': ['请修正表单中的错误', '入力内容を確認してください'],
  'Proxy updated': ['代理已更新', 'プロキシを更新しました'],
  'Proxy created': ['代理已创建', 'プロキシを作成しました'],
  'Visitor updated': ['访客已更新', 'ビジターを更新しました'],
  'Visitor created': ['访客已创建', 'ビジターを作成しました'],
  'Operation failed: {error}': ['操作失败：{error}', '操作に失敗しました：{error}'],

  'Update & Reload': ['更新并重载', '更新して再読み込み'],
  'Client configuration': ['客户端配置', 'クライアント設定'],
  Unsaved: ['未保存', '未保存'],
  Documentation: ['查看文档', 'ドキュメント'],
  '# frpc configuration file content...': ['# frpc 配置文件内容…', '# frpc 設定ファイルの内容…'],
  'Confirm Update': ['确认更新', '更新の確認'],
  'This operation will update your frpc configuration and reload it. Do you want to continue?': [
    '此操作将更新并重载 frpc 配置，是否继续？',
    'frpc の設定を更新して再読み込みします。続行しますか？',
  ],
  'Get configuration failed: {error}': ['读取配置失败：{error}', '設定の取得に失敗しました：{error}'],
  'Configuration content cannot be empty!': ['配置内容不能为空！', '設定内容を入力してください。'],
  'Save configuration failed: {error}': ['保存配置失败：{error}', '設定の保存に失敗しました：{error}'],
  'Configuration saved, but reload failed: {error}': ['配置已保存，但重载失败：{error}', '設定は保存されましたが、再読み込みに失敗しました：{error}'],
  'Configuration updated and reloaded successfully': ['配置已更新并重载', '設定を更新して再読み込みしました'],

  'Store is disabled. Enable Store in frpc config to create or edit store entries.': [
    '存储未启用。请先在 frpc 配置中启用存储，再创建或编辑条目。',
    'ストアが無効です。項目を作成または編集するには、frpc の設定でストアを有効にしてください。',
  ],
  'Failed to check store status: {error}': ['检查存储状态失败：{error}', 'ストアの状態の確認に失敗しました：{error}'],
  'Failed to fetch status': ['获取状态失败', 'ステータスの取得に失敗しました'],
  'Failed to fetch store proxies': ['获取存储中的代理失败', 'ストア内のプロキシの取得に失敗しました'],
  'Failed to fetch store visitors': ['获取存储中的访客失败', 'ストア内のビジターの取得に失敗しました'],
})

type ErrorMessage = Extract<Parameters<typeof t>[0], `${string}{error}`>

export function errorText(key: ErrorMessage, err?: { message?: string }) {
  return t(key, { error: err?.message || t('Unknown error') })
}

// null clears the error; only an empty backend message needs a translated fallback.
export function useRequestError(fallback: Parameters<typeof t>[0]) {
  const message = ref<string | null>(null)
  return computed({
    get: () => message.value === '' ? t(fallback) : message.value,
    set: (value: string | null) => { message.value = value },
  })
}

// Element Plus keeps the last message until a field is validated again.
export function useValidationLocale(form: Ref<FormInstance | undefined>) {
  watch(locale, () => {
    for (const field of form.value?.fields ?? []) {
      if (field.validateState === 'error') field.validate('', () => undefined)
    }
  })
}

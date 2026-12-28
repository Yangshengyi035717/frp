<template>
  <div v-if="checking" class="checking" role="status">
    <el-icon class="is-loading"><Loading /></el-icon>{{ t('Checking session…') }}
  </div>
  <main v-else class="login">
    <section class="scene" aria-label="frp">
      <div class="brand"><LogoIcon aria-hidden="true" />frp</div>
      <div class="caption">
        <strong lang="en">Fast Reverse Proxy</strong>
        <p>{{ isClient ? t('Manage proxies, visitors and client settings.') : t('Monitor client connections, proxies and traffic.') }}</p>
      </div>
    </section>
    <div class="entry">
      <header>
        <div class="brand"><LogoIcon aria-hidden="true" />frp</div>
        <DisplaySettings />
      </header>
      <div class="form-block">
        <h1>{{ title }}</h1>
        <div class="destination">
          <span class="role"><el-icon><Monitor v-if="isClient" /><Platform v-else /></el-icon>{{ appName }}</span>
          <bdi>{{ host }}</bdi>
        </div>
        <template v-if="unavailable">
          <p class="feedback" role="alert">{{ t('Could not check your session. Check the dashboard connection and try again.') }}</p>
          <button type="button" class="primary" @click="checkSession">
            <el-icon><Refresh /></el-icon>{{ t('Try again') }}
          </button>
        </template>
        <form v-else method="post" @submit.prevent="submit" @input="error = undefined">
          <p v-if="insecure" class="warning">
            <el-icon><Warning /></el-icon>{{ t('This connection is not encrypted. Use HTTPS to sign in.') }}
          </p>
          <label for="username">{{ t('Username') }}</label>
          <div class="field">
            <el-icon><User /></el-icon>
            <input
              id="username" ref="userField" v-model="username" type="text" name="username"
              autocomplete="username" autocapitalize="none" spellcheck="false" :readonly="busy"
              :placeholder="t('Enter username')"
            />
          </div>
          <label for="password">{{ t('Password') }}</label>
          <div class="field">
            <el-icon><Lock /></el-icon>
            <input
              id="password" ref="passField" v-model="password" :type="visible ? 'text' : 'password'" name="password"
              autocomplete="current-password" autocapitalize="none" spellcheck="false" :readonly="busy"
              :placeholder="t('Enter password')"
            />
            <button
              type="button" class="visibility" aria-controls="password"
              :aria-label="visible ? t('Hide password') : t('Show password')"
              @click="visible = !visible"
            >
              <el-icon><Hide v-if="visible" /><View v-else /></el-icon>
            </button>
          </div>
          <p v-if="error" class="feedback" role="alert">{{ t(error) }}</p>
          <button type="submit" class="primary" :disabled="busy" :aria-busy="busy">
            {{ busy ? t('Signing in…') : t('Sign in') }}
            <el-icon :class="{ 'is-loading': busy }"><Loading v-if="busy" /><Right v-else /></el-icon>
          </button>
        </form>
        <details>
          <summary>{{ t('Where can I find my login details?') }}<el-icon><ArrowDown /></el-icon></summary>
          <p>{{ t('Use webServer.user and webServer.password from your {app} configuration, not auth.token.', { app: appName }) }}</p>
        </details>
      </div>
      <footer>
        <a href="https://github.com/Yangshengyi035717/frp" rel="noreferrer" target="_blank"><GitHubIcon />GitHub</a>
        <a :href="docs" rel="noreferrer" target="_blank">{{ t('Documentation') }}<el-icon><TopRight /></el-icon></a>
      </footer>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watchEffect } from 'vue'
import {
  ArrowDown, Hide, Loading, Lock, Monitor, Platform, Refresh, Right, TopRight, User, View, Warning,
} from '@element-plus/icons-vue'
import LogoIcon from '@/assets/icons/logo.svg?component'
import GitHubIcon from '@/assets/icons/github.svg?component'
import DisplaySettings from './DisplaySettings.vue'
import { createTranslator, locale } from '../i18n'
import { getSession, signIn } from '../session'

const { product } = defineProps<{ product: 'Client' | 'Server' }>()
const emit = defineEmits<{ ready: [required: boolean] }>()
const t = createTranslator({
  'Client sign-in': ['客户端登录', 'クライアントにログイン'],
  'Server sign-in': ['服务端登录', 'サーバーにログイン'],
  'Manage proxies, visitors and client settings.': ['管理代理、访客与客户端配置', 'プロキシ、ビジター、クライアント設定を管理'],
  'Monitor client connections, proxies and traffic.': ['查看客户端连接、代理状态与流量', 'クライアントの接続、プロキシ、通信量を確認'],
  Username: ['用户名', 'ユーザー名'],
  Password: ['密码', 'パスワード'],
  'Enter username': ['请输入用户名', 'ユーザー名を入力'],
  'Enter password': ['请输入密码', 'パスワードを入力'],
  'Show password': ['显示密码', 'パスワードを表示'],
  'Hide password': ['隐藏密码', 'パスワードを隠す'],
  'Sign in': ['登录', 'ログイン'],
  'Signing in…': ['正在登录…', 'ログイン中…'],
  'Checking session…': ['正在检查登录状态…', 'ログイン状態を確認中…'],
  'Try again': ['重试', '再試行'],
  'Could not check your session. Check the dashboard connection and try again.': [
    '无法检查登录状态，请检查与管理面板的连接后重试。', 'ログイン状態を確認できません。接続を確認して再度お試しください。',
  ],
  'This connection is not encrypted. Use HTTPS to sign in.': [
    '当前连接未加密，请使用 HTTPS 登录。', '通信が暗号化されていません。HTTPS でログインしてください。',
  ],
  'Enter your login details.': ['请输入登录信息。', 'ログイン情報を入力してください。'],
  'Incorrect username or password.': ['用户名或密码错误。', 'ユーザー名またはパスワードが正しくありません。'],
  'Could not sign in. Please try again.': ['登录失败，请稍后重试。', 'ログインできませんでした。もう一度お試しください。'],
  'Allow cookies for this site and try again.': ['请允许此站点使用 Cookie 后重试。', 'このサイトの Cookie を許可して、再度お試しください。'],
  'Where can I find my login details?': ['在哪里查看登录信息？', 'ログイン情報の確認方法'],
  'Use webServer.user and webServer.password from your {app} configuration, not auth.token.': [
    '请使用 {app} 配置文件中的 webServer.user 和 webServer.password 登录，不是 auth.token。',
    '{app} の設定ファイルで webServer.user と webServer.password を確認してください。auth.token は使用しません。',
  ],
  Documentation: ['使用文档', 'ドキュメント'],
})

const isClient = product === 'Client'
const appName = isClient ? 'frpc' : 'frps'
const title = computed(() => isClient ? t('Client sign-in') : t('Server sign-in'))
const docs = computed(() => locale.value === 'zh-CN' ? 'https://gofrp.org/zh-cn/docs/' : 'https://gofrp.org/en/docs/')
const host = window.location.host
const insecure = window.location.protocol === 'http:' && !window.isSecureContext
const username = ref('')
const password = ref('')
const userField = ref<HTMLInputElement>()
const passField = ref<HTMLInputElement>()
const visible = ref(false)
const checking = ref(true)
const unavailable = ref(false)
const busy = ref(false)
const error = ref<Parameters<typeof t>[0]>()

watchEffect(() => {
  document.documentElement.lang = locale.value
  document.title = title.value + ' · ' + appName
})

async function checkSession() {
  checking.value = true
  try {
    const session = await getSession()
    if (session.authenticated) {
      emit('ready', session.required)
      return
    }
    unavailable.value = false
  } catch {
    unavailable.value = true
  }
  checking.value = false
}

async function submit() {
  if (busy.value) return
  // webServer allows either field to be configured on its own.
  if (!username.value && !password.value) {
    error.value = 'Enter your login details.'
    userField.value?.focus()
    return
  }
  busy.value = true
  visible.value = false
  error.value = undefined
  try {
    if (!await signIn(username.value, password.value)) {
      error.value = 'Incorrect username or password.'
      passField.value?.select()
      return
    }
    // Do not mount protected views if the browser rejected the session cookie.
    const session = await getSession()
    if (session.authenticated) {
      password.value = ''
      emit('ready', session.required)
    } else {
      error.value = 'Allow cookies for this site and try again.'
    }
  } catch {
    error.value = 'Could not sign in. Please try again.'
  } finally {
    busy.value = false
  }
}

onMounted(checkSession)
</script>

<style scoped lang="scss" src="../css/login.scss"></style>

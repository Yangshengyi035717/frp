<template>
  <el-config-provider :locale="elementLocales[locale]">
    <header class="topbar">
      <div class="topbar-inner">
        <router-link :to="links[0].to" class="brand">
          <LogoIcon aria-hidden="true" />
          <span class="wordmark">frp</span>
          <span class="product">{{ t(product) }}</span>
        </router-link>
        <nav :aria-label="t('Navigation')">
          <router-link
            v-for="link in links"
            :key="link.to"
            :to="link.to"
            class="nav-item"
            :class="{ selected: selected === link }"
            :aria-current="selected === link ? 'page' : undefined"
          >
            <el-icon><component :is="link.icon" /></el-icon>
            {{ t(link.label) }}
          </router-link>
          <SponsorButton />
        </nav>
        <div class="utilities" :class="{ authenticated }">
          <UpdateButton :product="product === 'Server' ? 'frps' : 'frpc'" />
          <DisplaySettings />
          <a class="icon-btn" href="https://github.com/Yangshengyi035717/frp" target="_blank"
            rel="noopener noreferrer" aria-label="GitHub" title="GitHub">
            <GitHubIcon />
          </a>
          <button v-if="authenticated" type="button" class="sign-out" @click="confirmSignOut = true">
            {{ t('Sign out') }}
          </button>
        </div>
      </div>
    </header>
    <main id="content" ref="content">
      <router-view />
    </main>
    <ConfirmDialog
      v-if="authenticated"
      v-model="confirmSignOut"
      :title="t('Sign out?')"
      :message="t('Unsaved changes will be lost.')"
      :confirm-text="t('Sign out')"
      :loading="signingOut"
      @confirm="handleSignOut"
    />
  </el-config-provider>
</template>

<script setup lang="ts">
import { computed, inject, ref, watch, watchEffect, type Component } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import en from 'element-plus/es/locale/lang/en'
import ja from 'element-plus/es/locale/lang/ja'
import zhCN from 'element-plus/es/locale/lang/zh-cn'
import LogoIcon from '@/assets/icons/logo.svg?component'
import GitHubIcon from '@/assets/icons/github.svg?component'
import ConfirmDialog from './ConfirmDialog.vue'
import DisplaySettings from './DisplaySettings.vue'
import SponsorButton from './SponsorButton.vue'
import UpdateButton from './UpdateButton.vue'
import { locale, t } from '../i18n'
import { canSignOut, signOut } from '../session'
import '../css/dashboard.scss'

interface NavLink {
  label: 'Proxies' | 'Visitors' | 'Config' | 'Clients' | 'Overview' | 'Logs'
  icon: Component
  to: string
  detailPrefix?: string
}

const props = defineProps<{
  product: 'Client' | 'Server'
  links: readonly NavLink[]
}>()
const route = useRoute()
const content = ref<HTMLElement>()
const authenticated = inject(canSignOut, false)
const confirmSignOut = ref(false)
const signingOut = ref(false)

async function handleSignOut() {
  signingOut.value = true
  try {
    await signOut()
    window.location.reload()
  } catch {
    signingOut.value = false
    ElMessage.error(t('Could not sign out. Please try again.'))
  }
}

// The bundled Japanese locale still uses English for these accessible names.
const elementLocales = {
  en,
  'zh-CN': zhCN,
  ja: {
    ...ja,
    el: {
      ...ja.el,
      dialog: { ...ja.el.dialog, close: 'ダイアログを閉じる' },
      pagination: {
        ...ja.el.pagination,
        page: 'ページ',
        prev: '前のページへ',
        next: '次のページへ',
        currentPage: '{pager} ページ目',
        prevPages: '{pager} ページ戻る',
        nextPages: '{pager} ページ進む',
      },
    },
  },
}
const selected = computed(() => props.links.find(link =>
  route.path === link.to || route.path.startsWith(link.to + '/') ||
  (link.detailPrefix && route.path.startsWith(link.detailPrefix)),
))

watchEffect(() => {
  document.documentElement.lang = locale.value
  document.title = [selected.value && t(selected.value.label), 'frp ' + t(props.product)].filter(Boolean).join(' · ')
})
watch(() => route.path, () => {
  if (content.value) content.value.scrollTop = 0
})
</script>

<style scoped lang="scss">
.topbar {
  flex: none;
  background: $color-bg-primary;
  border-bottom: 1px solid $color-border-light;
}

.topbar-inner {
  display: flex;
  align-items: center;
  width: calc(100% - var(--page-gutter) * 2);
  max-width: var(--page-width);
  margin-inline: auto;
  min-height: 66px;
  gap: clamp(24px, 4vw, 60px);
}

.brand, .nav-item, .utilities, nav {
  display: flex;
  align-items: center;
  text-decoration: none;
}

.brand {
  gap: 8px;
  white-space: nowrap;
  font-size: 24px;
  letter-spacing: -1px;
  font-weight: 750;
  color: $color-text-primary;

  svg { width: 34px; height: 34px; }
}

.product {
  color: var(--role-color);
  background: var(--role-bg);
  border-radius: 6px;
  padding: 3px 8px;
  font-size: 12px;
  line-height: 1.4;
  font-weight: 600;
  letter-spacing: normal;
}

nav {
  gap: clamp(16px, 2vw, 32px);
  align-self: stretch;
}

.nav-item {
  align-self: stretch;
  position: relative;
  gap: 8px;
  padding-inline: 4px;
  color: $color-text-secondary;
  font-weight: 550;
  font-size: 14px;
  white-space: nowrap;
  transition: color $transition-fast;

  .el-icon { font-size: 18px; }
  &:hover, &.selected { color: $color-primary; }
  &.selected::after {
    content: '';
    position: absolute;
    inset: auto 0 -1px;
    height: 3px;
    border-radius: 3px 3px 0 0;
    background: currentColor;
  }
}

.utilities {
  gap: 6px;
  margin-left: auto;
}

.icon-btn {
  @include flex-center;
  background: transparent;
  border: 0;
  height: 36px;
  width: 36px;
  cursor: pointer;
  color: $color-text-secondary;
  border-radius: 9px;
  font-size: 19px;
  &:hover { color: $color-primary; background: $color-bg-hover; }
  svg { width: 19px; height: 19px; }
}

.sign-out {
  padding: 8px;
  cursor: pointer;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: $color-text-secondary;
  font-size: 13px;
  white-space: nowrap;
  &:hover { color: $color-primary; background: $color-bg-hover; }
}

@media (max-width: 1040px) {
  .topbar-inner { gap: 12px; }
  nav { gap: 10px; }
  .nav-item { gap: 5px; }
  .authenticated .icon-btn { display: none; }
}

@media (min-width: $breakpoint-mobile) and (max-width: 920px) {
  .nav-item .el-icon { display: none; }
}

@include mobile {
  .topbar-inner { flex-wrap: wrap; gap: 0; padding-top: 9px; }
  .brand { font-size: 21px; gap: 5px; }
  .brand svg { width: 29px; height: 29px; }
  .product { padding: 3px 6px; font-size: 11px; }
  .utilities { gap: 1px; }
  .sign-out { font-size: 12px; padding-inline: 4px; }
  nav { order: 1; width: 100%; height: 48px; gap: 4px; overflow-x: auto; }
  .nav-item { flex: 1; justify-content: center; font-size: 13px; padding-inline: 2px; }
  .nav-item.selected::after { bottom: 0; }
  .nav-item .el-icon { font-size: 16px; }
}

@media (max-width: 510px) {
  .nav-item .el-icon { display: none; }
}

@media (max-width: 380px) {
  .wordmark { display: none; }
}

@media (max-width: 359px) {
  .topbar-inner { width: calc(100% - 24px); }
  .icon-btn { width: 30px; }
  .brand { gap: 4px; }
  .product { padding-inline: 4px; }
  .sign-out { padding-inline: 1px; }
}
</style>

<template>
  <div class="store-disabled empty-state">
    <el-icon><Coin /></el-icon>
    <p class="empty-text">{{ t('Store is disabled') }}</p>
    <p class="empty-hint">{{ t('Add this section to the frpc configuration to enable the store.') }}</p>
    <pre>[store]
path = "./frpc_store.json"</pre>
    <router-link to="/config">{{ t('Config') }} <el-icon><ArrowRight /></el-icon></router-link>
  </div>
</template>

<script setup lang="ts">
import { ArrowRight, Coin } from '@element-plus/icons-vue'
import { t } from '../i18n-pages'
</script>

<style scoped lang="scss">
pre {
  display: block;
  background: $color-bg-tertiary;
  border: 1px solid $color-border-light;
  border-radius: $radius-md;
  color: $color-text-secondary;
  text-align: left;
  padding: 14px 20px;
  font: 13px/1.6 var(--font-mono);
  max-width: 100%;
  overflow-x: auto;
}
a {
  display: flex;
  align-items: center;
  gap: 4px;
  color: $color-primary;
  text-decoration: none;
}
</style>

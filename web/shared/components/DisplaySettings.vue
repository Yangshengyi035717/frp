<template>
  <div class="display-settings">
    <label class="language">
      <select v-model="language" :aria-label="t('Language')">
        <option v-for="(name, code) in languages" :key="code" :value="code" :lang="code">
          {{ name }}
        </option>
      </select>
      <el-icon><ArrowDown /></el-icon>
    </label>
    <button
      class="theme"
      type="button"
      :aria-label="t('Dark mode')"
      :title="t('Dark mode')"
      :aria-pressed="isDark"
      @click="isDark = !isDark"
    >
      <el-icon><Sunny v-if="isDark" /><Moon v-else /></el-icon>
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useDark } from '@vueuse/core'
import { ArrowDown, Moon, Sunny } from '@element-plus/icons-vue'
import { languages, locale, setLocale, t } from '../i18n'

const language = computed({ get: () => locale.value, set: setLocale })
const isDark = useDark()
</script>

<style scoped lang="scss">
.display-settings, .language {
  display: flex;
  align-items: center;
  gap: 10px;
}

.theme {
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
}

.language {
  position: relative;
  select {
    appearance: none;
    cursor: pointer;
    border: 1px solid $color-border-light;
    border-radius: 8px;
    background: $color-bg-primary;
    height: 34px;
    padding: 0 28px 0 12px;
    color: $color-text-secondary;
    font-size: 13px;
    &:hover { border-color: $color-text-light; }
  }
  .el-icon { position: absolute; right: 9px; pointer-events: none; font-size: 12px; }
}

@include mobile {
  .display-settings { gap: 1px; }
  .language select { padding-left: 8px; font-size: 12px; }
}

@media (max-width: 359px) {
  .theme { width: 30px; }
  .language select { padding: 0 22px 0 6px; }
  .language .el-icon { right: 6px; }
}
</style>

<template>
  <div class="configure-page">
    <header class="config-header">
      <h1 class="page-title">{{ t('Config') }}</h1>
      <ActionButton :disabled="clientStore.loading" @click="handleUpload">
        <el-icon><Refresh /></el-icon>{{ t('Update & Reload') }}
      </ActionButton>
    </header>

    <section class="editor-panel panel">
      <header class="editor-header">
        <label class="editor-label" for="client-config">
          <el-icon><Document /></el-icon>{{ t('Client configuration') }}
          <span v-if="configContent !== clientStore.config" class="unsaved">{{ t('Unsaved') }}</span>
        </label>
        <a
          href="https://github.com/fatedier/frp#configuration-files"
          target="_blank"
          rel="noopener noreferrer"
          class="docs-link"
        >
          {{ t('Documentation') }}<el-icon><TopRight /></el-icon>
        </a>
      </header>
      <div class="editor-body">
        <pre ref="gutter" class="line-numbers" aria-hidden="true">{{ lineNumbers }}</pre>
        <textarea
          id="client-config"
          v-model="configContent"
          :disabled="clientStore.loading"
          spellcheck="false"
          autocapitalize="off"
          autocomplete="off"
          autocorrect="off"
          wrap="off"
          :placeholder="t('# frpc configuration file content...')"
          @scroll="syncGutter"
        ></textarea>
      </div>
    </section>

    <ConfirmDialog
      v-model="confirmVisible"
      :title="t('Confirm Update')"
      :message="t('This operation will update your frpc configuration and reload it. Do you want to continue?')"
      :confirm-text="t('Update')"
      :loading="uploading"
      :is-mobile="isMobile"
      @confirm="doUpload"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Document, Refresh, TopRight } from '@element-plus/icons-vue'
import { errorText, t } from '../i18n-pages'
import { useClientStore } from '../stores/client'
import ActionButton from '@shared/components/ActionButton.vue'
import ConfirmDialog from '@shared/components/ConfirmDialog.vue'
import { useResponsive } from '../composables/useResponsive'

const { isMobile } = useResponsive()
const clientStore = useClientStore()
const configContent = ref('')
const gutter = ref<HTMLElement>()
const lineCount = computed(() => configContent.value.split('\n').length)
const lineNumbers = computed(() =>
  Array.from({ length: lineCount.value }, (_, index) => index + 1).join('\n'),
)

const syncGutter = (event: Event) => {
  if (gutter.value) {
    gutter.value.scrollTop = (event.target as HTMLTextAreaElement).scrollTop
  }
}

const fetchData = async () => {
  try {
    await clientStore.fetchConfig()
    configContent.value = clientStore.config
  } catch (err: any) {
    ElMessage({
      showClose: true,
      message: errorText('Get configuration failed: {error}', err),
      type: 'warning',
    })
  }
}

const confirmVisible = ref(false)
const uploading = ref(false)

const handleUpload = () => {
  confirmVisible.value = true
}

const doUpload = async () => {
  if (!configContent.value.trim()) {
    ElMessage.warning(t('Configuration content cannot be empty!'))
    return
  }

  uploading.value = true
  try {
    try {
      await clientStore.saveConfig(configContent.value)
    } catch (err: any) {
      ElMessage.error(errorText('Save configuration failed: {error}', err))
      return
    }

    try {
      await clientStore.reload()
    } catch (err: any) {
      ElMessage.error(errorText('Configuration saved, but reload failed: {error}', err))
      confirmVisible.value = false
      return
    }

    ElMessage.success(t('Configuration updated and reloaded successfully'))
    confirmVisible.value = false
  } finally {
    uploading.value = false
  }
}

fetchData()
</script>

<style scoped lang="scss">
.configure-page {
  @include flex-column;
  height: 100%;
  min-height: 420px;
  gap: 24px;
}

.config-header,
.editor-header,
.editor-label,
.docs-link {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: $spacing-sm;
}

.config-header,
.editor-header {
  justify-content: space-between;
}

.editor-panel {
  @include flex-column;
  flex: 1;
  min-height: 0;
  overflow: hidden;

  &:focus-within {
    border-color: $color-primary;
  }
}

.editor-header {
  padding: $spacing-lg $spacing-xl;
  border-bottom: 1px solid $color-border-light;
}

.editor-label {
  font-size: $font-size-md;
  font-weight: $font-weight-semibold;
  color: $color-text-primary;

  .el-icon {
    color: $color-primary;
    font-size: $font-size-xl;
  }
}

.unsaved {
  font-size: 12px;
  font-weight: $font-weight-medium;
  color: $color-primary;
  background: var(--color-primary-light);
  padding: 3px 8px;
  border-radius: $radius-sm;
}

.docs-link {
  gap: $spacing-xs;
  color: $color-text-secondary;
  text-decoration: none;
  font-size: $font-size-sm;

  &:hover {
    color: $color-primary;
  }
}

.editor-body {
  display: flex;
  flex: 1;
  min-height: 0;
  font: 14px/24px var(--font-mono);
}

.line-numbers,
textarea {
  padding: $spacing-xl $spacing-lg;
  margin: 0;
  font: inherit;
}

.line-numbers {
  min-width: 4em;
  overflow: hidden;
  text-align: right;
  color: $color-text-muted;
  background: $color-bg-tertiary;
  border-right: 1px solid $color-border-light;
  user-select: none;
  // Leave room for the editor's horizontal scrollbar at the last line.
  padding-bottom: 40px;
}

textarea {
  flex: 1;
  min-width: 0;
  border: 0;
  outline: 0;
  background: transparent;
  color: $color-text-primary;
  caret-color: $color-primary;
  resize: none;
  tab-size: 2;
}

@include mobile {
  .configure-page {
    gap: $spacing-lg;
  }

  .editor-header {
    padding: $spacing-md $spacing-lg;
  }

  .line-numbers,
  textarea {
    padding-inline: $spacing-sm;
  }

  .line-numbers {
    min-width: 2.5em;
  }
}
</style>

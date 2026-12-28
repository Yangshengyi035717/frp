<template>
  <section class="config-section-card panel">
    <h2 v-if="title" class="section-title">
      <button
        v-if="canToggle"
        type="button"
        class="section-header"
        :aria-expanded="expanded"
        @click="expanded = !expanded"
      >
        {{ t(title) }}
        <el-icon class="collapse-arrow"><ArrowDown /></el-icon>
      </button>
      <span v-else class="section-header">
        {{ t(title) }}
        <span v-if="collapsible && readonly && !hasValue" class="not-configured-badge">
          {{ t('Not configured') }}
        </span>
      </span>
    </h2>
    <div class="collapse-wrapper" :class="{ expanded }" :inert="!expanded">
      <div class="collapse-inner">
        <div class="section-body">
          <slot />
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ArrowDown } from '@element-plus/icons-vue'
import { t, type FormText } from '@/i18n-forms'

const props = withDefaults(
  defineProps<{
    title?: FormText
    collapsible?: boolean
    readonly?: boolean
    hasValue?: boolean
  }>(),
  {
    collapsible: false,
    readonly: false,
    hasValue: true,
  },
)

const expanded = ref(!props.collapsible || props.hasValue)

// Only auto-expand when hasValue goes from false to true (async data loaded)
// Never auto-collapse — don't override user interaction
watch(
  () => props.hasValue,
  (newVal, oldVal) => {
    if (newVal && !oldVal && props.collapsible) {
      expanded.value = true
    }
  },
)

const canToggle = computed(() => props.collapsible && (!props.readonly || props.hasValue))
</script>

<style scoped lang="scss">
.config-section-card {
  --section-gutter: 24px;
  margin-bottom: $spacing-lg;
  overflow: hidden;

  @include mobile {
    --section-gutter: 16px;
  }
}

.section-title {
  font-size: $font-size-lg;
  font-weight: $font-weight-semibold;
  color: $color-text-primary;
  margin: 0;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: $spacing-md;
  padding: $spacing-lg var(--section-gutter);
}

button.section-header {
  width: 100%;
  border: 0;
  background: transparent;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: background $transition-fast;

  &:hover {
    background: $color-bg-hover;
  }

  &:focus-visible {
    outline-offset: -3px;
  }

  &[aria-expanded='true'] .collapse-arrow {
    transform: rotate(-180deg);
    color: $color-primary;
  }
}

.not-configured-badge {
  font-size: 12px;
  font-weight: $font-weight-medium;
  color: $color-text-secondary;
  background: $color-bg-muted;
  padding: 3px 8px;
  border-radius: $radius-sm;
}

.collapse-arrow {
  color: $color-text-muted;
  transition: transform $transition-medium;
}

.collapse-wrapper {
  display: grid;
  grid-template-rows: 0fr;
  transition: grid-template-rows $transition-medium;

  &.expanded {
    grid-template-rows: 1fr;
  }
}

.collapse-inner {
  overflow: hidden;
}

.section-title + .collapse-wrapper .section-body {
  border-top: 1px solid $color-border-light;
}

.section-body {
  @include flex-column;
  padding: var(--section-gutter);
  gap: $spacing-xl;

  :deep(.el-form-item) {
    margin-bottom: 0;
  }

  :deep(.el-form-item__label) {
    font-size: $font-size-sm;
    font-weight: $font-weight-semibold;
    color: $color-text-secondary;
    line-height: 1.5;
    margin-bottom: 6px;
  }

  :deep(.el-form-item__error) {
    position: static;
    width: 100%;
    line-height: 1.5;
  }
}
</style>

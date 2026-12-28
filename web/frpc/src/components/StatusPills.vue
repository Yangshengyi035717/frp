<template>
  <div class="status-pills" role="group" :aria-label="t('Status')">
    <button
      v-for="pill in pills"
      :key="pill.status"
      type="button"
      class="pill panel"
      :class="{ active: modelValue === pill.status, [pill.status || 'all']: true }"
      :aria-pressed="modelValue === pill.status"
      @click="emit('update:modelValue', pill.status)"
    >
      <component :is="pill.icon" class="pill-icon" aria-hidden="true" />
      <span>{{ t(pill.label) }} <strong>{{ pill.count }}</strong></span>
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { CircleCheck, CircleClose, Clock, Connection, Remove } from '@element-plus/icons-vue'
import { t } from '@shared/i18n'
import { normalizeProxyStatusGroup, type ProxyStatusGroup } from '../types'

const props = defineProps<{
  items: Array<{ status: string }>
  modelValue: string
}>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const pills = computed(() => {
  const counts: Record<ProxyStatusGroup, number> = { running: 0, error: 0, waiting: 0, disabled: 0 }
  for (const item of props.items) counts[normalizeProxyStatusGroup(item.status)]++
  return [
    { status: '', label: 'All', count: props.items.length, icon: Connection },
    { status: 'running', label: 'Running', count: counts.running, icon: CircleCheck },
    { status: 'error', label: 'Error', count: counts.error, icon: CircleClose },
    { status: 'waiting', label: 'Waiting', count: counts.waiting, icon: Clock },
    { status: 'disabled', label: 'Closed', count: counts.disabled, icon: Remove },
  ] as const
})
</script>

<style scoped lang="scss">
.status-pills {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 16px;
  margin-bottom: 20px;
}
.pill {
  --ink: var(--color-primary);
  --tint: var(--color-primary-light);
  display: flex;
  align-items: center;
  gap: 14px;
  text-align: left;
  cursor: pointer;
  color: $color-text-secondary;
  padding: 18px 20px;
  font-size: 13px;
  font-weight: 550;
  transition: border-color $transition-fast, background $transition-fast;
  &.running { --ink: var(--color-success); --tint: var(--color-success-light); }
  &.error { --ink: var(--color-danger); --tint: var(--color-danger-light); }
  &.waiting { --ink: var(--color-warning); --tint: var(--color-warning-light); }
  &.disabled { --ink: var(--color-text-secondary); --tint: var(--color-bg-muted); }
  strong { display: block; color: $color-text-primary; font-size: 27px; line-height: 1.2; margin-top: 2px; }
  &:hover { border-color: var(--ink); }
  &.active {
    background: var(--tint);
    color: var(--ink);
    border-color: var(--ink);
    strong { color: inherit; }
    .pill-icon { background: var(--ink); color: var(--color-bg-primary); }
  }
  &.all.active {
    background: $color-btn-primary;
    border-color: $color-btn-primary;
    color: #fff;
    .pill-icon { color: #fff; background: rgb(255 255 255 / 18%); }
  }
}
.pill-icon {
  flex: none;
  width: 42px;
  height: 42px;
  padding: 10px;
  border-radius: 12px;
  color: var(--ink);
  background: var(--tint);
}
@media (max-width: 1024px) {
  .status-pills { gap: 10px; }
  .pill { padding: 14px; gap: 9px; }
  .pill-icon { width: 34px; height: 34px; padding: 7px; border-radius: 9px; }
}
@media (max-width: 800px) {
  .status-pills { gap: 6px; margin-bottom: 14px; }
  .pill {
    justify-content: center;
    padding: 10px 0;
    text-align: center;
    font-size: 12px;
    border-radius: 10px;
    strong { font-size: 20px; }
  }
  .pill-icon { display: none; }
}
@media (max-width: 385px) {
  .pill { font-size: 11px; }
  .status-pills { gap: 4px; }
}
</style>

<template>
  <component
    :is="to ? 'button' : 'div'"
    class="stat-card panel"
    :class="type"
    :type="to ? 'button' : undefined"
    @click="to && router.push(to)"
  >
    <span class="stat-icon"><el-icon><component :is="icons[type]" /></el-icon></span>
    <span class="stat-body">
      <span class="stat-label">{{ label }}</span>
      <strong class="stat-value">{{ value }}</strong>
      <span v-if="subtitle" class="stat-subtitle">{{ subtitle }}</span>
    </span>
    <el-icon v-if="to" class="arrow-icon"><TopRight /></el-icon>
  </component>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { Monitor, Connection, Switch, Sort, TopRight } from '@element-plus/icons-vue'

const icons = { clients: Monitor, proxies: Connection, connections: Switch, traffic: Sort }
withDefaults(defineProps<{
  label: string
  value: string | number
  type?: keyof typeof icons
  subtitle?: string
  to?: string
}>(), { type: 'clients' })

const router = useRouter()
</script>

<style scoped lang="scss">
.stat-card {
  display: flex;
  align-items: center;
  position: relative;
  gap: 16px;
  padding: 22px;
  text-align: left;
  min-width: 0;
  color: $color-text-primary;
}

button.stat-card {
  cursor: pointer;
  transition: border-color $transition-fast;
  &:hover {
    border-color: $color-primary;
    .arrow-icon { color: $color-primary; }
  }
}

.stat-icon {
  @include flex-center;
  flex: none;
  height: 46px;
  width: 46px;
  border-radius: 13px;
  font-size: 24px;
  color: $color-primary;
  background: var(--color-primary-light);
}

.proxies .stat-icon { color: var(--color-violet); background: var(--color-violet-light); }
.connections .stat-icon { color: var(--color-teal); background: var(--color-teal-light); }
.traffic .stat-icon { color: var(--color-success); background: var(--color-success-light); }
.stat-body { @include flex-column; gap: 4px; min-width: 0; }
.stat-label { font-size: 14px; color: $color-text-secondary; font-weight: 550; }
.stat-value { font-size: 29px; line-height: 1.2; letter-spacing: -0.03em; overflow-wrap: anywhere; }
.stat-subtitle { font-size: 12px; color: $color-text-muted; }
.arrow-icon { position: absolute; right: 16px; top: 16px; color: $color-text-light; font-size: 16px; }

@media (max-width: 1120px) {
  .stat-card { padding: 16px; gap: 12px; }
  .stat-value { font-size: 24px; }
  .stat-icon { width: 38px; height: 38px; font-size: 20px; border-radius: 10px; }
}
@media (max-width: 560px) {
  .stat-card { padding: 14px; align-items: flex-start; }
  .stat-icon { position: absolute; right: 12px; top: 12px; width: 26px; height: 26px; border-radius: 8px; font-size: 16px; }
  .stat-label { padding-right: 22px; font-size: 12px; text-wrap: balance; }
  .stat-value { font-size: clamp(18px, 5.6vw, 24px); }
  .arrow-icon { display: none; }
}
@media (max-width: 374px) {
  .stat-icon { display: none; }
  .stat-label { padding-right: 0; }
}
</style>

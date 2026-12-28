<template>
  <div v-loading="loading" class="traffic-chart">
    <template v-if="chartData.length">
      <div class="legend">
        <span><i class="bar-in"></i>{{ t('Inbound') }}</span>
        <span><i class="bar-out"></i>{{ t('Outbound') }}</span>
      </div>
      <div class="plot-scroll">
        <div class="plot">
          <div class="scale" aria-hidden="true">
            <span>{{ formatFileSize(maxVal) }}</span>
            <span>{{ formatFileSize(maxVal / 2) }}</span>
            <span>0</span>
          </div>
          <div class="series">
            <el-tooltip
              v-for="point in chartData"
              :key="point.date"
              placement="top"
              :trigger="['hover', 'focus']"
              :content="pointLabel(point)"
            >
              <div class="day" role="img" tabindex="0" :aria-label="pointLabel(point)">
                <span class="bar bar-in" :style="{ height: barHeight(point.trafficIn) }"></span>
                <span class="bar bar-out" :style="{ height: barHeight(point.trafficOut) }"></span>
                <span class="date">{{ formatDateLabel(point.date) }}</span>
              </div>
            </el-tooltip>
          </div>
        </div>
      </div>
    </template>
    <el-empty v-else-if="!loading" :description="t('No traffic data')" />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { locale } from '@shared/i18n'
import { t } from '../i18n'
import { formatFileSize } from '../utils/format'
import { getProxyTraffic } from '../api/proxy'
import type { TrafficPoint } from '../types/proxy'

const props = defineProps<{
  proxyName: string
}>()

const loading = ref(false)
const chartData = ref<TrafficPoint[]>([])
const maxVal = computed(() =>
  chartData.value.reduce(
    (max, point) => Math.max(max, point.trafficIn, point.trafficOut),
    100,
  ),
)

const barHeight = (value: number) =>
  value ? 'max(1px, ' + (value / maxVal.value) * 100 + '%)' : '0'

const dateLabel = computed(() =>
  new Intl.DateTimeFormat(locale.value, {
    day: 'numeric',
    month: 'numeric',
    timeZone: 'UTC',
  }),
)

const formatDateLabel = (date: string) => {
  const stamp = Date.parse(date)
  return Number.isFinite(stamp) ? dateLabel.value.format(stamp) : date
}

const pointLabel = (point: TrafficPoint) =>
  [
    point.date,
    t('Inbound') + ': ' + formatFileSize(point.trafficIn),
    t('Outbound') + ': ' + formatFileSize(point.trafficOut),
  ].join(' · ')

const fetchData = () => {
  loading.value = true
  getProxyTraffic(props.proxyName)
    .then((json) => {
      chartData.value = json.history ?? []
    })
    .catch((err) => {
      ElMessage({
        showClose: true,
        message: t('Failed to fetch traffic: {error}', { error: String(err) }),
        type: 'warning',
      })
    })
    .finally(() => {
      loading.value = false
    })
}

onMounted(() => {
  fetchData()
})
</script>

<style scoped>
.traffic-chart {
  min-height: 220px;
  font-size: 12px;
  color: var(--color-text-muted);
}

.legend,
.legend span {
  display: flex;
  align-items: center;
  gap: 7px;
}

.legend {
  justify-content: flex-end;
  gap: 18px;
  padding-block: 10px;
}

.legend i {
  width: 9px;
  height: 9px;
  border-radius: 3px;
}

.plot-scroll {
  overflow-x: auto;
  scrollbar-width: thin;
}

.plot {
  display: flex;
  gap: 12px;
  min-width: 330px;
  height: 245px;
  padding: 12px 0 32px;
}

.scale {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  text-align: right;
  line-height: 0;
}

.series {
  position: relative;
  display: flex;
  flex: 1;
  border-block: 1px dashed var(--color-border-light);
}

.series::before {
  content: '';
  position: absolute;
  inset: 50% 0 auto;
  border-top: 1px dashed var(--color-border-light);
}

.day {
  position: relative;
  display: flex;
  flex: 1;
  align-items: flex-end;
  justify-content: center;
  gap: 3px;
  outline-offset: -2px;
}

.day:is(:hover, :focus-visible) {
  background: var(--color-primary-light);
}

.date {
  position: absolute;
  top: calc(100% + 8px);
  white-space: nowrap;
}

.bar {
  width: min(30%, 22px);
  border-radius: 4px 4px 0 0;
}

.bar-in {
  background: var(--chart-in);
}

.bar-out {
  background: var(--chart-out);
}

@media (max-width: 480px) {
  .plot {
    gap: 6px;
    min-width: 248px;
    font-size: 10px;
  }
  .day { min-width: 26px; gap: 2px; }
}
</style>

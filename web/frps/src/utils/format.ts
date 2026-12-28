import { computed } from 'vue'
import { locale } from '@shared/i18n'

const relativeTime = computed(() => new Intl.RelativeTimeFormat(locale.value))
const intervals = [
  ['year', 31536000],
  ['month', 2592000],
  ['day', 86400],
  ['hour', 3600],
  ['minute', 60],
] as const

export function formatDistanceToNow(date: Date): string {
  const seconds = Math.max(0, Math.floor((Date.now() - date.getTime()) / 1000))
  if (!Number.isFinite(seconds)) return '—'
  for (const [unit, size] of intervals) {
    if (seconds >= size) {
      return relativeTime.value.format(-Math.floor(seconds / size), unit)
    }
  }
  return relativeTime.value.format(-seconds, 'second')
}

export function formatUnixSeconds(seconds?: number): string {
  if (seconds == null || !Number.isFinite(seconds) || seconds <= 0) return ''

  const date = new Date(seconds * 1000)
  const pad = (value: number) => value.toString().padStart(2, '0')
  return `${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

export function formatFileSize(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return '0 B'
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB', 'EB', 'ZB', 'YB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  // Prevent index out of bounds for extremely large numbers
  const unit = sizes[i] || sizes[sizes.length - 1]
  const val = bytes / Math.pow(k, i)

  return parseFloat(val.toFixed(2)) + ' ' + unit
}

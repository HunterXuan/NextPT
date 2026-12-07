<template>
  <section class="app-card overflow-hidden">
    <div class="grid grid-cols-1 gap-px bg-neutral-100 sm:grid-cols-2 xl:grid-cols-4 dark:bg-neutral-800/80">
      <div v-for="item in statCards" :key="item.label" class="flex items-center justify-between gap-3 bg-white p-4 dark:bg-neutral-900">
        <div class="min-w-0 space-y-1">
          <div class="flex items-center gap-2">
            <span class="size-2 rounded-full" :class="item.dotClass" />
            <p class="text-sm text-neutral-500 dark:text-neutral-400">{{ item.label }}</p>
          </div>
          <p class="truncate text-2xl font-semibold tabular-nums" :class="item.valueClass || 'text-neutral-950 dark:text-white'">{{ item.value }}</p>
          <p class="min-h-4 truncate text-xs text-neutral-500 dark:text-neutral-400">{{ item.secondary || '\u00A0' }}</p>
        </div>
        <span class="flex size-10 shrink-0 items-center justify-center rounded-lg" :class="item.iconClass">
          <UIcon :name="item.icon" class="size-5" />
        </span>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { TrafficSummary } from '~/composables/useAccounting'
import type { AuthUser } from '~/composables/useAuth'
import { formatBytes } from '~/utils/format'
import { shareRatioToneClass } from '~/utils/ptVisual'

const props = defineProps<{
  user?: AuthUser | null
  traffic?: TrafficSummary | null
}>()

const { t, locale } = useI18n()
const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))

const trafficUploaded = computed(() => props.traffic?.uploaded ?? props.user?.stat.uploaded ?? 0)
const trafficDownloaded = computed(() => props.traffic?.downloaded ?? props.user?.stat.downloaded ?? 0)
const trafficRawUploaded = computed(() => props.traffic?.rawUploaded ?? props.user?.stat.rawUploaded ?? trafficUploaded.value)
const trafficRawDownloaded = computed(() => props.traffic?.rawDownloaded ?? props.user?.stat.rawDownloaded ?? trafficDownloaded.value)
const ratio = computed(() => props.traffic?.shareRatio ?? props.user?.stat.shareRatio ?? 0)

const formattedRatio = computed(() => {
  if (trafficDownloaded.value <= 0 && trafficUploaded.value > 0) return '∞'
  return Number.isFinite(ratio.value) ? ratio.value.toFixed(2) : '-'
})

const statCards = computed(() => [
  {
    label: t('user.stats.uploaded'),
    value: formatBytes(trafficUploaded.value),
    secondary: t('user.stats.rawValue', { value: formatBytes(trafficRawUploaded.value) }),
    icon: 'i-lucide-upload',
    iconClass: 'bg-emerald-50 text-emerald-600 dark:bg-emerald-500/15 dark:text-emerald-300',
    dotClass: 'bg-emerald-500',
    valueClass: 'text-emerald-700 dark:text-emerald-300'
  },
  {
    label: t('user.stats.downloaded'),
    value: formatBytes(trafficDownloaded.value),
    secondary: t('user.stats.rawValue', { value: formatBytes(trafficRawDownloaded.value) }),
    icon: 'i-lucide-download',
    iconClass: 'bg-sky-50 text-sky-600 dark:bg-sky-500/15 dark:text-sky-300',
    dotClass: 'bg-sky-500',
    valueClass: 'text-sky-700 dark:text-sky-300'
  },
  {
    label: t('user.stats.ratio'),
    value: formattedRatio.value,
    secondary: '',
    icon: 'i-lucide-scale',
    iconClass: 'bg-teal-50 text-teal-600 dark:bg-teal-500/15 dark:text-teal-300',
    dotClass: 'bg-teal-500',
    valueClass: shareRatioToneClass(ratio.value, trafficDownloaded.value)
  },
  {
    label: t('user.stats.bonus'),
    value: numberFormatter.value.format(Number(props.user?.stat.bonus || 0)),
    secondary: '',
    icon: 'i-lucide-coins',
    iconClass: 'bg-amber-50 text-amber-600 dark:bg-amber-500/15 dark:text-amber-300',
    dotClass: 'bg-amber-500',
    valueClass: 'text-amber-700 dark:text-amber-300'
  }
])
</script>

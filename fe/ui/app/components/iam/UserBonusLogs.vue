<template>
  <div class="grid gap-4 xl:grid-cols-[320px_minmax(0,1fr)] xl:items-start">
    <aside class="app-sticky-offset space-y-4 xl:sticky">
      <section class="app-card overflow-hidden">
        <div class="border-b border-amber-200/60 bg-gradient-to-br from-amber-50/85 via-white to-white p-4 dark:border-amber-500/15 dark:from-amber-950/30 dark:via-neutral-900 dark:to-neutral-900">
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <p class="text-xs font-medium text-neutral-500 dark:text-neutral-400">{{ $t('user.bonusLogs.balance') }}</p>
              <p class="mt-1.5 truncate text-2xl font-semibold tabular-nums text-amber-700 dark:text-amber-300">
                {{ formatBonus(user?.stat.bonus || 0) }}
              </p>
            </div>
            <span class="flex size-10 shrink-0 items-center justify-center rounded-lg border border-amber-200/80 bg-amber-50 text-amber-600 dark:border-amber-500/25 dark:bg-amber-500/15 dark:text-amber-300">
              <UIcon name="i-lucide-coins" class="size-5" />
            </span>
          </div>

          <div class="mt-3.5 flex items-center justify-between gap-3 border-t border-amber-200/50 pt-3 dark:border-amber-500/15">
            <div class="flex items-center gap-2 text-xs text-neutral-500 dark:text-neutral-400">
              <UIcon name="i-lucide-clock-3" class="size-3.5 text-teal-600 dark:text-teal-400" />
              <span>{{ $t('user.bonusLogs.hourly') }}</span>
            </div>
            <span class="text-sm font-semibold tabular-nums text-teal-700 dark:text-teal-300">
              +{{ formatBonus(hourlyBonus) }}/h
            </span>
          </div>
        </div>

        <div class="flex items-center justify-between gap-2 px-4 py-3">
          <p class="truncate text-xs text-neutral-500 dark:text-neutral-400">{{ $t('user.bonusLogs.description') }}</p>
          <UButton
            color="primary"
            variant="soft"
            size="xs"
            icon="i-lucide-shopping-bag"
            class="shrink-0"
            :to="localePath('/economy/shop')"
          >
            {{ $t('user.shop.title') }}
          </UButton>
        </div>
      </section>

      <section class="app-card p-4">
        <div class="flex items-center gap-2">
          <span class="app-selected flex size-7 shrink-0 items-center justify-center rounded-md border border-primary/20">
            <UIcon name="i-lucide-calculator" class="size-3.5" />
          </span>
          <h3 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('user.bonusLogs.formula.title') }}</h3>
        </div>
        <p class="mt-2 text-xs leading-5 text-neutral-500 dark:text-neutral-400">
          {{ $t('user.bonusLogs.formula.description') }}
        </p>
        <div class="mt-3 space-y-1.5 rounded-lg border border-neutral-200/80 bg-neutral-50/80 p-3 font-mono text-[11px] leading-5 text-neutral-700 dark:border-neutral-800 dark:bg-neutral-950/60 dark:text-neutral-200">
          <p>{{ $t('user.bonusLogs.formula.score') }}</p>
          <p>{{ $t('user.bonusLogs.formula.volume') }}</p>
          <p>{{ $t('user.bonusLogs.formula.total') }}</p>
        </div>
        <ul class="mt-3 space-y-1 text-xs leading-5 text-neutral-500 dark:text-neutral-400">
          <li>{{ $t('user.bonusLogs.formula.variables.size') }}</li>
          <li>{{ $t('user.bonusLogs.formula.variables.age') }}</li>
          <li>{{ $t('user.bonusLogs.formula.variables.seeders') }}</li>
          <li>{{ $t('user.bonusLogs.formula.variables.params') }}</li>
        </ul>
      </section>
    </aside>

    <section class="app-card min-w-0 overflow-hidden">
      <div class="flex flex-wrap items-center justify-between gap-3 border-b border-neutral-200/80 px-5 py-3.5 dark:border-neutral-800/80">
        <div class="flex min-w-0 items-center gap-2.5">
          <h2 class="truncate text-base font-semibold text-neutral-950 dark:text-white">{{ $t('user.bonusLogs.detailTitle') }}</h2>
          <UBadge v-if="!bonusLogsPending && !bonusLogsError" color="neutral" variant="soft" size="sm" class="tabular-nums">
            {{ $t('common.pagination.total', { total: bonusLogTotal }) }}
          </UBadge>
        </div>
      </div>

      <div v-if="bonusLogsError" class="m-5 flex flex-col items-center justify-center rounded-lg border border-red-200/80 bg-red-50/75 px-4 py-10 text-center dark:border-red-900/60 dark:bg-red-950/35">
        <UIcon name="i-lucide-circle-alert" class="size-8 text-red-500" />
        <p class="mt-3 text-sm font-medium text-red-700 dark:text-red-200">{{ bonusLogsError }}</p>
        <UButton class="mt-4" color="neutral" variant="outline" size="xs" icon="i-lucide-refresh-cw" @click="() => { void loadBonusLogs() }">
          {{ $t('common.retry') }}
        </UButton>
      </div>
      <div v-else-if="bonusLogsPending && bonusLogs.length === 0" class="space-y-2.5 p-5">
        <div v-for="item in 6" :key="item" class="h-14 animate-pulse rounded-lg bg-neutral-100 dark:bg-neutral-800" />
      </div>
      <div v-else-if="bonusLogs.length === 0" class="m-5 rounded-lg border border-dashed border-neutral-200 px-4 py-14 text-center dark:border-neutral-800">
        <UIcon name="i-lucide-coins" class="mx-auto size-8 text-neutral-400" />
        <p class="mt-3 text-sm text-neutral-500 dark:text-neutral-400">{{ $t('user.bonusLogs.empty') }}</p>
      </div>
      <div v-else class="divide-y divide-neutral-100 dark:divide-neutral-800" :class="bonusLogsPending ? 'opacity-60 transition-opacity' : ''">
        <article
          v-for="log in bonusLogs"
          :key="log.id"
          class="grid gap-3 px-5 py-3.5 text-sm transition-colors hover:bg-neutral-50/80 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center dark:hover:bg-neutral-950/50"
        >
          <div class="flex min-w-0 items-center gap-3">
            <div class="flex size-9 shrink-0 items-center justify-center rounded-lg" :class="bonusActionIconClass(log)">
              <UIcon :name="bonusActionIcon(log.action)" class="size-4" />
            </div>
            <div class="min-w-0">
              <p class="truncate font-medium text-neutral-950 dark:text-white">{{ bonusActionLabel(log) }}</p>
              <div class="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-neutral-500 dark:text-neutral-400">
                <span v-if="bonusLogDescription(log)" class="truncate">{{ bonusLogDescription(log) }}</span>
                <span v-if="bonusLogDescription(log)" class="text-neutral-300 dark:text-neutral-700">&middot;</span>
                <span class="tabular-nums text-neutral-400 dark:text-neutral-500">{{ formatDateTime(log.createdAt, locale) }}</span>
              </div>
            </div>
          </div>

          <div class="flex items-center justify-between gap-3 sm:block sm:text-right">
            <p
              class="text-sm font-semibold tabular-nums"
              :class="log.amount >= 0 ? 'text-emerald-600 dark:text-emerald-300' : 'text-red-600 dark:text-red-300'"
            >
              {{ log.amount >= 0 ? '+' : '' }}{{ formatBonus(log.amount) }}
            </p>
            <p class="mt-0.5 text-xs tabular-nums text-neutral-500 dark:text-neutral-400">
              {{ $t('user.bonusLogs.after', { balance: formatBonus(log.balanceAfter) }) }}
            </p>
          </div>
        </article>
      </div>

      <AppPager
        v-if="!bonusLogsError && bonusLogTotal > 0"
        class="border-t border-neutral-200/80 px-5 py-3.5 dark:border-neutral-800"
        size="sm"
        :page="bonusLogPage"
        :total="bonusLogTotal"
        :page-size="bonusLogSize"
        :disabled="bonusLogsPending"
        @page-change="goToBonusLogPage"
      />
    </section>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import { useEconomy, type BonusLogItem } from '~/composables/useEconomy'
import { formatDateTime } from '~/utils/format'

const { t, locale } = useI18n()
const localePath = useLocalePath()
const { user, fetchUser } = useAuth()
const economy = useEconomy()

const bonusLogs = ref<BonusLogItem[]>([])
const bonusLogTotal = ref(0)
const bonusLogPage = ref(1)
const bonusLogSize = 10
const hourlyBonus = ref(0)
const bonusLogsPending = ref(true)
const bonusLogsError = ref('')

const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const bonusLogTotalPages = computed(() => Math.max(1, Math.ceil(bonusLogTotal.value / bonusLogSize)))

onMounted(async () => {
  await Promise.allSettled([
    fetchUser(),
    loadHourlyBonus(),
    loadBonusLogs()
  ])
})

async function loadHourlyBonus() {
  try {
    const data = await economy.getHourlyBonus()
    hourlyBonus.value = data.hourlyBonus || 0
  } catch {
    hourlyBonus.value = 0
  }
}

async function loadBonusLogs() {
  if (bonusLogsPending.value && bonusLogs.value.length > 0) return

  bonusLogsPending.value = true
  bonusLogsError.value = ''

  try {
    let data = await economy.listBonusLogs({
      page: bonusLogPage.value,
      size: bonusLogSize
    })

    const nextTotal = data.total || 0
    const nextTotalPages = Math.max(1, Math.ceil(nextTotal / bonusLogSize))
    if (bonusLogPage.value > nextTotalPages) {
      bonusLogPage.value = nextTotalPages
      data = await economy.listBonusLogs({
        page: bonusLogPage.value,
        size: bonusLogSize
      })
    }

    bonusLogs.value = data.list || []
    bonusLogTotal.value = data.total || 0
  } catch (error) {
    bonusLogs.value = []
    bonusLogTotal.value = 0
    bonusLogsError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    bonusLogsPending.value = false
  }
}

function goToBonusLogPage(page: number) {
  bonusLogPage.value = Math.min(Math.max(1, page), bonusLogTotalPages.value)
  void loadBonusLogs()
}

function formatBonus(value?: number | string | null) {
  return numberFormatter.value.format(Number(value || 0))
}

function bonusActionLabel(log: BonusLogItem) {
  if (isRewardTarget(log.targetType)) {
    if (log.action === 'transfer_sent') return t('user.bonusLogs.actions.reward_sent')
    if (log.action === 'transfer_received') return t('user.bonusLogs.actions.reward_received')
  }

  const action = log.action
  if (!action) return '-'
  const key = `user.bonusLogs.actions.${action}`
  const translated = t(key)
  return translated === key ? action : translated
}

function bonusActionIcon(action?: string | null) {
  switch (action) {
    case 'transfer_sent':
      return 'i-lucide-arrow-up-right'
    case 'transfer_received':
      return 'i-lucide-arrow-down-left'
    case 'seed_bonus':
      return 'i-lucide-sprout'
    case 'admin_adjustment':
      return 'i-lucide-shield'
    case 'request_escrow':
      return 'i-lucide-lock-keyhole'
    case 'request_reward':
      return 'i-lucide-circle-check'
    case 'request_refund':
      return 'i-lucide-undo-2'
    case 'shop_purchase':
      return 'i-lucide-shopping-bag'
    case 'forum_topic':
      return 'i-lucide-message-square'
    case 'forum_reply':
      return 'i-lucide-message-circle'
    default:
      return 'i-lucide-coins'
  }
}

function bonusActionIconClass(log: BonusLogItem) {
  if (log.action === 'seed_bonus') return 'bg-emerald-50 text-emerald-600 dark:bg-emerald-950/50 dark:text-emerald-300'
  if (log.action === 'request_reward' || log.action === 'request_refund') return 'bg-emerald-50 text-emerald-600 dark:bg-emerald-950/50 dark:text-emerald-300'
  if (log.amount < 0) return 'bg-red-50 text-red-600 dark:bg-red-950/50 dark:text-red-300'
  return 'bg-amber-50 text-amber-600 dark:bg-amber-950/50 dark:text-amber-300'
}

function bonusLogDescription(log: BonusLogItem) {
  if (log.action === 'seed_bonus' && log.period?.trim()) return t('user.bonusLogs.period', { period: log.period.trim() })
  if (log.targetType && log.targetId) return bonusTargetLabel(log.targetType, log.targetId)
  if (log.remark?.trim()) return log.remark.trim()
  return ''
}

function isRewardTarget(targetType?: string | null) {
  return ['catalog_torrent', 'catalog_comment', 'forum_topic', 'forum_reply'].includes(targetType || '')
}

function bonusTargetLabel(targetType: string, targetId: number) {
  const key = `user.bonusLogs.targetTypes.${targetType}`
  const translated = t(key)
  const label = translated === key ? targetType : translated
  return `${label} #${targetId}`
}
</script>

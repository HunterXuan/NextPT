<template>
  <section v-if="pending || status?.enabled" class="app-card p-4">
    <div class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-1.5">
        <UIcon name="i-lucide-calendar-check-2" class="size-4 text-primary" />
        <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('home.checkin.title') }}</h2>
      </div>
      <span v-if="dateLabel" class="rounded-md bg-neutral-100 px-2 py-0.5 text-[11px] font-medium text-neutral-600 dark:bg-neutral-800 dark:text-neutral-300">
        {{ dateLabel }}
      </span>
    </div>

    <div v-if="pending" class="mt-3 space-y-2.5">
      <div class="h-16 animate-pulse rounded-lg bg-neutral-100 dark:bg-neutral-800/80" />
      <div class="h-8 animate-pulse rounded-md bg-neutral-100 dark:bg-neutral-800/80" />
    </div>

    <template v-else-if="status">
      <div class="mt-2.5 flex flex-wrap items-center gap-1.5 text-xs">
        <span class="inline-flex items-center gap-1 rounded-md bg-amber-50 px-2 py-0.5 font-medium text-amber-700 dark:bg-amber-950/50 dark:text-amber-300">
          <UIcon name="i-lucide-flame" class="size-3.5" />
          <span>{{ $t('home.checkin.streak', { days: numberFormatter.format(status.streakDays) }) }}</span>
        </span>
        <span class="inline-flex items-center gap-1 rounded-md bg-neutral-100 px-2 py-0.5 text-neutral-600 dark:bg-neutral-800 dark:text-neutral-300">
          <span>{{ $t('home.checkin.total', { days: numberFormatter.format(status.totalDays) }) }}</span>
        </span>
      </div>

      <!-- 未签到：盲盒待开启状态 -->
      <div v-if="!status.checkedIn" class="mt-3 space-y-2.5">
        <div class="relative overflow-hidden rounded-lg border border-dashed border-primary-300/80 bg-gradient-to-br from-primary-50/70 via-white to-amber-50/50 p-3 dark:border-primary-700/60 dark:from-primary-950/35 dark:via-neutral-900 dark:to-amber-950/20">
          <div class="flex items-center gap-3">
            <span class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary-100/90 text-primary-700 dark:bg-primary-900/60 dark:text-primary-300">
              <UIcon name="i-lucide-gift" class="size-5" />
            </span>
            <div class="min-w-0 flex-1">
              <p class="text-xs font-semibold text-neutral-900 dark:text-white">{{ $t('home.checkin.blindBoxTitle') }}</p>
              <p class="mt-0.5 text-xs leading-4.5 text-neutral-500 dark:text-neutral-400">
                {{ $t('home.checkin.blindBoxHint') }}
              </p>
            </div>
          </div>
        </div>

        <UButton
          block
          color="primary"
          icon="i-lucide-sparkles"
          :loading="submitting"
          @click="submitCheckin"
        >
          {{ $t('home.checkin.action') }}
        </UButton>
      </div>

      <!-- 已签到：紧凑结果卡 -->
      <div v-else class="mt-3 space-y-3">
        <div class="flex items-center gap-1.5 rounded-lg border border-emerald-200/80 bg-emerald-50/70 px-3 py-2 text-xs font-medium text-emerald-700 dark:border-emerald-800/60 dark:bg-emerald-950/35 dark:text-emerald-300">
          <UIcon name="i-lucide-check-circle-2" class="size-4 shrink-0" />
          <span>{{ $t('home.checkin.checkedInToday', { bonus: numberFormatter.format(status.todayReward) }) }}</span>
        </div>

        <NuxtLink
          v-if="status.dailyPick"
          :to="dailyPickLocation"
          class="group block rounded-lg border border-neutral-200/80 bg-neutral-50/60 p-2.5 transition hover:border-primary/40 hover:bg-primary-50/30 dark:border-neutral-800 dark:bg-neutral-950/50 dark:hover:border-primary/40 dark:hover:bg-primary-950/20"
        >
          <div class="mb-2 flex items-center justify-between gap-2 text-[11px]">
            <span class="inline-flex items-center gap-1 font-medium text-primary-700 dark:text-primary-300">
              <UIcon name="i-lucide-sparkles" class="size-3" />
              <span>{{ $t('home.checkin.dailyPickTitle') }}</span>
            </span>
            <span class="text-neutral-400 transition group-hover:text-primary dark:text-neutral-500">
              {{ $t('home.checkin.viewTorrent') }}
            </span>
          </div>

          <div class="flex gap-2.5">
            <div class="relative h-24 w-16 shrink-0 overflow-hidden rounded-md bg-neutral-200/80 dark:bg-neutral-800">
              <img
                v-if="status.dailyPick.posterUrl"
                :src="status.dailyPick.posterUrl"
                :alt="status.dailyPick.title"
                loading="lazy"
                class="size-full object-cover transition duration-300 group-hover:scale-105"
              >
              <div v-else class="flex size-full items-center justify-center text-neutral-400 dark:text-neutral-500">
                <UIcon name="i-lucide-clapperboard" class="size-5" />
              </div>
            </div>

            <div class="flex min-w-0 flex-1 flex-col justify-between">
              <div>
                <div class="flex flex-wrap items-center gap-1 text-[11px]">
                  <span v-if="pickTypeLabel" class="rounded bg-neutral-200/75 px-1.5 py-0.5 font-medium text-neutral-700 dark:bg-neutral-800 dark:text-neutral-200">
                    {{ pickTypeLabel }}
                  </span>
                  <span v-if="status.dailyPick.rating > 0" class="inline-flex items-center gap-0.5 rounded bg-amber-100/80 px-1.5 py-0.5 font-semibold text-amber-700 dark:bg-amber-950/60 dark:text-amber-300">
                    <UIcon name="i-lucide-star" class="size-2.5" />
                    <span>{{ status.dailyPick.rating.toFixed(1) }}</span>
                  </span>
                  <span v-if="status.dailyPick.year" class="text-neutral-400 dark:text-neutral-500">{{ status.dailyPick.year }}</span>
                </div>
                <p class="mt-1 line-clamp-1 text-xs font-semibold text-neutral-950 transition group-hover:text-primary-700 dark:text-white dark:group-hover:text-primary-300">
                  {{ status.dailyPick.title }}
                </p>
                <p v-if="status.dailyPick.overview" class="mt-0.5 line-clamp-2 text-[11px] leading-4 text-neutral-500 dark:text-neutral-400">
                  {{ status.dailyPick.overview }}
                </p>
              </div>

              <div class="mt-1.5 flex items-center gap-1 text-[11px] text-neutral-500 dark:text-neutral-400">
                <UIcon name="i-lucide-layers" class="size-3 shrink-0 text-primary-600 dark:text-primary-400" />
                <span>{{ $t('home.checkin.resourceCount', { count: numberFormatter.format(status.dailyPick.torrentCount) }) }}</span>
              </div>
            </div>
          </div>
        </NuxtLink>
      </div>
    </template>

    <!-- 签到开盲盒动效弹窗 -->
    <UModal v-model:open="revealOpen" :ui="{ content: 'max-w-md overflow-hidden' }">
      <template #content>
        <div v-if="status" class="relative overflow-hidden bg-white dark:bg-neutral-900">
          <!-- 顶部庆祝区 + 轻量粒子动效 -->
          <div class="relative overflow-hidden bg-gradient-to-b from-primary-50/90 via-amber-50/40 to-transparent px-6 pb-5 pt-7 text-center dark:from-primary-950/50 dark:via-amber-950/20 dark:to-transparent">
            <div class="pointer-events-none absolute inset-0 overflow-hidden" aria-hidden="true">
              <span
                v-for="particle in confettiParticles"
                :key="particle.id"
                class="checkin-confetti"
                :style="particle.style"
              />
            </div>

            <div class="checkin-badge-pop relative mx-auto flex size-14 items-center justify-center rounded-2xl bg-gradient-to-br from-primary-500 to-amber-500 text-white shadow-lg shadow-primary-500/25">
              <UIcon name="i-lucide-sparkles" class="size-7" />
            </div>

            <h3 class="mt-3.5 text-base font-semibold text-neutral-950 dark:text-white">
              {{ $t('home.checkin.modalTitle') }}
            </h3>

            <div class="mt-2 flex items-baseline justify-center gap-1">
              <span class="text-3xl font-bold tracking-tight tabular-nums text-amber-600 dark:text-amber-400">
                +{{ numberFormatter.format(animatedReward) }}
              </span>
              <span class="text-sm font-medium text-neutral-600 dark:text-neutral-300">
                {{ $t('home.checkin.bonusUnit') }}
              </span>
            </div>

            <div class="mt-3 flex items-center justify-center gap-2 text-xs">
              <span class="inline-flex items-center gap-1 rounded-full bg-amber-100/80 px-2.5 py-0.5 font-medium text-amber-800 dark:bg-amber-950/70 dark:text-amber-300">
                <UIcon name="i-lucide-flame" class="size-3.5" />
                <span>{{ $t('home.checkin.streak', { days: numberFormatter.format(status.streakDays) }) }}</span>
              </span>
              <span class="inline-flex items-center gap-1 rounded-full bg-neutral-100 px-2.5 py-0.5 text-neutral-600 dark:bg-neutral-800 dark:text-neutral-300">
                <span>{{ $t('home.checkin.total', { days: numberFormatter.format(status.totalDays) }) }}</span>
              </span>
            </div>
          </div>

          <!-- 今日盲盒推荐揭晓区 -->
          <div v-if="status.dailyPick" class="px-5 pb-4">
            <div class="checkin-card-reveal rounded-xl border border-neutral-200/90 bg-neutral-50/70 p-3.5 dark:border-neutral-800 dark:bg-neutral-950/60">
              <div class="mb-2.5 flex items-center justify-between gap-2 text-xs">
                <span class="inline-flex items-center gap-1.5 font-semibold text-primary-700 dark:text-primary-300">
                  <UIcon name="i-lucide-gift" class="size-3.5" />
                  <span>{{ $t('home.checkin.dailyPickTitle') }}</span>
                </span>
                <span class="text-[11px] text-neutral-500 dark:text-neutral-400">
                  {{ $t('home.checkin.resourceCount', { count: numberFormatter.format(status.dailyPick.torrentCount) }) }}
                </span>
              </div>

              <div class="flex gap-3.5">
                <div class="relative h-32 w-22 shrink-0 overflow-hidden rounded-lg bg-neutral-200/80 shadow-sm dark:bg-neutral-800">
                  <img
                    v-if="status.dailyPick.posterUrl"
                    :src="status.dailyPick.posterUrl"
                    :alt="status.dailyPick.title"
                    class="size-full object-cover"
                  >
                  <div v-else class="flex size-full items-center justify-center text-neutral-400 dark:text-neutral-500">
                    <UIcon name="i-lucide-clapperboard" class="size-6" />
                  </div>
                </div>

                <div class="flex min-w-0 flex-1 flex-col justify-between">
                  <div>
                    <div class="flex flex-wrap items-center gap-1.5 text-xs">
                      <span v-if="pickTypeLabel" class="rounded bg-neutral-200/80 px-1.5 py-0.5 text-[11px] font-medium text-neutral-700 dark:bg-neutral-800 dark:text-neutral-200">
                        {{ pickTypeLabel }}
                      </span>
                      <span v-if="status.dailyPick.rating > 0" class="inline-flex items-center gap-0.5 rounded bg-amber-100/90 px-1.5 py-0.5 text-[11px] font-semibold text-amber-700 dark:bg-amber-950/70 dark:text-amber-300">
                        <UIcon name="i-lucide-star" class="size-3" />
                        <span>{{ status.dailyPick.rating.toFixed(1) }}</span>
                      </span>
                      <span v-if="status.dailyPick.year" class="text-[11px] text-neutral-400 dark:text-neutral-500">
                        {{ status.dailyPick.year }}
                      </span>
                    </div>
                    <h4 class="mt-1.5 line-clamp-2 text-sm font-semibold text-neutral-950 dark:text-white">
                      {{ status.dailyPick.title }}
                    </h4>
                    <p v-if="status.dailyPick.overview" class="mt-1 line-clamp-3 text-xs leading-5 text-neutral-500 dark:text-neutral-400">
                      {{ status.dailyPick.overview }}
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- 底部操作栏 -->
          <div class="flex items-center justify-end gap-2 border-t border-neutral-200/80 bg-neutral-50/50 px-5 py-3.5 dark:border-neutral-800 dark:bg-neutral-950/40">
            <UButton color="neutral" variant="outline" @click="() => { revealOpen = false }">
              {{ $t('home.checkin.modalClose') }}
            </UButton>
            <UButton
              v-if="status.dailyPick"
              color="primary"
              trailing-icon="i-lucide-arrow-right"
              :to="dailyPickLocation"
              @click="() => { revealOpen = false }"
            >
              {{ $t('home.checkin.viewTorrentAction') }}
            </UButton>
          </div>
        </div>
      </template>
    </UModal>
  </section>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import type { DailyCheckinStatusOut } from '~/composables/useEconomy'

const { t, locale } = useI18n()
const localePath = useLocalePath()
const toast = useToast()
const { user } = useAuth()
const economyApi = useEconomy()

const pending = ref(true)
const submitting = ref(false)
const revealOpen = ref(false)
const animatedReward = ref(0)
const status = ref<DailyCheckinStatusOut | null>(null)
let rewardRafId = 0

const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))

const confettiParticles = [
  { id: 1, style: { '--tx': '-110px', '--ty': '-55px', '--rot': '-35deg', '--delay': '0ms', '--color': '#f59e0b' } },
  { id: 2, style: { '--tx': '-78px', '--ty': '-88px', '--rot': '25deg', '--delay': '40ms', '--color': '#14b8a6' } },
  { id: 3, style: { '--tx': '-36px', '--ty': '-95px', '--rot': '-50deg', '--delay': '80ms', '--color': '#ec4899' } },
  { id: 4, style: { '--tx': '32px', '--ty': '-96px', '--rot': '40deg', '--delay': '60ms', '--color': '#6366f1' } },
  { id: 5, style: { '--tx': '76px', '--ty': '-82px', '--rot': '-20deg', '--delay': '30ms', '--color': '#f59e0b' } },
  { id: 6, style: { '--tx': '114px', '--ty': '-48px', '--rot': '55deg', '--delay': '70ms', '--color': '#10b981' } },
  { id: 7, style: { '--tx': '-96px', '--ty': '12px', '--rot': '65deg', '--delay': '100ms', '--color': '#38bdf8' } },
  { id: 8, style: { '--tx': '98px', '--ty': '16px', '--rot': '-60deg', '--delay': '90ms', '--color': '#f43f5e' } },
  { id: 9, style: { '--tx': '-58px', '--ty': '-36px', '--rot': '18deg', '--delay': '120ms', '--color': '#eab308' } },
  { id: 10, style: { '--tx': '58px', '--ty': '-38px', '--rot': '-28deg', '--delay': '110ms', '--color': '#2dd4bf' } }
]

const dateLabel = computed(() => {
  if (!status.value?.date) return ''
  const parts = status.value.date.split('-').map(Number)
  if (parts.length !== 3 || parts.some(Number.isNaN)) return status.value.date
  const dt = new Date(parts[0]!, parts[1]! - 1, parts[2]!)
  return new Intl.DateTimeFormat(locale.value, { month: 'short', day: 'numeric', weekday: 'short' }).format(dt)
})

const pickTypeLabel = computed(() => {
  const type = status.value?.dailyPick?.tmdbType
  if (type === 'tv') return t('home.checkin.typeTv')
  if (type === 'movie') return t('home.checkin.typeMovie')
  return ''
})

const dailyPickLocation = computed(() => {
  const pick = status.value?.dailyPick
  if (!pick) return localePath('/catalog/torrents')
  const query: Record<string, string> = { tmdbId: pick.tmdbId }
  if (pick.tmdbType === 'movie' || pick.tmdbType === 'tv') {
    query.tmdbType = pick.tmdbType
  }
  return { path: localePath('/catalog/torrents'), query }
})

onMounted(() => {
  void loadStatus()
})

onBeforeUnmount(() => {
  if (rewardRafId) {
    cancelAnimationFrame(rewardRafId)
  }
})

function animateRewardCount(target: number) {
  if (rewardRafId) {
    cancelAnimationFrame(rewardRafId)
  }
  if (!import.meta.client || target <= 0) {
    animatedReward.value = target
    return
  }
  const duration = 560
  const startTime = performance.now()
  const isInteger = Number.isInteger(target)

  const step = (now: number) => {
    const progress = Math.min(1, (now - startTime) / duration)
    const eased = 1 - Math.pow(1 - progress, 3)
    const current = target * eased
    animatedReward.value = isInteger ? Math.round(current) : Math.round(current * 100) / 100
    if (progress < 1) {
      rewardRafId = requestAnimationFrame(step)
    } else {
      animatedReward.value = target
      rewardRafId = 0
    }
  }
  animatedReward.value = 0
  rewardRafId = requestAnimationFrame(step)
}

async function loadStatus() {
  pending.value = true
  try {
    status.value = await economyApi.getDailyCheckin()
  } catch {
    status.value = null
  } finally {
    pending.value = false
  }
}

async function submitCheckin() {
  if (submitting.value || !status.value || status.value.checkedIn) return
  submitting.value = true
  try {
    const res = await economyApi.doDailyCheckin()
    status.value = res
    if (res.balanceAfter !== undefined && user.value?.stat) {
      user.value.stat.bonus = res.balanceAfter
    }
    revealOpen.value = true
    animateRewardCount(res.todayReward)
  } catch (error) {
    toast.add({
      title: error instanceof ApiError ? error.message : t('common.requestFailed'),
      color: 'error'
    })
    void loadStatus()
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.checkin-badge-pop {
  animation: checkin-pop 480ms cubic-bezier(0.22, 1, 0.36, 1) both;
}

.checkin-card-reveal {
  animation: checkin-rise 520ms cubic-bezier(0.22, 1, 0.36, 1) 140ms both;
}

.checkin-confetti {
  position: absolute;
  left: 50%;
  top: 44%;
  width: 7px;
  height: 7px;
  border-radius: 2px;
  background-color: var(--color);
  opacity: 0;
  animation: checkin-burst 880ms cubic-bezier(0.16, 1, 0.3, 1) var(--delay) forwards;
}

@keyframes checkin-pop {
  0% {
    opacity: 0;
    transform: scale(0.55) rotate(-12deg);
  }
  65% {
    opacity: 1;
    transform: scale(1.08) rotate(3deg);
  }
  100% {
    opacity: 1;
    transform: scale(1) rotate(0deg);
  }
}

@keyframes checkin-rise {
  0% {
    opacity: 0;
    transform: translateY(14px) scale(0.97);
  }
  100% {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

@keyframes checkin-burst {
  0% {
    opacity: 0;
    transform: translate(-50%, -50%) scale(0.4) rotate(0deg);
  }
  20% {
    opacity: 0.95;
  }
  100% {
    opacity: 0;
    transform: translate(calc(-50% + var(--tx)), calc(-50% + var(--ty))) scale(1.05) rotate(var(--rot));
  }
}

@media (prefers-reduced-motion: reduce) {
  .checkin-badge-pop,
  .checkin-card-reveal,
  .checkin-confetti {
    animation: none;
  }
}
</style>

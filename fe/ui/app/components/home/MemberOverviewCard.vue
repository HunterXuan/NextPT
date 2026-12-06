<template>
  <section class="app-card p-4">
    <div class="flex items-center justify-between gap-2">
      <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('home.member.mySite') }}</h2>
      <NuxtLink :to="localePath('/iam/users/me')" class="text-xs font-medium text-primary hover:underline">
        {{ $t('nav.user') }}
      </NuxtLink>
    </div>

    <div class="mt-3.5 flex items-center gap-3">
      <IamUserAvatar :id="user?.user.id" :username="user?.user.username" :avatar="user?.profile.avatar" size="lg" />
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-1.5">
          <p class="truncate text-sm font-semibold" :class="roleNameTextClass(user?.role, vipActive)">{{ user?.user.username || '-' }}</p>
          <UBadge v-if="user?.role.name" :color="roleBadgeColor(user.role)" variant="soft" size="xs">{{ user.role.name }}</UBadge>
          <UBadge v-if="vipActive" color="warning" variant="soft" size="xs">VIP</UBadge>
        </div>
        <p class="mt-0.5 truncate text-xs text-neutral-500 dark:text-neutral-400">#{{ user?.user.id || '-' }}</p>
      </div>
    </div>

    <div class="mt-4 grid grid-cols-2 gap-2">
      <div v-for="item in memberStatCards" :key="item.key" class="rounded-lg border border-neutral-200/80 bg-neutral-50/65 px-3 py-2.5 dark:border-neutral-800/80 dark:bg-neutral-950/50">
        <div class="flex items-center justify-between gap-2">
          <p class="text-xs text-neutral-500 dark:text-neutral-400">{{ item.label }}</p>
          <span class="flex size-5.5 shrink-0 items-center justify-center rounded-md" :class="item.iconClass">
            <UIcon :name="item.icon" class="size-3" />
          </span>
        </div>
        <p class="mt-1.5 truncate text-sm font-semibold tabular-nums" :class="item.valueClass || 'text-neutral-950 dark:text-white'">{{ item.value }}</p>
      </div>
    </div>

    <NuxtLink
      v-if="claimableTaskCount > 0"
      :to="localePath('/site/tasks')"
      class="mt-3 flex items-center justify-between gap-2 rounded-lg border border-amber-200/80 bg-amber-50/75 px-3 py-2 text-xs transition hover:bg-amber-50 dark:border-amber-500/25 dark:bg-amber-500/10 dark:hover:bg-amber-500/15"
    >
      <span class="inline-flex min-w-0 items-center gap-1.5 font-medium text-amber-800 dark:text-amber-200">
        <UIcon name="i-lucide-gift" class="size-3.5 shrink-0 text-amber-600 dark:text-amber-300" />
        <span class="truncate">{{ $t('home.member.claimableTasksHint', { count: numberFormatter.format(claimableTaskCount) }) }}</span>
      </span>
      <UIcon name="i-lucide-chevron-right" class="size-3.5 shrink-0 text-amber-600 dark:text-amber-300" />
    </NuxtLink>

    <div class="mt-4 border-t border-neutral-200/80 pt-3.5 dark:border-neutral-800/80">
      <h3 class="text-xs font-medium text-neutral-500 dark:text-neutral-400">{{ $t('home.member.quickActions') }}</h3>
      <div class="mt-2.5 grid grid-cols-2 gap-2">
        <NuxtLink
          v-for="action in memberActions"
          :key="action.to"
          :to="localePath(action.to)"
          class="rounded-lg border border-neutral-200/80 bg-white px-2.5 py-2 text-xs transition hover:border-primary/35 hover:bg-primary-50/40 dark:border-neutral-800 dark:bg-neutral-900/70 dark:hover:border-primary/40 dark:hover:bg-primary-950/25"
        >
          <div class="flex items-center gap-2">
            <span class="flex size-7 shrink-0 items-center justify-center rounded-md" :class="action.iconClass">
              <UIcon :name="action.icon" class="size-3.5" />
            </span>
            <span class="min-w-0 flex-1 truncate font-medium text-neutral-700 dark:text-neutral-200">{{ action.title }}</span>
          </div>
        </NuxtLink>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { formatBytes } from '~/utils/format'
import { isVipActive, roleBadgeColor, roleNameTextClass, shareRatioToneClass } from '~/utils/ptVisual'

defineProps<{
  claimableTaskCount: number
}>()

const { t, locale } = useI18n()
const localePath = useLocalePath()
const { user } = useAuth()

const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const vipActive = computed(() => isVipActive(user.value?.user.vipUntil))

const memberActions = computed(() => [
  {
    title: t('home.member.actions.catalog.title'),
    to: '/catalog/torrents',
    icon: 'i-lucide-library',
    iconClass: 'bg-primary-100 text-primary-700 dark:bg-primary-950 dark:text-primary-300'
  },
  {
    title: t('home.member.actions.upload.title'),
    to: '/catalog/torrents/upload',
    icon: 'i-lucide-upload',
    iconClass: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300'
  },
  {
    title: t('home.member.actions.forum.title'),
    to: '/forum',
    icon: 'i-lucide-messages-square',
    iconClass: 'bg-cyan-100 text-cyan-700 dark:bg-cyan-950 dark:text-cyan-300'
  },
  {
    title: t('home.member.actions.profile.title'),
    to: '/iam/users/me',
    icon: 'i-lucide-user-round',
    iconClass: 'bg-amber-100 text-amber-700 dark:bg-amber-950 dark:text-amber-300'
  }
])

const memberStatCards = computed(() => {
  const stats = user.value?.stat

  return [
    {
      key: 'uploaded',
      label: t('home.member.stats.uploaded'),
      value: formatBytes(stats?.uploaded),
      icon: 'i-lucide-upload',
      iconClass: 'bg-emerald-50 text-emerald-600 dark:bg-emerald-500/15 dark:text-emerald-300',
      valueClass: 'text-emerald-700 dark:text-emerald-300'
    },
    {
      key: 'downloaded',
      label: t('home.member.stats.downloaded'),
      value: formatBytes(stats?.downloaded),
      icon: 'i-lucide-download',
      iconClass: 'bg-sky-50 text-sky-600 dark:bg-sky-500/15 dark:text-sky-300',
      valueClass: 'text-sky-700 dark:text-sky-300'
    },
    {
      key: 'ratio',
      label: t('home.member.stats.ratio'),
      value: formatRatio(stats?.shareRatio),
      icon: 'i-lucide-scale',
      iconClass: 'bg-teal-50 text-teal-600 dark:bg-teal-500/15 dark:text-teal-300',
      valueClass: shareRatioToneClass(stats?.shareRatio, stats?.downloaded)
    },
    {
      key: 'bonus',
      label: t('home.member.stats.bonus'),
      value: numberFormatter.value.format(Number(stats?.bonus || 0)),
      icon: 'i-lucide-coins',
      iconClass: 'bg-amber-50 text-amber-600 dark:bg-amber-500/15 dark:text-amber-300',
      valueClass: 'text-amber-700 dark:text-amber-300'
    }
  ]
})

function formatRatio(value?: number | null) {
  const ratio = Number(value || 0)
  return Number.isFinite(ratio) ? ratio.toFixed(2) : '-'
}
</script>

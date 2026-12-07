<template>
  <section class="app-banner flex flex-col gap-3 px-4 py-3 sm:px-5 md:flex-row md:items-center md:justify-between">
    <div class="flex min-w-0 items-center gap-2.5">
      <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary-50 text-primary-600 dark:bg-primary-950/60 dark:text-primary-300">
        <UIcon name="i-lucide-user-round" class="size-4" />
      </span>
      <h1 class="truncate text-base font-semibold text-neutral-950 dark:text-white">{{ $t('nav.user') }}</h1>
    </div>

    <nav class="flex flex-wrap items-center gap-1 rounded-lg border border-neutral-200/80 bg-white/80 p-1 dark:border-neutral-800 dark:bg-neutral-950/60" :aria-label="$t('nav.user')">
      <NuxtLink
        v-for="tab in tabs"
        :key="tab.to"
        :to="localePath(tab.to)"
        class="inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
        :class="tab.active
          ? 'app-selected'
          : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
        :aria-current="tab.active ? 'page' : undefined"
      >
        <UIcon :name="tab.icon" class="size-3.5 shrink-0" />
        <span>{{ tab.label }}</span>
      </NuxtLink>
    </nav>
  </section>
</template>

<script setup lang="ts">
const { t } = useI18n()
const localePath = useLocalePath()
const route = useRoute()

const tabs = computed(() => {
  const overviewPath = localePath('/iam/users/me')
  const activityPath = localePath('/iam/users/me/activity')
  const bonusPath = localePath('/iam/users/me/bonus')
  const settingsPath = localePath('/iam/users/me/settings')
  return [
    {
      label: t('user.nav.overview'),
      to: '/iam/users/me',
      icon: 'i-lucide-user-round',
      active: route.path === overviewPath
    },
    {
      label: t('user.nav.activity'),
      to: '/iam/users/me/activity',
      icon: 'i-lucide-chart-line',
      active: route.path === activityPath || route.path.startsWith(`${activityPath}/`)
    },
    {
      label: t('user.nav.bonus'),
      to: '/iam/users/me/bonus',
      icon: 'i-lucide-coins',
      active: route.path === bonusPath || route.path.startsWith(`${bonusPath}/`)
    },
    {
      label: t('user.nav.settings'),
      to: '/iam/users/me/settings',
      icon: 'i-lucide-settings',
      active: route.path === settingsPath || route.path.startsWith(`${settingsPath}/`)
    }
  ]
})
</script>

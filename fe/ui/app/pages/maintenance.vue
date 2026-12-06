<template>
  <div class="app-community-canvas flex min-h-screen flex-col text-neutral-950 antialiased dark:text-white">
    <header class="w-full">
      <div class="mx-auto flex h-16 max-w-6xl items-center justify-between px-4 sm:px-6">
        <div class="inline-flex min-w-0 items-center gap-2.5">
          <AppLogo small />
          <span class="truncate text-[15px] font-semibold text-neutral-900 dark:text-white">{{ siteName }}</span>
        </div>

        <div class="flex shrink-0 items-center gap-1 rounded-lg border border-neutral-200/80 bg-white/80 p-1 shadow-2xs backdrop-blur dark:border-neutral-800/80 dark:bg-neutral-900/75">
          <AppLocaleSwitcher />
          <AppThemeToggle />
        </div>
      </div>
    </header>

    <main class="flex flex-1 items-center justify-center px-4 py-10 sm:px-6">
      <section class="app-card mx-auto w-full max-w-md overflow-hidden">
        <div class="border-b border-amber-200/70 bg-amber-50/65 px-6 py-5 sm:px-7 dark:border-amber-500/20 dark:bg-amber-500/10">
          <div class="flex items-center gap-3.5">
            <span class="flex size-10 shrink-0 items-center justify-center rounded-xl border border-amber-200/80 bg-white/85 text-amber-600 dark:border-amber-500/25 dark:bg-amber-500/15 dark:text-amber-300">
              <UIcon name="i-lucide-wrench" class="size-5" />
            </span>
            <h1 class="text-lg font-semibold text-neutral-950 dark:text-white">{{ $t('site.maintenance.title') }}</h1>
          </div>
        </div>

        <div class="bg-white/95 px-6 py-6 sm:px-7 dark:bg-neutral-900/90">
          <p class="whitespace-pre-line text-sm leading-6 text-neutral-600 dark:text-neutral-300">{{ message }}</p>

          <div class="mt-6 flex flex-wrap items-center gap-2.5">
            <UButton color="primary" icon="i-lucide-refresh-cw" @click="retry">
              {{ $t('site.maintenance.retry') }}
            </UButton>
            <UButton color="neutral" variant="outline" icon="i-lucide-house" @click="goHome">
              {{ $t('site.maintenance.backHome') }}
            </UButton>
          </div>
        </div>
      </section>
    </main>

    <footer class="w-full py-5">
      <p class="text-center text-xs text-neutral-400 tabular-nums dark:text-neutral-500">
        © {{ year }} {{ siteName }}
      </p>
    </footer>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: false })

const route = useRoute()
const { t } = useI18n()
const { siteName } = useSiteBranding()
const year = new Date().getFullYear()

const message = computed(() => {
  const value = route.query.message
  if (typeof value === 'string' && value.trim()) return value.trim()
  return t('site.maintenance.defaultMessage')
})

const returnTo = computed(() => {
  const value = route.query.returnTo
  if (typeof value !== 'string' || !value.startsWith('/') || value.startsWith('//') || value.startsWith('/maintenance')) {
    return '/'
  }
  return value
})

function retry() {
  window.location.assign(returnTo.value)
}

function goHome() {
  window.location.assign('/')
}

useHead(() => ({ title: t('site.maintenance.title') }))
</script>

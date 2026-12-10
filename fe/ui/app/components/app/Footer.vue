<template>
  <footer
    class="app-glass-footer w-full border-t border-neutral-200/75 dark:border-neutral-800/80"
    :class="[
      compact ? 'mt-4' : '',
      hasBackground ? '' : (compact ? 'bg-white/60 dark:bg-neutral-950/65' : 'bg-neutral-50/70 dark:bg-neutral-950/65')
    ]"
  >
    <div
      class="mx-auto flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between"
      :class="compact ? 'max-w-[1440px] px-3 py-6 sm:px-4 lg:px-6' : 'max-w-7xl px-4 py-7 sm:px-6 lg:px-8'"
    >
      <NuxtLink
        :to="localePath('/')"
        class="group flex min-w-0 items-center gap-3 self-start rounded-md outline-none focus-visible:ring-2 focus-visible:ring-primary/50 sm:self-auto"
      >
        <AppLogo small />
        <div class="min-w-0">
          <p class="truncate text-sm font-semibold text-neutral-900 transition-colors group-hover:text-primary dark:text-white dark:group-hover:text-primary">{{ siteName }}</p>
          <p class="mt-0.5 truncate text-xs text-neutral-500 dark:text-neutral-400">{{ $t('footer.tagline') }}</p>
        </div>
      </NuxtLink>

      <div class="flex shrink-0 items-center gap-2 text-xs text-neutral-400 tabular-nums dark:text-neutral-500">
        <span>© {{ year }}</span>
        <span class="text-neutral-300 dark:text-neutral-700">&middot;</span>
        <span>
          Powered by
          <a
            href="https://github.com/HunterXuan/NextPT"
            target="_blank"
            rel="noopener noreferrer"
            class="font-medium text-neutral-500 underline decoration-neutral-300/80 underline-offset-4 transition-colors hover:text-primary hover:decoration-primary dark:text-neutral-400 dark:decoration-neutral-700 dark:hover:text-primary dark:hover:decoration-primary"
          >NextPT</a>
        </span>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
defineProps<{
  compact?: boolean
}>()

const localePath = useLocalePath()
const { siteName } = useSiteBranding()
const { hasBackground } = useSiteBackground()
const year = new Date().getFullYear()
</script>

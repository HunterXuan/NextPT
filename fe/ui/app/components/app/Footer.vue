<template>
  <footer
    class="border-t border-neutral-200/80 dark:border-neutral-800/80"
    :class="compact ? 'bg-white/50 dark:bg-neutral-950/50' : 'bg-neutral-50/70 dark:bg-neutral-950'"
  >
    <div
      class="mx-auto flex flex-col gap-3 text-sm text-neutral-500 sm:flex-row sm:items-center sm:justify-between dark:text-neutral-400"
      :class="compact ? 'max-w-[1440px] px-3 py-4 sm:px-4 lg:px-6' : 'max-w-7xl px-4 py-8 sm:px-6 lg:px-8'"
    >
      <div class="flex items-center gap-2.5">
        <AppLogo small />
        <div>
          <p class="text-sm font-semibold text-neutral-900 dark:text-white">{{ siteName }}</p>
          <p v-if="!compact" class="text-xs">{{ $t('footer.tagline') }}</p>
        </div>
      </div>

      <p class="text-xs">Copyright © {{ year }} {{ siteName }}</p>
    </div>
  </footer>
</template>

<script setup lang="ts">
defineProps<{
  compact?: boolean
}>()

const { siteName } = useSiteBranding()
const year = new Date().getFullYear()
</script>

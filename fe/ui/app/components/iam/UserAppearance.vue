<script setup lang="ts">
import { siteThemes } from '~/utils/siteTheme'

const { t } = useI18n()
const { preference, defaultTheme, setTheme } = useSiteTheme()
const colorMode = useColorMode()
const activeThemeId = computed(() => preference.value === 'default' ? defaultTheme.value : preference.value)
const modes = [
  { value: 'light', icon: 'i-lucide-sun' },
  { value: 'dark', icon: 'i-lucide-moon' },
  { value: 'system', icon: 'i-lucide-monitor' }
]
</script>

<template>
  <section class="app-card overflow-hidden">
    <div class="border-b border-neutral-200/80 px-5 py-4 dark:border-neutral-800/80">
      <h2 class="text-base font-semibold text-neutral-950 dark:text-white">{{ t('appearance.title') }}</h2>
      <p class="mt-1 text-sm text-neutral-500 dark:text-neutral-400">{{ t('appearance.description') }}</p>
    </div>

    <div class="p-5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h3 class="text-sm font-medium text-neutral-900 dark:text-neutral-100">{{ t('appearance.palette') }}</h3>
        <UButton
          icon="i-lucide-rotate-ccw"
          color="neutral"
          variant="ghost"
          size="sm"
          :disabled="preference === 'default'"
          @click="setTheme('default')"
        >{{ t('appearance.siteDefault', { name: t(`appearance.themes.${defaultTheme}`) }) }}</UButton>
      </div>

      <div class="mt-3 grid grid-cols-2 gap-3 lg:grid-cols-4" role="group" :aria-label="t('appearance.palette')">
        <button
          v-for="theme in siteThemes"
          :key="theme.id"
          type="button"
          class="relative flex min-h-16 items-center gap-3 rounded-lg border px-3 py-3 text-left transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
          :class="activeThemeId === theme.id
            ? 'border-primary bg-primary/5'
            : 'border-neutral-200/80 hover:bg-neutral-50/80 dark:border-neutral-800 dark:hover:bg-neutral-800/50'"
          :aria-pressed="activeThemeId === theme.id"
          @click="setTheme(theme.id)"
        >
          <span class="size-7 shrink-0 rounded-full ring-1 ring-black/10 dark:ring-white/10" :style="{ backgroundColor: theme.swatch }" />
          <span class="text-sm font-medium text-neutral-900 dark:text-white">{{ t(`appearance.themes.${theme.id}`) }}</span>
          <UIcon v-if="activeThemeId === theme.id" name="i-lucide-check" class="ml-auto size-4 shrink-0 text-primary" />
        </button>
      </div>

      <div class="mt-6 border-t border-neutral-200/80 pt-5 dark:border-neutral-800/80">
        <h3 class="mb-3 text-sm font-medium text-neutral-900 dark:text-neutral-100">{{ t('appearance.mode') }}</h3>
        <ClientOnly>
          <div class="inline-flex w-fit flex-wrap gap-1 rounded-lg border border-neutral-200/80 bg-neutral-50/80 p-1 dark:border-neutral-800 dark:bg-neutral-950/60" role="group" :aria-label="t('appearance.mode')">
            <button
              v-for="mode in modes"
              :key="mode.value"
              type="button"
              class="flex items-center gap-2 rounded-md px-3 py-1.5 text-sm font-medium transition-colors focus-visible:outline-2 focus-visible:outline-primary"
              :class="colorMode.preference === mode.value
                ? 'app-selected'
                : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
              :aria-pressed="colorMode.preference === mode.value"
              @click="colorMode.preference = mode.value"
            >
              <UIcon :name="mode.icon" class="size-4" />
              {{ t(`appearance.modes.${mode.value}`) }}
            </button>
          </div>
          <template #fallback><div class="h-10" /></template>
        </ClientOnly>
      </div>
    </div>
  </section>
</template>

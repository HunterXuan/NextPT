<template>
  <div class="app-community-canvas relative flex min-h-screen flex-col text-neutral-950 antialiased dark:text-white">
    <header class="relative z-10 w-full">
      <div class="mx-auto flex h-16 max-w-6xl items-center justify-between px-4 sm:px-6">
        <NuxtLink
          :to="localePath('/')"
          class="group inline-flex min-w-0 items-center gap-2.5 rounded-md outline-none focus-visible:ring-2 focus-visible:ring-primary/50"
        >
          <AppLogo small />
          <span class="truncate text-[15px] font-semibold text-neutral-900 transition-colors group-hover:text-primary dark:text-white dark:group-hover:text-primary">
            {{ siteName }}
          </span>
        </NuxtLink>

        <div class="flex shrink-0 items-center gap-1 rounded-lg border border-neutral-200/80 bg-white/80 p-1 shadow-2xs backdrop-blur dark:border-neutral-800/80 dark:bg-neutral-900/75">
          <AppLocaleSwitcher />
          <AppThemeToggle />
        </div>
      </div>
    </header>

    <main class="relative z-10 flex flex-1 items-center justify-center px-4 py-6 sm:px-6 lg:py-10">
      <slot />
    </main>

    <footer class="relative z-10 w-full py-5">
      <p class="text-center text-xs text-neutral-500 tabular-nums dark:text-neutral-400">
        © {{ year }} {{ siteName }}
      </p>
    </footer>
  </div>
</template>

<script setup lang="ts">
const localePath = useLocalePath()
const { siteName } = useSiteBranding()
const year = new Date().getFullYear()
</script>

<template>
  <header class="sticky top-0 z-50 border-b border-neutral-200/75 bg-white/86 backdrop-blur-md dark:border-neutral-800/80 dark:bg-neutral-950/84">
    <div class="mx-auto flex h-15 max-w-7xl items-center justify-between px-4 sm:px-6 lg:px-8">
      <NuxtLink :to="localePath('/')" class="mr-3 flex min-w-0 items-center gap-2.5" :aria-label="siteName">
        <AppLogo small />
        <span class="truncate text-[15px] font-semibold tracking-normal text-neutral-950 dark:text-white">{{ siteName }}</span>
      </NuxtLink>

      <div class="flex shrink-0 items-center gap-1.5">
        <AppLocaleSwitcher />

        <AppThemeToggle />

        <UButton
          class="hidden sm:inline-flex"
          color="neutral"
          variant="ghost"
          :to="localePath('/login')"
        >
          {{ $t('auth.login.action') }}
        </UButton>
        <UButton
          color="primary"
          variant="solid"
          :to="localePath('/register')"
        >
          {{ $t('auth.register.action') }}
        </UButton>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
const { siteName } = useSiteBranding()
const localePath = useLocalePath()
</script>

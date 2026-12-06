<template>
  <AppCommunityShell v-if="isLoggedIn">
    <slot />
  </AppCommunityShell>

  <div v-else class="app-community-canvas flex min-h-screen flex-col text-neutral-950 antialiased dark:text-white">
    <AppHeader />
    <main class="flex-1">
      <slot />
    </main>
    <AppFooter />
  </div>
</template>

<script setup lang="ts">
const { isLoggedIn } = useAuth()
</script>

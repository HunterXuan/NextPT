<template>
  <AppCommunityShell v-if="isLoggedIn">
    <slot />
  </AppCommunityShell>

  <div
    v-else
    class="app-community-canvas relative flex min-h-screen flex-col text-neutral-950 antialiased dark:text-white"
  >
    <AppHeader />
    <main class="relative z-10 flex-1">
      <slot />
    </main>
    <AppFooter class="relative z-10" />
  </div>
</template>

<script setup lang="ts">
const { isLoggedIn } = useAuth()
</script>

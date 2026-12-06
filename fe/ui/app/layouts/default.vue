<template>
  <AppCommunityShell v-if="isLoggedIn">
    <slot />
  </AppCommunityShell>

  <div v-else class="min-h-screen bg-white text-neutral-950 antialiased dark:bg-neutral-950 dark:text-white">
    <AppHeader />
    <main>
      <slot />
    </main>
    <AppFooter />
  </div>
</template>

<script setup lang="ts">
const { isLoggedIn } = useAuth()
</script>

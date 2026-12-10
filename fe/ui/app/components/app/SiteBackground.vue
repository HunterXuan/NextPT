<template>
  <div
    v-if="hasBackground"
    class="pointer-events-none fixed inset-0 z-0 overflow-hidden select-none"
    aria-hidden="true"
  >
    <img
      v-if="!loadFailed"
      :src="activeUrl"
      alt=""
      referrerpolicy="no-referrer"
      class="h-full w-full object-cover object-center transition-[filter] duration-200"
      :class="{ 'brightness-[0.72]': shouldDimInDark }"
      @error="loadFailed = true"
    >
  </div>
</template>

<script setup lang="ts">
const { activeUrl, hasBackground, shouldDimInDark } = useSiteBackground()

const loadFailed = ref(false)

watch(activeUrl, () => {
  loadFailed.value = false
})
</script>

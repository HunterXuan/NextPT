<template>
  <span class="inline-flex shrink-0 items-center justify-center" :class="sizeClass" aria-hidden="true">
    <template v-for="variant in variants" :key="variant.key">
      <img
        v-if="variant.src"
        :src="variant.src"
        alt=""
        class="h-full w-full object-contain"
        :class="variant.class"
        @error="failed[variant.src] = true"
      >
      <span
        v-else
        class="h-full w-full items-center justify-center shadow-xs"
        :class="[
          resolvedSize === 'xs' ? 'rounded-md' : 'rounded-lg',
          variant.class,
          variant.key === 'dark' ? 'app-logo-mark-dark' : 'app-logo-mark'
        ]"
      >
        <UIcon name="i-lucide-radio-tower" :class="iconClass" />
      </span>
    </template>
  </span>
</template>

<script setup lang="ts">
const props = defineProps<{ small?: boolean; size?: 'xs' | 'sm' | 'md'; dark?: boolean }>()
const { siteLogo, siteLogoDark } = useSiteBranding()
const failed = reactive<Record<string, boolean>>({})
const resolvedSize = computed<'xs' | 'sm' | 'md'>(() => props.size || (props.small ? 'sm' : 'md'))
const sizeClass = computed(() => {
  if (resolvedSize.value === 'xs') return 'size-5'
  if (resolvedSize.value === 'sm') return 'size-8'
  return 'size-9'
})
const iconClass = computed(() => {
  if (resolvedSize.value === 'xs') return 'size-3'
  if (resolvedSize.value === 'sm') return 'size-4'
  return 'size-5'
})
const lightSource = computed(() => failed[siteLogo.value] ? '' : siteLogo.value)
const darkSource = computed(() => siteLogoDark.value && !failed[siteLogoDark.value] ? siteLogoDark.value : lightSource.value)
const variants = computed(() => props.dark
  ? [{ key: 'dark', src: darkSource.value, class: 'flex' }]
  : [
      { key: 'light', src: lightSource.value, class: 'flex dark:hidden' },
      { key: 'dark', src: darkSource.value, class: 'hidden dark:flex' }
    ])
</script>

<template>
  <div
    class="relative block shrink-0 overflow-hidden select-none"
    :class="[containerClass, hasImage ? 'bg-neutral-100 dark:bg-neutral-900' : 'bg-gradient-to-br from-slate-100 via-slate-50 to-slate-200/95 dark:from-neutral-900 dark:via-neutral-900 dark:to-neutral-950']"
  >
    <img
      v-if="hasImage"
      :src="normalizedSrc"
      :alt="alt"
      loading="lazy"
      referrerpolicy="no-referrer"
      class="absolute inset-0 h-full w-full object-cover object-center"
      :class="imgClass"
      @error="failed = true"
    >
    <div v-else class="absolute inset-0 overflow-hidden">
      <!-- Subtle primary-tinted radial glow + minimal geometric grid -->
      <div class="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_50%_20%,color-mix(in_srgb,var(--ui-primary)_22%,transparent),transparent_68%)] dark:bg-[radial-gradient(circle_at_50%_20%,color-mix(in_srgb,var(--ui-primary)_24%,transparent),transparent_70%)]" />
      <div class="pointer-events-none absolute inset-0 opacity-[0.42] [background-image:radial-gradient(currentColor_0.75px,transparent_0.75px)] [background-size:12px_12px] text-slate-400/60 dark:text-neutral-600/55" />

      <div class="relative flex h-full w-full flex-col items-center justify-center gap-2 px-2 text-center">
        <span
          class="flex items-center justify-center border border-slate-200 bg-white/90 text-primary shadow-xs dark:border-neutral-700/80 dark:bg-neutral-900/85"
          :class="badgeBoxClass"
        >
          <UIcon name="i-lucide-layers" :class="iconClass" />
        </span>
        <span
          v-if="showFallbackLabel && categoryLabel"
          class="line-clamp-1 max-w-full rounded-full border border-neutral-200/80 bg-white/80 px-2.5 py-0.5 text-[10px] font-medium tracking-wide text-neutral-600 dark:border-neutral-700/80 dark:bg-neutral-900/80 dark:text-neutral-300"
        >
          {{ categoryLabel }}
        </span>
      </div>
    </div>
    <slot />
  </div>
</template>

<script setup lang="ts">
const props = withDefaults(defineProps<{
  src?: string | null
  alt?: string
  categoryLabel?: string
  size?: 'xs' | 'sm' | 'md' | 'lg'
  showFallbackLabel?: boolean
  containerClass?: string
  imgClass?: string
}>(), {
  src: '',
  alt: '',
  categoryLabel: '',
  size: 'md',
  showFallbackLabel: false,
  containerClass: '',
  imgClass: ''
})

const failed = ref(false)

const normalizedSrc = computed(() => String(props.src || '').trim())
const hasImage = computed(() => Boolean(normalizedSrc.value && !failed.value))

watch(normalizedSrc, () => {
  failed.value = false
})

const badgeBoxClass = computed(() => {
  if (props.size === 'xs') return 'size-6 rounded-md'
  if (props.size === 'sm') return 'size-8 rounded-lg'
  if (props.size === 'lg') return 'size-14 rounded-2xl'
  return 'size-11 rounded-xl'
})

const iconClass = computed(() => {
  if (props.size === 'xs') return 'size-3.5'
  if (props.size === 'sm') return 'size-4'
  if (props.size === 'lg') return 'size-6'
  return 'size-5'
})
</script>

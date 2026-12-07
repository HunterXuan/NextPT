<template>
  <nav
    class="app-sticky-rail hidden lg:sticky lg:flex lg:items-center lg:justify-center"
    :aria-label="$t('catalog.torrents.detail.navigation.title')"
  >
    <div class="relative flex min-h-56 w-full justify-center">
      <div class="absolute inset-y-0 left-1/2 w-px -translate-x-1/2 bg-neutral-200 dark:bg-neutral-800" />
      <div class="relative z-10 flex flex-col items-center gap-2">
        <UTooltip
          v-for="item in items"
          :key="item.id"
          :text="item.label"
          :content="{ side: 'left', sideOffset: 10 }"
          :delay-duration="120"
        >
          <button
            type="button"
            :class="buttonClass(item.id)"
            :aria-label="item.label"
            :aria-current="activeId === item.id ? 'location' : undefined"
            @click="$emit('select', item.id)"
          >
            <UIcon :name="item.icon" class="size-4" />
          </button>
        </UTooltip>
      </div>
    </div>
  </nav>
</template>

<script setup lang="ts">
export interface TorrentSectionNavItem {
  id: string
  icon: string
  label: string
}

const props = defineProps<{
  items: TorrentSectionNavItem[]
  activeId: string
}>()

defineEmits<{
  select: [id: string]
}>()

function buttonClass(id: string) {
  const base = 'flex size-9 items-center justify-center rounded-full border text-neutral-400 shadow-sm transition focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-200 dark:focus-visible:ring-primary-900'
  if (props.activeId === id) {
    return `${base} border-primary-200 bg-primary-50 text-primary-600 shadow-primary-950/5 dark:border-primary-900 dark:bg-primary-950 dark:text-primary-300`
  }
  return `${base} border-neutral-200 bg-white hover:border-primary-200 hover:bg-primary-50 hover:text-primary-600 dark:border-neutral-800 dark:bg-neutral-900 dark:hover:border-primary-900 dark:hover:bg-primary-950 dark:hover:text-primary-300`
}
</script>

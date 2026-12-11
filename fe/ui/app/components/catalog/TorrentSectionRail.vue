<template>
  <nav
    class="app-sticky-rail hidden lg:sticky lg:flex lg:items-start lg:justify-center"
    :aria-label="$t('catalog.torrents.detail.navigation.title')"
  >
    <div class="app-card flex flex-col items-center gap-1 rounded-full p-1">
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
  const base = 'flex size-8 items-center justify-center rounded-full transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-primary/40'
  if (props.activeId === id) {
    return `${base} app-selected`
  }
  return `${base} text-neutral-400 hover:bg-neutral-100/90 hover:text-neutral-900 dark:text-neutral-500 dark:hover:bg-neutral-800/80 dark:hover:text-white`
}
</script>

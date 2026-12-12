<template>
  <section v-if="items.length > 0" id="torrent-related" class="app-card scroll-mt-24 overflow-hidden">
    <div class="flex items-center justify-between gap-3 border-b border-neutral-200/80 px-4 py-3 dark:border-neutral-800/80">
      <div class="flex min-w-0 items-center gap-2">
        <UIcon name="i-lucide-layers" class="size-4 shrink-0 text-primary" />
        <h2 class="truncate text-sm font-semibold text-neutral-950 dark:text-white">
          {{ $t('catalog.torrents.detail.related.title') }}
        </h2>
      </div>
      <UBadge color="neutral" variant="soft" size="sm">
        {{ $t('catalog.torrents.detail.related.count', { count: numberFormatter.format(items.length) }) }}
      </UBadge>
    </div>

    <div class="divide-y divide-neutral-200/70 dark:divide-neutral-800/80">
      <article
        v-for="item in items"
        :key="item.id"
        class="flex flex-col gap-2 px-4 py-2.5 transition-colors even:bg-neutral-50/75 hover:bg-primary/[0.04] sm:flex-row sm:items-center sm:justify-between sm:gap-4 dark:even:bg-neutral-800/25 dark:hover:bg-primary/[0.08]"
      >
        <div class="min-w-0 flex-1">
          <div v-if="promoBadge(item) || item.tags?.length" class="mb-1 flex flex-wrap items-center gap-1">
            <span
              v-if="promoBadge(item)"
              class="inline-flex h-4.5 shrink-0 items-center rounded-full px-1.5 text-[10px] font-semibold leading-none"
              :class="promoBadge(item)!.class"
            >
              {{ promoBadge(item)!.label }}
            </span>
            <span
              v-for="tag in (item.tags || []).slice(0, 4)"
              :key="tag.id"
              class="inline-flex h-4.5 shrink-0 items-center rounded px-1.5 text-[10px] font-medium leading-none"
              :class="tagGroupPillClass(tag.groupId)"
            >
              {{ tagName(tag) }}
            </span>
          </div>

          <NuxtLink
            :to="localePath(`/catalog/torrents/${item.id}`)"
            class="block truncate text-sm font-medium text-neutral-950 transition-colors hover:text-primary-700 dark:text-white dark:hover:text-primary-300"
            :title="item.name || `#${item.id}`"
          >
            {{ item.name || `#${item.id}` }}
          </NuxtLink>
          <p v-if="item.subTitle" class="mt-0.5 truncate text-xs text-neutral-500 dark:text-neutral-400">
            {{ item.subTitle }}
          </p>
        </div>

        <div class="flex shrink-0 items-center gap-3 text-xs tabular-nums">
          <span class="font-medium text-neutral-700 dark:text-neutral-200">{{ formatBytes(item.size) }}</span>
          <span class="inline-flex items-center gap-0.5 font-medium" :class="item.seeders > 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-neutral-400 dark:text-neutral-500'" :title="$t('catalog.torrents.table.seeders')">
            <UIcon name="i-lucide-arrow-up" class="size-3" />
            {{ numberFormatter.format(item.seeders) }}
          </span>
          <span class="inline-flex items-center gap-0.5 font-medium" :class="item.leechers > 0 ? 'text-sky-600 dark:text-sky-400' : 'text-neutral-400 dark:text-neutral-500'" :title="$t('catalog.torrents.table.leechers')">
            <UIcon name="i-lucide-arrow-down" class="size-3" />
            {{ numberFormatter.format(item.leechers) }}
          </span>
          <span class="hidden text-neutral-400 sm:inline dark:text-neutral-500" :title="formatDateTime(item.createdAt, locale)">
            {{ formatRelativeDateTime(item.createdAt, locale) }}
          </span>
        </div>
      </article>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { CatalogTagItem, TorrentRelatedItem } from '~/composables/useCatalogTorrents'
import { formatBytes, formatDateTime, formatRelativeDateTime, localizeI18nName } from '~/utils/format'
import { tagGroupPillClass, torrentPromotionBadgeClass } from '~/utils/ptVisual'

defineProps<{
  items: TorrentRelatedItem[]
}>()

const { t, locale } = useI18n()
const localePath = useLocalePath()
const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))

function tagName(tag: CatalogTagItem) {
  return localizeI18nName(tag.name, locale.value, tag.value)
}

function promoBadge(item: TorrentRelatedItem) {
  if (!item.spState || item.spState <= 0) return null
  const label = t(`catalog.torrents.status.promotion.${item.spState}`)
  if (!label) return null
  return {
    label,
    class: torrentPromotionBadgeClass(item.spState)
  }
}
</script>

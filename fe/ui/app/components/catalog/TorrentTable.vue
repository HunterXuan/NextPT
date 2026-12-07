<template>
  <section class="app-card overflow-hidden">
    <div
      class="hidden items-center gap-2 border-b border-neutral-200/80 bg-neutral-50/80 px-3 py-2 text-xs font-semibold text-neutral-500 lg:grid dark:border-neutral-800 dark:bg-neutral-950/50 dark:text-neutral-400"
      :class="gridColsClass"
    >
      <span>{{ $t('catalog.torrents.table.category') }}</span>
      <span>{{ $t('catalog.torrents.table.torrent') }}</span>
      <span class="text-right">{{ $t('catalog.torrents.table.size') }}</span>
      <span class="text-right tabular-nums">{{ $t('catalog.torrents.table.seeders') }}</span>
      <span class="text-right tabular-nums">{{ $t('catalog.torrents.table.leechers') }}</span>
      <span class="text-right tabular-nums">{{ $t('catalog.torrents.table.completed') }}</span>
      <span class="text-right">{{ $t('catalog.torrents.table.createdAt') }}</span>
      <span class="text-center">{{ $t('catalog.torrents.table.uploader') }}</span>
      <span class="text-center">{{ $t('catalog.torrents.table.actions') }}</span>
    </div>

    <div v-if="pending && torrents.length === 0" class="divide-y divide-neutral-200/80 dark:divide-neutral-800/80">
      <div
        v-for="index in 8"
        :key="index"
        class="grid gap-2 px-3 py-2.5 lg:items-center"
        :class="gridColsClass"
      >
        <div class="h-5 w-16 animate-pulse rounded-full bg-neutral-100 dark:bg-neutral-800/70" />
        <div class="space-y-2">
          <div class="h-4 w-4/5 animate-pulse rounded bg-neutral-200 dark:bg-neutral-800" />
          <div class="h-3 w-2/5 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800/70" />
        </div>
        <div class="h-4 w-16 animate-pulse rounded bg-neutral-100 lg:justify-self-end dark:bg-neutral-800/70" />
        <div class="h-4 w-8 animate-pulse rounded bg-neutral-100 lg:justify-self-end dark:bg-neutral-800/70" />
        <div class="h-4 w-8 animate-pulse rounded bg-neutral-100 lg:justify-self-end dark:bg-neutral-800/70" />
        <div class="h-4 w-8 animate-pulse rounded bg-neutral-100 lg:justify-self-end dark:bg-neutral-800/70" />
        <div class="h-4 w-20 animate-pulse rounded bg-neutral-100 lg:justify-self-end dark:bg-neutral-800/70" />
        <div class="h-4 w-20 animate-pulse rounded bg-neutral-100 lg:justify-self-center dark:bg-neutral-800/70" />
        <div
          class="h-7 animate-pulse rounded-md bg-neutral-100 lg:justify-self-center dark:bg-neutral-800/70"
          :class="actionColWidth === 'wide' ? 'w-14' : 'w-7'"
        />
      </div>
    </div>

    <div v-else-if="errorMessage" class="flex flex-col items-center justify-center px-4 py-16 text-center">
      <UIcon name="i-lucide-circle-alert" class="size-9 text-red-500" />
      <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ errorMessage }}</p>
      <UButton class="mt-4" color="neutral" variant="outline" size="sm" icon="i-lucide-refresh-cw" @click="$emit('retry')">
        {{ $t('common.retry') }}
      </UButton>
    </div>

    <div v-else-if="torrents.length === 0" class="flex flex-col items-center justify-center px-4 py-16 text-center">
      <UIcon :name="emptyIcon" class="size-9 text-neutral-400" />
      <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ emptyTitle }}</p>
      <p class="mt-1 max-w-md text-sm text-neutral-500 dark:text-neutral-400">{{ emptyDescription }}</p>
      <div v-if="$slots['empty-action']" class="mt-4">
        <slot name="empty-action" />
      </div>
    </div>

    <div
      v-else
      class="divide-y divide-neutral-200/80 dark:divide-neutral-800/80"
      :class="pending ? 'opacity-60 transition-opacity' : ''"
    >
      <article
        v-for="torrent in torrents"
        :key="torrent.id"
        class="grid gap-3 px-3 py-3 transition-colors hover:bg-neutral-50/90 lg:items-center lg:gap-2 lg:py-2.5 dark:hover:bg-neutral-950/60"
        :class="[gridColsClass, torrent.isPinned ? 'app-pinned-row' : '']"
      >
        <div class="flex flex-wrap items-center gap-2 lg:block">
          <span class="inline-flex h-6 max-w-full items-center gap-1.5 rounded-full border border-neutral-200/90 bg-neutral-50/90 px-2.5 text-[11px] font-medium text-neutral-600 dark:border-neutral-700/80 dark:bg-neutral-950/70 dark:text-neutral-300">
            <span class="size-1.5 shrink-0 rounded-full" :class="categoryDotClass(torrent.categoryId)" />
            <span class="truncate">{{ categoryName(torrent.categoryId) }}</span>
          </span>
        </div>

        <div class="min-w-0">
          <div class="flex min-w-0 items-start justify-between gap-3">
            <div class="min-w-0">
              <h2 class="flex min-w-0 flex-wrap items-center gap-1.5 text-sm font-medium leading-5">
                <NuxtLink
                  :to="localePath(`/catalog/torrents/${torrent.id}`)"
                  class="min-w-0 truncate text-neutral-950 hover:text-primary-700 dark:text-white dark:hover:text-primary-300"
                >
                  {{ torrent.name || `#${torrent.id}` }}
                </NuxtLink>
                <span
                  v-for="badge in statusBadges(torrent)"
                  :key="badge.key"
                  class="inline-flex h-5 shrink-0 items-center rounded-full px-2 text-[10px] font-semibold leading-none"
                  :class="badge.class"
                  :title="badge.title"
                >
                  {{ badge.label }}
                </span>
              </h2>
              <p v-if="torrent.subTitle" class="mt-0.5 truncate text-xs text-neutral-500 dark:text-neutral-400">
                {{ torrent.subTitle }}
              </p>
              <div v-if="showTags && torrent.tags?.length" class="mt-1 flex min-w-0 flex-wrap gap-1">
                <span
                  v-for="tag in torrent.tags.slice(0, 4)"
                  :key="tag.id"
                  class="inline-flex h-5 max-w-28 items-center truncate rounded border px-1.5 text-[10px] font-medium"
                  :class="tagGroupPillClass(tag.groupId)"
                >
                  {{ tagName(tag) }}
                </span>
                <span v-if="torrent.tags.length > 4" class="inline-flex h-5 items-center text-[10px] text-neutral-400">+{{ torrent.tags.length - 4 }}</span>
              </div>
            </div>

            <div class="flex shrink-0 items-center gap-1 lg:hidden">
              <slot name="mobile-actions" :torrent="torrent" />
            </div>
          </div>

          <div class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-neutral-500 lg:hidden dark:text-neutral-400">
            <IamUserPopover
              v-if="!torrent.anonymous && torrent.owner?.id"
              :user="torrent.owner"
              :fallback="ownerInfo(torrent).full"
            />
            <span v-else>{{ ownerInfo(torrent).full }}</span>
            <span :title="formatDateTime(torrent.createdAt, locale)">{{ formatRelativeDateTime(torrent.createdAt, locale) }}</span>
          </div>
        </div>

        <div class="hidden text-right tabular-nums lg:block">
          <p class="text-sm font-medium text-neutral-950 dark:text-white">{{ formatBytes(torrent.size) }}</p>
        </div>

        <div class="hidden text-right text-sm font-semibold tabular-nums text-emerald-600 lg:block dark:text-emerald-400">
          {{ numberFormatter.format(torrent.seeders) }}
        </div>
        <div class="hidden text-right text-sm font-semibold tabular-nums text-sky-600 lg:block dark:text-sky-400">
          {{ numberFormatter.format(torrent.leechers) }}
        </div>
        <div class="hidden text-right text-sm font-semibold tabular-nums text-neutral-700 lg:block dark:text-neutral-200">
          {{ numberFormatter.format(torrent.snatched) }}
        </div>
        <p class="hidden text-right text-sm text-neutral-500 lg:block dark:text-neutral-400" :title="formatDateTime(torrent.createdAt, locale)">
          {{ formatRelativeDateTime(torrent.createdAt, locale) }}
        </p>
        <div class="hidden min-w-0 text-center lg:block" :title="ownerInfo(torrent).full">
          <IamUserPopover
            v-if="!torrent.anonymous && torrent.owner?.id"
            :user="torrent.owner"
            :fallback="ownerInfo(torrent).primary"
            class="truncate text-sm leading-5 text-neutral-600 dark:text-neutral-300"
          />
          <p v-else class="truncate text-sm leading-5 text-neutral-600 dark:text-neutral-300">{{ ownerInfo(torrent).primary }}</p>
          <p v-if="ownerInfo(torrent).secondary" class="truncate text-xs leading-4 text-neutral-400 dark:text-neutral-500">
            {{ ownerInfo(torrent).secondary }}
          </p>
        </div>
        <div class="hidden justify-center gap-1 lg:flex">
          <slot name="desktop-actions" :torrent="torrent" />
        </div>

        <div class="grid grid-cols-4 gap-2 rounded-md bg-neutral-50 px-3 py-2 text-xs tabular-nums lg:hidden dark:bg-neutral-950">
          <div>
            <p class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.table.size') }}</p>
            <p class="mt-1 font-medium text-neutral-950 dark:text-white">{{ formatBytes(torrent.size) }}</p>
          </div>
          <div>
            <p class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.table.seeders') }}</p>
            <p class="mt-1 font-semibold text-emerald-600 dark:text-emerald-400">{{ numberFormatter.format(torrent.seeders) }}</p>
          </div>
          <div>
            <p class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.table.leechers') }}</p>
            <p class="mt-1 font-semibold text-sky-600 dark:text-sky-400">{{ numberFormatter.format(torrent.leechers) }}</p>
          </div>
          <div>
            <p class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.table.completed') }}</p>
            <p class="mt-1 font-semibold text-neutral-700 dark:text-neutral-200">{{ numberFormatter.format(torrent.snatched) }}</p>
          </div>
        </div>
      </article>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { CatalogTagItem, TorrentListItem } from '~/composables/useCatalogTorrents'
import { buildTorrentStatusBadges, formatTorrentOwner } from '~/utils/catalogPresentation'
import { formatBytes, formatDateTime, formatRelativeDateTime, localizeI18nName } from '~/utils/format'
import { categoryDotClass, tagGroupPillClass } from '~/utils/ptVisual'

const props = withDefaults(defineProps<{
  torrents: TorrentListItem[]
  categoryNameMap: Map<number, string>
  pending: boolean
  errorMessage: string
  actionColWidth?: 'narrow' | 'wide'
  emptyIcon?: string
  emptyTitle: string
  emptyDescription: string
  showTags?: boolean
}>(), {
  actionColWidth: 'narrow',
  emptyIcon: 'i-lucide-inbox',
  showTags: true
})

defineEmits<{
  retry: []
}>()

const { t, locale } = useI18n()
const localePath = useLocalePath()
const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))

const gridColsClass = computed(() => (
  props.actionColWidth === 'wide'
    ? 'lg:grid-cols-[94px_minmax(0,1fr)_88px_48px_48px_56px_96px_110px_64px]'
    : 'lg:grid-cols-[94px_minmax(0,1fr)_88px_48px_48px_56px_96px_110px_34px]'
))

function categoryName(categoryId: number) {
  return props.categoryNameMap.get(categoryId) || t('catalog.torrents.unknownCategory')
}

function tagName(tag: CatalogTagItem) {
  return localizeI18nName(tag.name, locale.value, tag.value)
}

function statusBadges(torrent: TorrentListItem) {
  return buildTorrentStatusBadges(torrent, locale.value, t)
}

function ownerInfo(torrent: TorrentListItem) {
  return formatTorrentOwner(torrent, t)
}
</script>

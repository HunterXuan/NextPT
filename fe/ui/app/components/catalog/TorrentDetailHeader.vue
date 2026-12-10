<template>
  <div class="space-y-4">
    <section
      v-if="torrent.status !== TorrentStatus.Published"
      class="flex flex-col gap-3 rounded-xl border px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
      :class="torrent.status === TorrentStatus.Rejected
        ? 'border-red-200/90 bg-red-50/90 text-red-950 dark:border-red-900/70 dark:bg-red-950/30 dark:text-red-100'
        : 'border-amber-200/90 bg-amber-50/90 text-amber-950 dark:border-amber-900/70 dark:bg-amber-950/30 dark:text-amber-100'"
    >
      <div class="flex min-w-0 items-start gap-3">
        <UIcon :name="torrent.status === TorrentStatus.Rejected ? 'i-lucide-circle-x' : 'i-lucide-clock-3'" class="mt-0.5 size-4 shrink-0" />
        <div class="min-w-0">
          <p class="text-sm font-semibold">
            {{ torrent.status === TorrentStatus.Rejected ? $t('catalog.torrents.detail.review.rejected') : $t('catalog.torrents.detail.review.pending') }}
          </p>
          <p class="mt-1 text-sm leading-6 opacity-80">
            {{ torrent.status === TorrentStatus.Rejected ? (torrent.reviewComment || $t('catalog.torrents.detail.review.noComment')) : $t('catalog.torrents.detail.review.pendingHint') }}
          </p>
        </div>
      </div>
      <div v-if="canOwnerEdit" class="flex shrink-0 items-center gap-2 sm:justify-end">
        <UButton color="neutral" variant="outline" size="sm" icon="i-lucide-pencil" :to="localePath(`/catalog/torrents/${torrent.id}/edit`)">
          {{ $t('catalog.torrents.detail.actions.edit') }}
        </UButton>
        <UButton v-if="canResubmit" color="primary" size="sm" icon="i-lucide-send" :loading="resubmitPending" :disabled="resubmitPending" @click="$emit('resubmit')">
          {{ $t('catalog.torrents.detail.review.resubmit') }}
        </UButton>
      </div>
    </section>

    <section id="torrent-top" class="app-card scroll-mt-24 overflow-hidden">
      <div class="relative overflow-hidden p-4 sm:p-5">
        <!-- Cinematic Backdrop Hero Layer (only when backdropUrl is available and loaded) -->
        <template v-if="hasBackdrop">
          <img
            :src="backdropUrl"
            alt=""
            referrerpolicy="no-referrer"
            class="pointer-events-none absolute inset-0 h-full w-full object-cover object-center select-none"
            @error="backdropFailed = true"
          >
          <div class="pointer-events-none absolute inset-0 bg-gradient-to-r from-neutral-950/92 via-neutral-950/78 to-neutral-950/60" />
          <div class="pointer-events-none absolute inset-0 bg-gradient-to-t from-neutral-950/80 via-transparent to-neutral-950/30" />
        </template>

        <div
          class="relative z-10 grid gap-4 sm:gap-5"
          :class="hasPoster ? 'sm:grid-cols-[112px_minmax(0,1fr)] sm:items-start' : ''"
        >
          <!-- Poster Thumbnail -->
          <div
            v-if="hasPoster"
            class="mx-auto w-28 shrink-0 overflow-hidden rounded-lg shadow-md sm:mx-0 sm:w-full"
            :class="hasBackdrop ? 'ring-1 ring-white/25' : 'ring-1 ring-neutral-200 dark:ring-neutral-700'"
          >
            <img
              :src="posterUrl"
              :alt="torrent.name || `#${torrent.id}`"
              referrerpolicy="no-referrer"
              class="aspect-[2/3] w-full object-cover object-center"
              @error="posterFailed = true"
            >
          </div>

          <!-- Header Content -->
          <div class="min-w-0 space-y-3.5">
            <div class="flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between">
              <div class="flex min-w-0 flex-wrap items-center gap-1.5">
                <span
                  class="inline-flex h-6 max-w-full items-center gap-1.5 rounded-full border px-2.5 text-xs font-medium"
                  :class="hasBackdrop
                    ? 'border-white/20 bg-white/15 text-white'
                    : 'border-neutral-200/90 bg-neutral-50/90 text-neutral-600 dark:border-neutral-700/80 dark:bg-neutral-950/70 dark:text-neutral-300'"
                >
                  <span class="size-1.5 shrink-0 rounded-full" :class="categoryDotClass(torrent.categoryId)" />
                  <span class="truncate">{{ categoryName }}</span>
                </span>
                <span
                  v-if="displayRating > 0"
                  class="inline-flex h-6 shrink-0 items-center gap-1 rounded-full px-2.5 text-xs font-semibold tabular-nums"
                  :class="hasBackdrop
                    ? 'bg-amber-400/20 text-amber-200 ring-1 ring-amber-300/35'
                    : 'bg-amber-50 text-amber-700 ring-1 ring-amber-200/80 dark:bg-amber-950/50 dark:text-amber-300 dark:ring-amber-800/70'"
                >
                  <UIcon name="i-lucide-star" class="size-3 fill-current" />
                  {{ displayRating.toFixed(1) }}
                </span>
                <span
                  v-for="badge in statusBadges"
                  :key="badge.key"
                  class="inline-flex h-6 shrink-0 items-center rounded-full px-2.5 text-xs font-semibold leading-none"
                  :class="badge.class"
                  :title="badge.title"
                >
                  {{ badge.label }}
                </span>
                <span
                  v-for="tag in torrent.tags || []"
                  :key="`tag-${tag.id}`"
                  class="inline-flex h-6 max-w-36 items-center truncate rounded border px-2 text-xs font-medium"
                  :class="hasBackdrop
                    ? 'border-white/20 bg-white/12 text-white/90'
                    : tagGroupPillClass(tag.groupId)"
                >
                  {{ tagName(tag) }}
                </span>
              </div>

              <div class="flex shrink-0 flex-wrap items-center gap-2 lg:justify-end">
                <AppPermissionButton
                  :permission="Permission.CatalogTorrentDownload"
                  class="shrink-0"
                  color="primary"
                  size="sm"
                  icon="i-lucide-download"
                  :tooltip="$t('catalog.torrents.detail.actions.download')"
                  :loading="downloadPending"
                  :disabled="downloadPending"
                  :aria-label="$t('catalog.torrents.detail.actions.download')"
                  @click="$emit('download')"
                >
                  <span>{{ $t('catalog.torrents.detail.actions.download') }}</span>
                </AppPermissionButton>
                <UTooltip
                  :text="$t('catalog.torrents.detail.actions.like')"
                  :content="{ side: 'top', sideOffset: 8 }"
                  :delay-duration="120"
                >
                  <UButton
                    :color="torrent.isLiked ? 'error' : 'neutral'"
                    :variant="torrent.isLiked ? 'soft' : (hasBackdrop ? 'solid' : 'outline')"
                    :class="hasBackdrop && !torrent.isLiked ? 'bg-white/15 text-white ring-1 ring-white/25 hover:bg-white/25' : ''"
                    size="sm"
                    icon="i-lucide-heart"
                    :loading="likePending"
                    :disabled="likePending"
                    :aria-label="$t('catalog.torrents.detail.actions.like')"
                    @click="$emit('toggleLike')"
                  >
                    {{ numberFormatter.format(torrent.likeCount || 0) }}
                  </UButton>
                </UTooltip>
                <UTooltip
                  :text="$t('catalog.torrents.detail.actions.bookmark')"
                  :content="{ side: 'top', sideOffset: 8 }"
                  :delay-duration="120"
                >
                  <UButton
                    color="neutral"
                    :variant="torrent.isBookmarked ? 'soft' : (hasBackdrop ? 'solid' : 'outline')"
                    :class="hasBackdrop && !torrent.isBookmarked ? 'bg-white/15 text-white ring-1 ring-white/25 hover:bg-white/25' : ''"
                    size="sm"
                    :icon="torrent.isBookmarked ? 'i-lucide-bookmark-check' : 'i-lucide-bookmark'"
                    :loading="bookmarkPending"
                    :disabled="bookmarkPending"
                    :aria-label="$t('catalog.torrents.detail.actions.bookmark')"
                    @click="$emit('toggleBookmark')"
                  />
                </UTooltip>
              </div>
            </div>

            <div class="min-w-0">
              <h1
                class="break-words [overflow-wrap:anywhere] text-xl font-semibold leading-7 md:text-2xl"
                :class="hasBackdrop ? 'text-white' : 'text-neutral-950 dark:text-white'"
              >
                {{ torrent.name || $t('catalog.torrents.detail.titleFallback', { id: torrent.id }) }}
              </h1>
              <p
                v-if="torrent.subTitle"
                class="mt-2 break-words [overflow-wrap:anywhere] text-sm leading-6"
                :class="hasBackdrop ? 'text-white/80' : 'text-neutral-600 dark:text-neutral-300'"
              >
                {{ torrent.subTitle }}
              </p>
              <div
                v-if="metaLineParts.length > 0"
                class="mt-2.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs"
                :class="hasBackdrop ? 'text-white/75' : 'text-neutral-500 dark:text-neutral-400'"
              >
                <span v-for="(part, idx) in metaLineParts" :key="idx" class="inline-flex items-center gap-2">
                  <span v-if="idx > 0" class="opacity-50">&middot;</span>
                  <span>{{ part }}</span>
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="border-t border-neutral-200 bg-neutral-50/70 dark:border-neutral-800 dark:bg-neutral-950/40">
        <div class="grid grid-cols-2 divide-x divide-y divide-neutral-200 sm:grid-cols-4 sm:divide-y-0 dark:divide-neutral-800">
          <button
            type="button"
            :class="fileStatCardClass"
            :aria-pressed="filePanelOpen"
            @click="$emit('toggleFiles')"
          >
            <div class="flex min-w-0 items-center justify-between gap-3">
              <div class="flex min-w-0 items-center gap-2 text-xs text-neutral-500 dark:text-neutral-400">
                <UIcon name="i-lucide-folder-tree" class="size-3.5 shrink-0 text-amber-500" />
                <span class="truncate">{{ $t('catalog.torrents.fileCount', { count: numberFormatter.format(torrent.fileCount) }) }}</span>
              </div>
              <p class="shrink-0 truncate text-right text-sm font-semibold tabular-nums text-neutral-950 dark:text-white">
                {{ formatBytes(torrent.size) }}
              </p>
            </div>
          </button>

          <button
            type="button"
            :class="peerStatCardClass('seeders')"
            :aria-pressed="peerView === 'seeders'"
            @click="$emit('selectPeerView', 'seeders')"
          >
            <div class="flex min-w-0 items-center justify-between gap-3">
              <div class="flex min-w-0 items-center gap-2 text-xs text-neutral-500 dark:text-neutral-400">
                <UIcon name="i-lucide-users" class="size-3.5 shrink-0 text-emerald-500" />
                <span class="truncate">{{ $t('catalog.torrents.detail.stats.seeders') }}</span>
              </div>
              <p class="shrink-0 text-right text-sm font-semibold tabular-nums text-emerald-600 dark:text-emerald-400">
                {{ numberFormatter.format(torrent.seeders) }}
              </p>
            </div>
          </button>

          <button
            type="button"
            :class="peerStatCardClass('leechers')"
            :aria-pressed="peerView === 'leechers'"
            @click="$emit('selectPeerView', 'leechers')"
          >
            <div class="flex min-w-0 items-center justify-between gap-3">
              <div class="flex min-w-0 items-center gap-2 text-xs text-neutral-500 dark:text-neutral-400">
                <UIcon name="i-lucide-loader-circle" class="size-3.5 shrink-0 text-primary-500" />
                <span class="truncate">{{ $t('catalog.torrents.detail.stats.leechers') }}</span>
              </div>
              <p class="shrink-0 text-right text-sm font-semibold tabular-nums text-sky-600 dark:text-sky-400">
                {{ numberFormatter.format(torrent.leechers) }}
              </p>
            </div>
          </button>

          <button
            type="button"
            :class="peerStatCardClass('completed')"
            :aria-pressed="peerView === 'completed'"
            @click="$emit('selectPeerView', 'completed')"
          >
            <div class="flex min-w-0 items-center justify-between gap-3">
              <div class="flex min-w-0 items-center gap-2 text-xs text-neutral-500 dark:text-neutral-400">
                <UIcon name="i-lucide-circle-check" class="size-3.5 shrink-0 text-neutral-500 dark:text-neutral-400" />
                <span class="truncate">{{ $t('catalog.torrents.detail.stats.completed') }}</span>
              </div>
              <p class="shrink-0 text-right text-sm font-semibold tabular-nums text-neutral-950 dark:text-white">
                {{ numberFormatter.format(torrent.snatched) }}
              </p>
            </div>
          </button>
        </div>
      </div>

      <CatalogTorrentFileTreePanel v-if="filePanelOpen" :torrent="torrent" />
      <CatalogTorrentPeersPanel v-else-if="peerView" :torrent-id="torrent.id" :view="peerView" />
    </section>
  </div>
</template>

<script setup lang="ts">
import { TorrentStatus, type CatalogTagItem, type TorrentDetail } from '~/composables/useCatalogTorrents'
import type { TorrentPeerView } from '~/components/catalog/TorrentPeersPanel.vue'
import { buildTorrentStatusBadges } from '~/utils/catalogPresentation'
import { formatBytes, localizeI18nName } from '~/utils/format'
import { categoryDotClass, tagGroupPillClass } from '~/utils/ptVisual'

const props = defineProps<{
  torrent: TorrentDetail
  categoryName: string
  canOwnerEdit: boolean
  canResubmit: boolean
  resubmitPending: boolean
  downloadPending: boolean
  likePending: boolean
  bookmarkPending: boolean
  filePanelOpen: boolean
  peerView: TorrentPeerView | null
}>()

defineEmits<{
  resubmit: []
  download: []
  toggleLike: []
  toggleBookmark: []
  toggleFiles: []
  selectPeerView: [view: TorrentPeerView]
}>()

const { t, locale } = useI18n()
const localePath = useLocalePath()
const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const statusBadges = computed(() => buildTorrentStatusBadges(props.torrent, locale.value, t))

const backdropFailed = ref(false)
const posterFailed = ref(false)

const backdropUrl = computed(() => String(props.torrent.metadata?.data?.backdropUrl || '').trim())
const posterUrl = computed(() => String(props.torrent.metadata?.data?.posterUrl || props.torrent.coverUrl || '').trim())
const hasBackdrop = computed(() => Boolean(backdropUrl.value && !backdropFailed.value))
const hasPoster = computed(() => Boolean(posterUrl.value && !posterFailed.value))

watch(backdropUrl, () => {
  backdropFailed.value = false
})
watch(posterUrl, () => {
  posterFailed.value = false
})

const displayRating = computed(() => {
  const binding = props.torrent.metadata?.binding
  const candidates = [
    props.torrent.metadata?.data?.rating,
    binding?.tmdbRating,
    binding?.doubanRating,
    binding?.imdbRating,
    binding?.bangumiRating,
    props.torrent.rating
  ]
  for (const val of candidates) {
    const num = Number(val || 0)
    if (num > 0) return num
  }
  return 0
})

const metaLineParts = computed(() => {
  const data = props.torrent.metadata?.data
  if (!data) return []
  const parts: string[] = []
  if (data.year) parts.push(data.year)
  if (data.genres?.length) parts.push(data.genres.slice(0, 4).join(' / '))
  return parts
})

const fileStatCardClass = computed(() => {
  const base = 'min-w-0 px-3 py-3 text-left transition focus:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-200 dark:focus-visible:ring-primary-900'
  return props.filePanelOpen
    ? `${base} bg-amber-50 dark:bg-amber-950/30`
    : `${base} hover:bg-white dark:hover:bg-neutral-950`
})

function peerStatCardClass(view: TorrentPeerView) {
  const base = 'min-w-0 px-3 py-3 text-left transition focus:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-200 dark:focus-visible:ring-primary-900'
  return props.peerView === view
    ? `${base} bg-primary-50 dark:bg-primary-950/40`
    : `${base} hover:bg-white dark:hover:bg-neutral-950`
}

function tagName(tag: CatalogTagItem) {
  return localizeI18nName(tag.name, locale.value, tag.value)
}
</script>

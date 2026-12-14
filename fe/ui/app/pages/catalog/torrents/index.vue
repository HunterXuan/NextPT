<template>
  <div class="min-h-[calc(100vh-4rem)] py-5">
    <div class="w-full px-3 sm:px-4 lg:px-6">
      <section class="app-card mb-3.5 p-3">
        <div class="flex items-center gap-2">
          <form class="flex min-w-0 flex-1 items-center gap-2" @submit.prevent="handleSearchSubmit">
            <UInput
              v-model="keyword"
              class="min-w-0 flex-1"
              :ui="{ base: 'h-10', trailing: 'pe-1' }"
              icon="i-lucide-search"
              :placeholder="$t('catalog.torrents.search.placeholder')"
              :disabled="pending"
            >
              <template v-if="keyword" #trailing>
                <UButton
                  type="button"
                  color="neutral"
                  variant="ghost"
                  size="xs"
                  icon="i-lucide-x"
                  :aria-label="$t('common.clear')"
                  :disabled="pending"
                  @click="clearKeyword"
                />
              </template>
            </UInput>
            <UButton
              type="submit"
              color="primary"
              icon="i-lucide-search"
              :loading="pending"
              class="h-10 w-10 shrink-0 justify-center p-0 sm:w-auto sm:px-3"
              :aria-label="$t('catalog.torrents.search.submit')"
            >
              <span class="hidden sm:inline">{{ $t('catalog.torrents.search.submit') }}</span>
            </UButton>
          </form>

          <div class="flex shrink-0 items-center gap-2">
            <UTooltip :text="$t('catalog.torrents.search.advanced')" :content="{ side: 'bottom', sideOffset: 8 }" :delay-duration="600">
              <span class="relative inline-flex">
                <UButton
                  type="button"
                  :color="advancedOpen || activeAdvancedFilterCount > 0 ? 'primary' : 'neutral'"
                  :variant="advancedOpen || activeAdvancedFilterCount > 0 ? 'soft' : 'outline'"
                  icon="i-lucide-list-filter"
                  class="h-10 w-10 justify-center p-0"
                  :aria-label="$t('catalog.torrents.search.advanced')"
                  :aria-expanded="advancedOpen"
                  @click="() => { advancedOpen = !advancedOpen }"
                />
                <span
                  v-if="activeAdvancedFilterCount > 0"
                  class="pointer-events-none absolute -right-1 -top-1 flex size-4 items-center justify-center rounded-full bg-primary-600 text-[10px] font-semibold text-white ring-2 ring-white dark:ring-neutral-900"
                >
                  {{ activeAdvancedFilterCount }}
                </span>
              </span>
            </UTooltip>
            <CatalogTorrentRssPopover
              :keyword="appliedKeyword"
              :category-ids="selectedCategoryIds"
              :tag-ids="appliedAdvancedFilters.tagIds"
              :promotion="appliedAdvancedFilters.promotion"
              :seed-status="appliedAdvancedFilters.seedStatus"
              :featured-only="appliedAdvancedFilters.featuredOnly"
              :min-size="appliedAdvancedFilters.minSize"
              :max-size="appliedAdvancedFilters.maxSize"
              :published-within="appliedAdvancedFilters.publishedWithin"
              :imdb-id="appliedAdvancedFilters.imdbId"
              :douban-id="appliedAdvancedFilters.doubanId"
              :bangumi-id="appliedAdvancedFilters.bangumiId"
              :tmdb-id="appliedAdvancedFilters.tmdbId"
              :tmdb-type="appliedAdvancedFilters.tmdbType"
            />
          </div>
        </div>

        <div class="mt-3 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
          <div class="-mx-1 min-w-0 flex-1 overflow-x-auto px-1 pb-1 sm:pb-0">
            <div class="flex min-w-max items-center gap-1.5">
              <button
                type="button"
                class="inline-flex h-7 shrink-0 items-center rounded-full border px-3 text-xs font-medium transition-colors"
                :class="selectedCategoryIds.length === 0
                  ? 'app-selected border-primary/30'
                  : 'border-neutral-200/90 text-neutral-600 hover:border-neutral-300 hover:bg-neutral-50 dark:border-neutral-700 dark:text-neutral-300 dark:hover:border-neutral-600 dark:hover:bg-neutral-950'"
                :disabled="pending"
                @click="clearCategories"
              >
                {{ $t('catalog.torrents.filters.allCategories') }}
              </button>
              <button
                v-for="category in categories"
                :key="category.id"
                type="button"
                class="inline-flex h-7 max-w-36 shrink-0 items-center gap-1.5 rounded-full border px-2.5 text-xs font-medium transition-colors"
                :class="selectedCategoryIds.includes(category.id)
                  ? 'app-selected border-primary/30'
                  : 'border-neutral-200/90 text-neutral-600 hover:border-neutral-300 hover:bg-neutral-50 dark:border-neutral-700 dark:text-neutral-300 dark:hover:border-neutral-600 dark:hover:bg-neutral-950'"
                :disabled="pending"
                @click="toggleCategory(category.id)"
              >
                <span class="size-1.5 shrink-0 rounded-full" :class="categoryDotClass(category.id)" />
                <span class="truncate">{{ categoryDisplayName(category) }}</span>
              </button>
              <UButton
                v-if="selectedCategoryIds.length > 0"
                class="shrink-0"
                color="neutral"
                variant="ghost"
                size="xs"
                icon="i-lucide-x"
                @click="clearCategories"
              >
                {{ $t('catalog.torrents.filters.clearCategories') }}
              </UButton>
            </div>
          </div>

          <div class="inline-flex shrink-0 items-center gap-0.5 self-end rounded-full border border-neutral-200/90 bg-neutral-50/90 p-0.5 sm:self-auto dark:border-neutral-700/80 dark:bg-neutral-950/70" role="group" :aria-label="$t('catalog.torrents.viewMode.label')">
            <button
              type="button"
              class="inline-flex h-6 items-center gap-1 rounded-full px-2.5 text-xs font-medium transition-colors"
              :class="viewMode === 'list'
                ? 'app-selected shadow-2xs'
                : 'text-neutral-500 hover:text-neutral-900 dark:text-neutral-400 dark:hover:text-white'"
              :aria-pressed="viewMode === 'list'"
              @click="setViewMode('list')"
            >
              <UIcon name="i-lucide-list" class="size-3.5 shrink-0" />
              <span>{{ $t('catalog.torrents.viewMode.list') }}</span>
            </button>
            <button
              type="button"
              class="inline-flex h-6 items-center gap-1 rounded-full px-2.5 text-xs font-medium transition-colors"
              :class="viewMode === 'poster'
                ? 'app-selected shadow-2xs'
                : 'text-neutral-500 hover:text-neutral-900 dark:text-neutral-400 dark:hover:text-white'"
              :aria-pressed="viewMode === 'poster'"
              @click="setViewMode('poster')"
            >
              <UIcon name="i-lucide-layout-grid" class="size-3.5 shrink-0" />
              <span>{{ $t('catalog.torrents.viewMode.poster') }}</span>
            </button>
          </div>
        </div>

        <div
          v-if="activeAdvancedFilterChips.length > 0"
          class="mt-2.5 flex flex-wrap items-center gap-1.5 border-t border-neutral-100 pt-2.5 dark:border-neutral-800/80"
        >
          <button
            v-for="chip in activeAdvancedFilterChips"
            :key="chip.key"
            type="button"
            class="inline-flex h-6 items-center gap-1 rounded-full border border-primary/25 bg-primary/8 px-2.5 text-xs font-medium text-primary transition hover:bg-primary/15 disabled:opacity-60"
            :disabled="pending"
            @click="chip.remove()"
          >
            <span class="max-w-44 truncate">{{ chip.label }}</span>
            <UIcon name="i-lucide-x" class="size-3 shrink-0 opacity-75" />
          </button>
          <UButton
            color="neutral"
            variant="ghost"
            size="xs"
            icon="i-lucide-rotate-ccw"
            :disabled="pending"
            @click="clearAllAdvancedFilters"
          >
            {{ $t('catalog.torrents.filters.reset') }}
          </UButton>
        </div>

        <p v-if="!categoriesPending && categories.length === 0" class="mt-3 text-sm text-neutral-500 dark:text-neutral-400">
          {{ $t('catalog.torrents.filters.noCategories') }}
        </p>

        <div v-if="advancedOpen" class="mt-3 border-t border-neutral-200 pt-3 dark:border-neutral-800">
          <CatalogTorrentAdvancedFilters
            :value="appliedAdvancedFilters"
            :tag-groups="tagGroups"
            :category-ids="selectedCategoryIds"
            :pending="pending"
            @apply="applyAdvancedFilters"
          />
        </div>
      </section>

      <SiteAdvertisement placement="catalog_list" class="mb-3" />

      <CatalogTorrentTable
        :torrents="torrents"
        :category-name-map="categoryNameMap"
        :pending="pending"
        :error-message="errorMessage"
        :view-mode="viewMode"
        :sort="appliedAdvancedFilters.sort"
        action-col-width="wide"
        :empty-title="$t('catalog.torrents.empty.title')"
        :empty-description="$t('catalog.torrents.empty.description')"
        @retry="loadTorrents"
        @sort-change="handleSortChange"
      >
        <template v-if="hasAnyActiveFilters" #empty-action>
          <UButton color="neutral" variant="outline" size="sm" icon="i-lucide-rotate-ccw" @click="resetAllFilters">
            {{ $t('common.resetFilters') }}
          </UButton>
        </template>

        <template #mobile-actions="{ torrent }">
          <UTooltip
            :text="torrent.isBookmarked ? $t('catalog.torrents.detail.actions.bookmarked') : $t('catalog.torrents.detail.actions.bookmark')"
            :content="{ side: 'top', sideOffset: 6 }"
            :delay-duration="200"
          >
            <UButton
              :color="torrent.isBookmarked ? 'warning' : 'neutral'"
              variant="ghost"
              size="xs"
              :icon="torrent.isBookmarked ? 'i-lucide-bookmark-check' : 'i-lucide-bookmark'"
              :aria-label="torrent.isBookmarked ? $t('catalog.torrents.detail.actions.bookmarked') : $t('catalog.torrents.detail.actions.bookmark')"
              :loading="bookmarkPendingId === torrent.id"
              :disabled="bookmarkPendingId > 0"
              @click="handleToggleBookmark(torrent)"
            />
          </UTooltip>
          <AppPermissionButton
            :permission="Permission.CatalogTorrentDownload"
            color="neutral"
            variant="ghost"
            size="xs"
            icon="i-lucide-download"
            :aria-label="$t('catalog.torrents.detail.actions.download')"
            :tooltip="$t('catalog.torrents.detail.actions.download')"
            :loading="downloadPendingId === torrent.id"
            :disabled="downloadPendingId > 0"
            @click="handleDownloadTorrent(torrent)"
          />
        </template>

        <template #desktop-actions="{ torrent }">
          <UTooltip
            :text="torrent.isBookmarked ? $t('catalog.torrents.detail.actions.bookmarked') : $t('catalog.torrents.detail.actions.bookmark')"
            :content="{ side: 'top', sideOffset: 6 }"
            :delay-duration="200"
          >
            <UButton
              :class="torrent.isBookmarked ? 'text-amber-500 hover:text-amber-600 dark:text-amber-400 dark:hover:text-amber-300' : 'text-neutral-400 hover:text-neutral-700 dark:hover:text-neutral-200'"
              :color="torrent.isBookmarked ? 'warning' : 'neutral'"
              variant="ghost"
              size="xs"
              :icon="torrent.isBookmarked ? 'i-lucide-bookmark-check' : 'i-lucide-bookmark'"
              :aria-label="torrent.isBookmarked ? $t('catalog.torrents.detail.actions.bookmarked') : $t('catalog.torrents.detail.actions.bookmark')"
              :loading="bookmarkPendingId === torrent.id"
              :disabled="bookmarkPendingId > 0"
              @click="handleToggleBookmark(torrent)"
            />
          </UTooltip>
          <AppPermissionButton
            :permission="Permission.CatalogTorrentDownload"
            class="text-neutral-400 hover:text-neutral-700 dark:hover:text-neutral-200"
            color="neutral"
            variant="ghost"
            size="xs"
            icon="i-lucide-download"
            :aria-label="$t('catalog.torrents.detail.actions.download')"
            :tooltip="$t('catalog.torrents.detail.actions.download')"
            :loading="downloadPendingId === torrent.id"
            :disabled="downloadPendingId > 0"
            @click="handleDownloadTorrent(torrent)"
          />
        </template>
        <template v-if="!errorMessage && total > 0" #footer>
          <AppPager
            :page="page"
            :total="total"
            :page-size="Number(selectedSize)"
            :page-size-options="pageSizes"
            :disabled="pending"
            @page-change="goToPage"
            @page-size-change="handlePageSizeChange"
          />
        </template>
      </CatalogTorrentTable>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { TorrentTableViewMode } from '~/components/catalog/TorrentTable.vue'
import { ApiError } from '~/composables/useApi'
import type { CatalogCategory, CatalogTagGroup, TorrentAdvancedFilters, TorrentListItem } from '~/composables/useCatalogTorrents'
import { downloadBlob, fallbackTorrentFilename } from '~/utils/download'
import { formatBytes, localizeI18nName } from '~/utils/format'
import { categoryDotClass } from '~/utils/ptVisual'

definePageMeta({
  middleware: 'auth'
})

const { t, locale } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const router = useRouter()
const toast = useToast()
const catalogTorrents = useCatalogTorrents()
const { hasPermission } = useAuth()

const categories = ref<CatalogCategory[]>([])
const categoriesPending = ref(true)
const tagGroups = ref<CatalogTagGroup[]>([])
const torrents = ref<TorrentListItem[]>([])
const total = ref(0)
const pending = ref(true)
const errorMessage = ref('')
const downloadPendingId = ref(0)
const bookmarkPendingId = ref(0)
const pageSizes = [20, 50, 100]
const VIEW_MODE_STORAGE_KEY = 'nextpt.catalog.view-mode.v1'
const viewMode = ref<TorrentTableViewMode>('list')
let loadSeq = 0

const page = ref(readPositiveIntQuery('page', 1))
const keyword = ref(readStringQuery('keyword'))
const appliedKeyword = ref(keyword.value)
const selectedCategoryIds = ref(readCategoryIdsQuery())
const selectedSize = ref(String(readPageSizeQuery()))
const appliedAdvancedFilters = reactive<TorrentAdvancedFilters>(readAdvancedFilters())
const advancedOpen = ref(advancedFilterCount(appliedAdvancedFilters) > 0)

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / Number(selectedSize.value || 50))))
const canDownloadTorrent = computed(() => hasPermission(Permission.CatalogTorrentDownload))
const activeAdvancedFilterCount = computed(() => advancedFilterCount(appliedAdvancedFilters))
const tagNameMap = computed(() => {
  const map = new Map<number, string>()
  for (const group of tagGroups.value) {
    for (const tag of group.tags) {
      map.set(tag.id, localizeI18nName(tag.name, locale.value, tag.value))
    }
  }
  return map
})

interface ActiveFilterChip {
  key: string
  label: string
  remove: () => void
}

const activeAdvancedFilterChips = computed<ActiveFilterChip[]>(() => {
  const chips: ActiveFilterChip[] = []
  const promotionLabels: Record<string, string> = {
    promoted: t('catalog.torrents.filters.options.promoted'),
    normal: t('catalog.torrents.filters.options.normal'),
    free: t('catalog.torrents.status.promotion.1'),
    '2x': t('catalog.torrents.status.promotion.2'),
    '2x_free': t('catalog.torrents.status.promotion.3'),
    '50_percent': t('catalog.torrents.status.promotion.4'),
    '2x_50_percent': t('catalog.torrents.status.promotion.5'),
    '30_percent': t('catalog.torrents.status.promotion.6')
  }
  const sortLabels: Record<string, string> = {
    oldest: t('catalog.torrents.filters.options.sortOldest'),
    seeders: t('catalog.torrents.filters.options.sortSeeders'),
    seeders_asc: t('catalog.torrents.filters.options.sortSeedersAsc'),
    leechers: t('catalog.torrents.filters.options.sortLeechers'),
    leechers_asc: t('catalog.torrents.filters.options.sortLeechersAsc'),
    completed: t('catalog.torrents.filters.options.sortCompleted'),
    completed_asc: t('catalog.torrents.filters.options.sortCompletedAsc'),
    size_asc: t('catalog.torrents.filters.options.sortSizeAsc'),
    size_desc: t('catalog.torrents.filters.options.sortSizeDesc')
  }

  if (appliedAdvancedFilters.promotion !== 'all') {
    chips.push({
      key: 'promotion',
      label: `${t('catalog.torrents.filters.promotion')}: ${promotionLabels[appliedAdvancedFilters.promotion] || appliedAdvancedFilters.promotion}`,
      remove: () => applyAdvancedFilters({ ...appliedAdvancedFilters, promotion: 'all' })
    })
  }
  if (appliedAdvancedFilters.seedStatus !== 'all') {
    chips.push({
      key: 'seedStatus',
      label: `${t('catalog.torrents.filters.seedStatus')}: ${appliedAdvancedFilters.seedStatus === 'seeded' ? t('catalog.torrents.filters.options.seeded') : t('catalog.torrents.filters.options.unseeded')}`,
      remove: () => applyAdvancedFilters({ ...appliedAdvancedFilters, seedStatus: 'all' })
    })
  }
  if (appliedAdvancedFilters.publishedWithin > 0) {
    chips.push({
      key: 'publishedWithin',
      label: t('catalog.torrents.filters.options.withinDays', { days: appliedAdvancedFilters.publishedWithin }),
      remove: () => applyAdvancedFilters({ ...appliedAdvancedFilters, publishedWithin: 0 })
    })
  }
  if (appliedAdvancedFilters.sort !== 'newest') {
    chips.push({
      key: 'sort',
      label: `${t('catalog.torrents.filters.sort')}: ${sortLabels[appliedAdvancedFilters.sort] || appliedAdvancedFilters.sort}`,
      remove: () => applyAdvancedFilters({ ...appliedAdvancedFilters, sort: 'newest' })
    })
  }
  if (appliedAdvancedFilters.featuredOnly) {
    chips.push({
      key: 'featuredOnly',
      label: t('catalog.torrents.filters.featuredOnly'),
      remove: () => applyAdvancedFilters({ ...appliedAdvancedFilters, featuredOnly: false })
    })
  }
  if (appliedAdvancedFilters.minSize > 0 || appliedAdvancedFilters.maxSize > 0) {
    const range = appliedAdvancedFilters.minSize > 0 && appliedAdvancedFilters.maxSize > 0
      ? `${formatBytes(appliedAdvancedFilters.minSize)} - ${formatBytes(appliedAdvancedFilters.maxSize)}`
      : appliedAdvancedFilters.minSize > 0
        ? `≥ ${formatBytes(appliedAdvancedFilters.minSize)}`
        : `≤ ${formatBytes(appliedAdvancedFilters.maxSize)}`
    chips.push({
      key: 'sizeRange',
      label: `${t('catalog.torrents.filters.sizeRange')}: ${range}`,
      remove: () => applyAdvancedFilters({ ...appliedAdvancedFilters, minSize: 0, maxSize: 0 })
    })
  }
  if (appliedAdvancedFilters.imdbId) {
    chips.push({
      key: 'imdbId',
      label: `IMDb: ${appliedAdvancedFilters.imdbId}`,
      remove: () => applyAdvancedFilters({ ...appliedAdvancedFilters, imdbId: '' })
    })
  }
  if (appliedAdvancedFilters.tmdbId) {
    chips.push({
      key: 'tmdbId',
      label: `TMDB: ${appliedAdvancedFilters.tmdbId}`,
      remove: () => applyAdvancedFilters({ ...appliedAdvancedFilters, tmdbId: '', tmdbType: 'all' })
    })
  }
  if (appliedAdvancedFilters.doubanId) {
    chips.push({
      key: 'doubanId',
      label: `Douban: ${appliedAdvancedFilters.doubanId}`,
      remove: () => applyAdvancedFilters({ ...appliedAdvancedFilters, doubanId: '' })
    })
  }
  if (appliedAdvancedFilters.bangumiId) {
    chips.push({
      key: 'bangumiId',
      label: `Bangumi: ${appliedAdvancedFilters.bangumiId}`,
      remove: () => applyAdvancedFilters({ ...appliedAdvancedFilters, bangumiId: '' })
    })
  }
  for (const tagId of appliedAdvancedFilters.tagIds) {
    chips.push({
      key: `tag:${tagId}`,
      label: `#${tagNameMap.value.get(tagId) || tagId}`,
      remove: () => applyAdvancedFilters({
        ...appliedAdvancedFilters,
        tagIds: appliedAdvancedFilters.tagIds.filter(id => id !== tagId)
      })
    })
  }
  return chips
})
const hasAnyActiveFilters = computed(() => (
  Boolean(appliedKeyword.value || selectedCategoryIds.value.length > 0 || activeAdvancedFilterCount.value > 0)
))

const categoryNameMap = computed(() => {
  const map = new Map<number, string>()
  for (const category of categories.value) {
    map.set(category.id, categoryDisplayName(category))
  }
  return map
})

useHead(() => ({
  title: t('catalog.torrents.metaTitle')
}))

onMounted(async () => {
  restoreViewMode()
  await Promise.all([loadCategories(), loadTagGroups(), loadTorrents()])
})

function restoreViewMode() {
  if (!import.meta.client) return
  try {
    const saved = localStorage.getItem(VIEW_MODE_STORAGE_KEY)
    if (saved === 'list' || saved === 'poster') {
      viewMode.value = saved
    }
  } catch {
    // Ignore storage access errors.
  }
}

function setViewMode(mode: TorrentTableViewMode) {
  viewMode.value = mode
  if (!import.meta.client) return
  try {
    localStorage.setItem(VIEW_MODE_STORAGE_KEY, mode)
  } catch {
    // Ignore storage access errors.
  }
}

function readFirstQueryValue(key: string) {
  const value = route.query[key]
  return Array.isArray(value) ? value[0] : value
}

function readStringQuery(key: string) {
  return String(readFirstQueryValue(key) || '').trim()
}

function readBooleanQuery(key: string) {
  const value = readStringQuery(key).toLowerCase()
  return value === 'true' || value === '1'
}

function defaultAdvancedFilters(): TorrentAdvancedFilters {
  return {
    promotion: 'all',
    seedStatus: 'all',
    featuredOnly: false,
    minSize: 0,
    maxSize: 0,
    publishedWithin: 0,
    sort: 'newest',
    imdbId: '',
    doubanId: '',
    bangumiId: '',
    tmdbId: '',
    tmdbType: 'all',
    tagIds: []
  }
}

function readAdvancedFilters(): TorrentAdvancedFilters {
  const promotion = readStringQuery('promotion')
  const seedStatus = readStringQuery('seedStatus')
  const publishedWithin = Number(readFirstQueryValue('publishedWithin'))
  const sort = readStringQuery('sort')
  return {
    promotion: ['promoted', 'normal', 'free', '2x', '2x_free', '50_percent', '2x_50_percent', '30_percent'].includes(promotion) ? promotion : 'all',
    seedStatus: ['seeded', 'unseeded'].includes(seedStatus) ? seedStatus : 'all',
    featuredOnly: readBooleanQuery('featuredOnly'),
    minSize: readNonnegativeIntegerQuery('minSize'),
    maxSize: readNonnegativeIntegerQuery('maxSize'),
    publishedWithin: [1, 7, 30, 90].includes(publishedWithin) ? publishedWithin : 0,
    sort: ['oldest', 'seeders', 'seeders_asc', 'leechers', 'leechers_asc', 'completed', 'completed_asc', 'size_asc', 'size_desc'].includes(sort) ? sort : 'newest',
    imdbId: readStringQuery('imdbId').toLowerCase(),
    doubanId: readStringQuery('doubanId'),
    bangumiId: readStringQuery('bangumiId'),
    tmdbId: readStringQuery('tmdbId'),
    tmdbType: ['movie', 'tv'].includes(readStringQuery('tmdbType')) ? readStringQuery('tmdbType') : 'all',
    tagIds: readIdListQuery('tagIds')
  }
}

function readNonnegativeIntegerQuery(key: string) {
  const value = Number(readFirstQueryValue(key))
  return Number.isSafeInteger(value) && value > 0 ? value : 0
}

function advancedFilterCount(value: TorrentAdvancedFilters) {
  return [
    value.promotion !== 'all',
    value.seedStatus !== 'all',
    value.featuredOnly,
    value.minSize > 0,
    value.maxSize > 0,
    value.publishedWithin > 0,
    value.sort !== 'newest',
    Boolean(value.imdbId),
    Boolean(value.doubanId),
    Boolean(value.bangumiId),
    Boolean(value.tmdbId),
    value.tagIds.length > 0
  ].filter(Boolean).length
}

function readPositiveIntQuery(key: string, fallback: number) {
  const parsed = Number(readFirstQueryValue(key))
  return Number.isInteger(parsed) && parsed > 0 ? parsed : fallback
}

function readPageSizeQuery() {
  const parsed = readPositiveIntQuery('size', 50)
  return [20, 50, 100].includes(parsed) ? parsed : 50
}

function readCategoryIdsQuery() {
  return readIdListQuery('categoryIds')
}

function readIdListQuery(key: string) {
  const rawValues = route.query[key] || route.query[`${key}[]`]
  const values = Array.isArray(rawValues) ? rawValues : [rawValues]
  const ids = values
    .flatMap((value) => String(value || '').split(','))
    .map((value) => Number(value))
    .filter((value) => Number.isInteger(value) && value > 0)

  return [...new Set(ids)]
}

async function loadCategories() {
  categoriesPending.value = true
  try {
    const data = await catalogTorrents.listCategories()
    categories.value = data.list || []
  } catch {
    categories.value = []
  } finally {
    categoriesPending.value = false
  }
}

async function loadTagGroups() {
  try {
    const data = await catalogTorrents.listTagGroups()
    tagGroups.value = data.list || []
  } catch {
    tagGroups.value = []
  }
}

async function loadTorrents() {
  const seq = ++loadSeq
  pending.value = true
  errorMessage.value = ''
  syncQuery()

  try {
    const data = await catalogTorrents.listTorrents({
      page: page.value,
      size: Number(selectedSize.value),
      keyword: appliedKeyword.value,
      categoryIds: selectedCategoryIds.value,
      tagIds: appliedAdvancedFilters.tagIds,
      promotion: appliedAdvancedFilters.promotion,
      seedStatus: appliedAdvancedFilters.seedStatus,
      featuredOnly: appliedAdvancedFilters.featuredOnly,
      minSize: appliedAdvancedFilters.minSize,
      maxSize: appliedAdvancedFilters.maxSize,
      publishedWithin: appliedAdvancedFilters.publishedWithin,
      sort: appliedAdvancedFilters.sort,
      imdbId: appliedAdvancedFilters.imdbId,
      doubanId: appliedAdvancedFilters.doubanId,
      bangumiId: appliedAdvancedFilters.bangumiId,
      tmdbId: appliedAdvancedFilters.tmdbId,
      tmdbType: appliedAdvancedFilters.tmdbType
    })
    if (seq !== loadSeq) return
    torrents.value = data.list || []
    total.value = data.total || 0

    if (page.value > totalPages.value) {
      page.value = totalPages.value
      await loadTorrents()
    }
  } catch (error) {
    if (seq !== loadSeq) return
    torrents.value = []
    total.value = 0
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    if (seq === loadSeq) pending.value = false
  }
}

function handleSearchSubmit() {
  appliedKeyword.value = keyword.value.trim()
  page.value = 1
  void loadTorrents()
}

function clearKeyword() {
  keyword.value = ''
  if (!appliedKeyword.value) return
  appliedKeyword.value = ''
  page.value = 1
  void loadTorrents()
}

function applyAdvancedFilters(value: TorrentAdvancedFilters) {
  Object.assign(appliedAdvancedFilters, value)
  page.value = 1
  void loadTorrents()
}

function handleSortChange(nextSort: string) {
  if (appliedAdvancedFilters.sort === nextSort) return
  appliedAdvancedFilters.sort = nextSort
  page.value = 1
  void loadTorrents()
}

function clearAllAdvancedFilters() {
  Object.assign(appliedAdvancedFilters, defaultAdvancedFilters())
  page.value = 1
  void loadTorrents()
}

function resetAllFilters() {
  keyword.value = ''
  appliedKeyword.value = ''
  selectedCategoryIds.value = []
  Object.assign(appliedAdvancedFilters, defaultAdvancedFilters())
  advancedOpen.value = false
  page.value = 1
  void loadTorrents()
}

function toggleCategory(categoryId: number) {
  selectedCategoryIds.value = selectedCategoryIds.value.includes(categoryId)
    ? selectedCategoryIds.value.filter((id) => id !== categoryId)
    : [...selectedCategoryIds.value, categoryId]
  pruneUnavailableTagFilters()
  page.value = 1
  void loadTorrents()
}

function clearCategories() {
  selectedCategoryIds.value = []
  page.value = 1
  void loadTorrents()
}

function pruneUnavailableTagFilters() {
  if (!selectedCategoryIds.value.length || !tagGroups.value.length) return
  const available = new Set(tagGroups.value
    .filter(group => !group.categories?.length || group.categories.some(id => selectedCategoryIds.value.includes(id)))
    .flatMap(group => group.tags.map(tag => tag.id)))
  appliedAdvancedFilters.tagIds = appliedAdvancedFilters.tagIds.filter(id => available.has(id))
}

function handlePageSizeChange(nextSize: number) {
  selectedSize.value = String(nextSize)
  page.value = 1
  void loadTorrents()
}

function goToPage(nextPage: number) {
  page.value = Math.min(Math.max(1, nextPage), totalPages.value)
  void loadTorrents()
  if (import.meta.client) window.scrollTo({ top: 0, behavior: 'smooth' })
}

async function handleToggleBookmark(torrent: TorrentListItem) {
  if (bookmarkPendingId.value > 0) return
  const wasBookmarked = Boolean(torrent.isBookmarked)
  torrent.isBookmarked = !wasBookmarked
  bookmarkPendingId.value = torrent.id
  try {
    if (wasBookmarked) {
      await catalogTorrents.unbookmark(torrent.id)
    } else {
      await catalogTorrents.bookmark(torrent.id)
    }
  } catch (error) {
    torrent.isBookmarked = wasBookmarked
    toast.add({
      title: error instanceof ApiError ? error.message : t('common.requestFailed'),
      color: 'error',
      icon: 'i-lucide-circle-alert'
    })
  } finally {
    bookmarkPendingId.value = 0
  }
}

function syncQuery() {
  void router.replace({
    query: {
      page: page.value > 1 ? String(page.value) : undefined,
      size: selectedSize.value !== '50' ? selectedSize.value : undefined,
      keyword: appliedKeyword.value || undefined,
      categoryIds: selectedCategoryIds.value.length ? selectedCategoryIds.value.map(String) : undefined,
      promotion: appliedAdvancedFilters.promotion !== 'all' ? appliedAdvancedFilters.promotion : undefined,
      seedStatus: appliedAdvancedFilters.seedStatus !== 'all' ? appliedAdvancedFilters.seedStatus : undefined,
      featuredOnly: appliedAdvancedFilters.featuredOnly ? 'true' : undefined,
      minSize: appliedAdvancedFilters.minSize > 0 ? String(appliedAdvancedFilters.minSize) : undefined,
      maxSize: appliedAdvancedFilters.maxSize > 0 ? String(appliedAdvancedFilters.maxSize) : undefined,
      publishedWithin: appliedAdvancedFilters.publishedWithin > 0 ? String(appliedAdvancedFilters.publishedWithin) : undefined,
      sort: appliedAdvancedFilters.sort !== 'newest' ? appliedAdvancedFilters.sort : undefined,
      imdbId: appliedAdvancedFilters.imdbId || undefined,
      doubanId: appliedAdvancedFilters.doubanId || undefined,
      bangumiId: appliedAdvancedFilters.bangumiId || undefined,
      tmdbId: appliedAdvancedFilters.tmdbId || undefined,
      tmdbType: appliedAdvancedFilters.tmdbId && appliedAdvancedFilters.tmdbType !== 'all' ? appliedAdvancedFilters.tmdbType : undefined,
      tagIds: appliedAdvancedFilters.tagIds.length ? appliedAdvancedFilters.tagIds.map(String) : undefined
    }
  })
}

async function handleDownloadTorrent(torrent: TorrentListItem) {
  if (!canDownloadTorrent.value || downloadPendingId.value > 0) return

  downloadPendingId.value = torrent.id
  try {
    const out = await catalogTorrents.downloadTorrent(torrent.id)
    downloadBlob(out.blob, out.filename || fallbackTorrentFilename(torrent))
  } catch (error) {
    toast.add({
      title: error instanceof ApiError ? error.message : t('common.requestFailed'),
      color: 'error',
      icon: 'i-lucide-circle-alert'
    })
  } finally {
    downloadPendingId.value = 0
  }
}

function categoryDisplayName(category: CatalogCategory) {
  return localizeI18nName(category.name, locale.value, category.slug || `#${category.id}`)
}
</script>

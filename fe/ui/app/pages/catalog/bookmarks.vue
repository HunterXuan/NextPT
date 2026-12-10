<template>
  <div class="min-h-[calc(100vh-4rem)] py-5">
    <div class="w-full space-y-4 px-3 sm:px-4 lg:px-6">
      <section class="app-banner flex flex-wrap items-center justify-between gap-3 px-4 py-3.5 sm:px-5">
        <div class="flex min-w-0 items-center gap-3">
          <span class="app-selected flex size-9 shrink-0 items-center justify-center rounded-lg border border-primary/20">
            <UIcon name="i-lucide-bookmark-check" class="size-4.5" />
          </span>
          <div class="min-w-0">
            <h1 class="truncate text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('catalog.bookmarks.title') }}</h1>
            <p class="mt-0.5 text-xs tabular-nums text-neutral-500 dark:text-neutral-400">
              {{ pending || errorMessage ? $t('catalog.bookmarks.title') : $t('common.pagination.total', { total }) }}
            </p>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <div class="inline-flex items-center gap-0.5 rounded-full border border-neutral-200/90 bg-neutral-50/90 p-0.5 dark:border-neutral-700/80 dark:bg-neutral-950/70" role="group" :aria-label="$t('catalog.torrents.viewMode.label')">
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
          <UButton color="neutral" variant="outline" size="sm" icon="i-lucide-search" :to="localePath('/catalog/torrents')">
            {{ $t('catalog.bookmarks.empty.action') }}
          </UButton>
        </div>
      </section>

      <CatalogTorrentTable
        :torrents="torrents"
        :category-name-map="categoryNameMap"
        :pending="pending"
        :error-message="errorMessage"
        :view-mode="viewMode"
        action-col-width="wide"
        empty-icon="i-lucide-bookmark-x"
        :empty-title="$t('catalog.bookmarks.empty.title')"
        :empty-description="$t('catalog.bookmarks.empty.description')"
        @retry="loadBookmarks"
      >
        <template #empty-action>
          <UButton color="primary" variant="soft" size="sm" icon="i-lucide-search" :to="localePath('/catalog/torrents')">
            {{ $t('catalog.bookmarks.empty.action') }}
          </UButton>
        </template>

        <template #mobile-actions="{ torrent }">
          <AppPermissionButton
            :permission="Permission.CatalogTorrentDownload"
            color="neutral"
            variant="ghost"
            size="xs"
            icon="i-lucide-download"
            :aria-label="$t('catalog.torrents.detail.actions.download')"
            :tooltip="$t('catalog.torrents.detail.actions.download')"
            :loading="downloadPendingId === torrent.id"
            :disabled="downloadPendingId > 0 || removingBookmarkId > 0"
            @click="handleDownloadTorrent(torrent)"
          />
          <UButton
            class="text-amber-500 hover:text-amber-600 dark:hover:text-amber-300"
            color="neutral"
            variant="ghost"
            size="xs"
            icon="i-lucide-bookmark-x"
            :aria-label="$t('catalog.bookmarks.actions.remove')"
            :title="$t('catalog.bookmarks.actions.remove')"
            :loading="removingBookmarkId === torrent.id"
            :disabled="downloadPendingId > 0 || removingBookmarkId > 0"
            @click="handleRemoveBookmark(torrent)"
          />
        </template>

        <template #desktop-actions="{ torrent }">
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
            :disabled="downloadPendingId > 0 || removingBookmarkId > 0"
            @click="handleDownloadTorrent(torrent)"
          />
          <UButton
            class="text-amber-500 hover:text-amber-600 dark:hover:text-amber-300"
            color="neutral"
            variant="ghost"
            size="xs"
            icon="i-lucide-bookmark-x"
            :aria-label="$t('catalog.bookmarks.actions.remove')"
            :title="$t('catalog.bookmarks.actions.remove')"
            :loading="removingBookmarkId === torrent.id"
            :disabled="downloadPendingId > 0 || removingBookmarkId > 0"
            @click="handleRemoveBookmark(torrent)"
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
import type { CatalogCategory, TorrentListItem } from '~/composables/useCatalogTorrents'
import { downloadBlob, fallbackTorrentFilename } from '~/utils/download'
import { localizeI18nName } from '~/utils/format'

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
const torrents = ref<TorrentListItem[]>([])
const total = ref(0)
const pending = ref(true)
const errorMessage = ref('')
const downloadPendingId = ref(0)
const removingBookmarkId = ref(0)
const pageSizes = [20, 50, 100]
const VIEW_MODE_STORAGE_KEY = 'nextpt.catalog.view-mode.v1'
const viewMode = ref<TorrentTableViewMode>('list')
let loadSeq = 0

const page = ref(readPositiveIntQuery('page', 1))
const selectedSize = ref(String(readPageSizeQuery()))

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / Number(selectedSize.value || 50))))
const canDownloadTorrent = computed(() => hasPermission(Permission.CatalogTorrentDownload))

const categoryNameMap = computed(() => {
  const map = new Map<number, string>()
  for (const category of categories.value) {
    map.set(category.id, localizeI18nName(category.name, locale.value, category.slug || `#${category.id}`))
  }
  return map
})

useHead(() => ({
  title: t('catalog.bookmarks.metaTitle')
}))

onMounted(async () => {
  restoreViewMode()
  await Promise.all([loadCategories(), loadBookmarks()])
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

function readPositiveIntQuery(key: string, fallback: number) {
  const parsed = Number(readFirstQueryValue(key))
  return Number.isInteger(parsed) && parsed > 0 ? parsed : fallback
}

function readPageSizeQuery() {
  const parsed = readPositiveIntQuery('size', 50)
  return [20, 50, 100].includes(parsed) ? parsed : 50
}

async function loadCategories() {
  try {
    const data = await catalogTorrents.listCategories()
    categories.value = data.list || []
  } catch {
    categories.value = []
  }
}

async function loadBookmarks(silent = false) {
  const seq = ++loadSeq
  if (!silent) pending.value = true
  errorMessage.value = ''
  syncQuery()

  try {
    const data = await catalogTorrents.listBookmarks(page.value, Number(selectedSize.value))
    if (seq !== loadSeq) return
    torrents.value = data.list || []
    total.value = data.total || 0

    if (page.value > totalPages.value) {
      page.value = totalPages.value
      await loadBookmarks(silent)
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

function handlePageSizeChange(nextSize: number) {
  selectedSize.value = String(nextSize)
  page.value = 1
  void loadBookmarks()
}

function goToPage(nextPage: number) {
  page.value = Math.min(Math.max(1, nextPage), totalPages.value)
  void loadBookmarks()
  if (import.meta.client) window.scrollTo({ top: 0, behavior: 'smooth' })
}

function syncQuery() {
  void router.replace({
    query: {
      page: page.value > 1 ? String(page.value) : undefined,
      size: selectedSize.value !== '50' ? selectedSize.value : undefined
    }
  })
}

async function handleDownloadTorrent(torrent: TorrentListItem) {
  if (!canDownloadTorrent.value || downloadPendingId.value > 0 || removingBookmarkId.value > 0) return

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

async function handleRemoveBookmark(torrent: TorrentListItem) {
  if (downloadPendingId.value > 0 || removingBookmarkId.value > 0) return

  removingBookmarkId.value = torrent.id
  try {
    await catalogTorrents.unbookmark(torrent.id)
    torrents.value = torrents.value.filter(item => item.id !== torrent.id)
    total.value = Math.max(0, total.value - 1)
    toast.add({
      title: t('catalog.bookmarks.actions.removed'),
      color: 'success',
      icon: 'i-lucide-bookmark-x'
    })

    if (torrents.value.length === 0 && total.value > 0) {
      if (page.value > 1) page.value -= 1
      await loadBookmarks(true)
    }
  } catch (error) {
    toast.add({
      title: error instanceof ApiError ? error.message : t('common.requestFailed'),
      color: 'error',
      icon: 'i-lucide-circle-alert'
    })
  } finally {
    removingBookmarkId.value = 0
  }
}
</script>

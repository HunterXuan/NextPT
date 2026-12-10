<template>
  <main class="min-w-0 space-y-4">
    <SiteAdvertisement placement="home" />

    <!-- Unified Torrent Poster Carousel (Hot / Latest switchable, up to 10 items) -->
    <section class="app-card overflow-hidden">
      <div class="flex flex-wrap items-center justify-between gap-2 border-b border-neutral-200/80 px-4 py-3 dark:border-neutral-800/80">
        <div class="flex items-center gap-2.5">
          <div class="flex items-center gap-2">
            <UIcon name="i-lucide-clapperboard" class="size-4 text-primary" />
            <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('home.member.torrents.title') }}</h2>
          </div>

          <span class="h-3.5 w-px bg-neutral-200 dark:bg-neutral-800" aria-hidden="true" />

          <div class="inline-flex items-center gap-1" role="tablist" :aria-label="$t('home.member.torrents.title')">
            <button
              type="button"
              role="tab"
              :aria-selected="activeTorrentTab === 'hot'"
              class="inline-flex h-6 items-center gap-1 rounded-md px-2 text-xs font-medium transition-colors"
              :class="activeTorrentTab === 'hot'
                ? 'app-selected'
                : 'text-neutral-500 hover:bg-neutral-100/80 hover:text-neutral-900 dark:text-neutral-400 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
              @click="selectTorrentTab('hot')"
            >
              <span>{{ $t('home.member.torrents.tabs.hot') }}</span>
            </button>
            <button
              type="button"
              role="tab"
              :aria-selected="activeTorrentTab === 'latest'"
              class="inline-flex h-6 items-center gap-1 rounded-md px-2 text-xs font-medium transition-colors"
              :class="activeTorrentTab === 'latest'
                ? 'app-selected'
                : 'text-neutral-500 hover:bg-neutral-100/80 hover:text-neutral-900 dark:text-neutral-400 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
              @click="selectTorrentTab('latest')"
            >
              <span>{{ $t('home.member.torrents.tabs.latest') }}</span>
            </button>
          </div>
        </div>

        <div class="flex items-center gap-1.5">
          <div v-if="canScrollLeft || canScrollRight" class="hidden items-center gap-1 sm:flex">
            <UButton
              color="neutral"
              variant="outline"
              size="xs"
              icon="i-lucide-chevron-left"
              :disabled="!canScrollLeft"
              :aria-label="$t('common.previous')"
              @click="scrollPosterWall(-1)"
            />
            <UButton
              color="neutral"
              variant="outline"
              size="xs"
              icon="i-lucide-chevron-right"
              :disabled="!canScrollRight"
              :aria-label="$t('common.next')"
              @click="scrollPosterWall(1)"
            />
          </div>
          <UButton color="primary" variant="ghost" size="xs" trailing-icon="i-lucide-arrow-right" :to="localePath('/catalog/torrents')">
            {{ $t('home.member.viewAll') }}
          </UButton>
        </div>
      </div>

      <!-- Loading Skeleton -->
      <div v-if="activeTorrentsPending" class="flex gap-3 overflow-hidden p-4">
        <div
          v-for="item in 5"
          :key="item"
          class="aspect-[2/3] w-[144px] shrink-0 animate-pulse rounded-lg bg-neutral-100 sm:w-[154px] lg:w-[158px] dark:bg-neutral-800/80"
        />
      </div>

      <!-- Error State -->
      <div v-else-if="activeTorrentsError" class="px-4 py-6 text-sm text-red-600 dark:text-red-300">
        {{ activeTorrentsError }}
      </div>

      <!-- Empty State -->
      <div v-else-if="activeTorrents.length === 0" class="px-4 py-10 text-center text-sm text-neutral-500 dark:text-neutral-400">
        {{ $t('home.member.empty') }}
      </div>

      <!-- Horizontal Scrollable Poster Rail -->
      <div v-else class="p-4">
        <div
          ref="posterTrackRef"
          class="flex snap-x snap-mandatory gap-3 overflow-x-auto scroll-smooth py-0.5 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
          @scroll.passive="updatePosterScrollState"
        >
          <NuxtLink
            v-for="torrent in activeTorrents"
            :key="`${activeTorrentTab}-${torrent.id}`"
            :to="localePath(`/catalog/torrents/${torrent.id}`)"
            class="group relative block w-[144px] shrink-0 snap-start overflow-hidden rounded-lg border border-neutral-200/80 shadow-xs transition duration-200 hover:-translate-y-0.5 hover:border-primary/50 hover:shadow-md focus-visible:outline-2 focus-visible:outline-primary sm:w-[154px] lg:w-[158px] dark:border-neutral-800/90"
          >
            <CatalogTorrentCover
              :src="torrent.coverUrl"
              :alt="torrent.name || `#${torrent.id}`"
              :category-label="torrentCategoryName(torrent)"
              size="md"
              container-class="aspect-[2/3] w-full"
              img-class="transition-transform duration-300 ease-out group-hover:scale-[1.05]"
            >
              <!-- Top Corner Badges (category built into cover + promo + rating) -->
              <div class="pointer-events-none absolute inset-x-0 top-0 z-10 flex items-start justify-between gap-1.5 p-2">
                <div class="flex min-w-0 flex-col items-start gap-1">
                  <span class="inline-flex h-5 max-w-24 items-center gap-1 rounded-md bg-neutral-950/72 px-1.5 text-[10px] font-medium leading-none text-white shadow-xs">
                    <span class="size-1.5 shrink-0 rounded-full" :class="categoryDotClass(torrent.categoryId)" />
                    <span class="truncate">{{ torrentCategoryName(torrent) }}</span>
                  </span>
                  <div v-if="posterCornerBadges(torrent).length > 0" class="flex flex-wrap gap-1">
                    <span
                      v-for="badge in posterCornerBadges(torrent)"
                      :key="badge.key"
                      class="inline-flex h-5 items-center rounded-md px-1.5 text-[10px] font-semibold leading-none shadow-xs"
                      :class="badge.class"
                    >
                      {{ badge.label }}
                    </span>
                  </div>
                </div>
                <span
                  v-if="Number(torrent.rating || 0) > 0"
                  class="inline-flex h-5 shrink-0 items-center gap-0.5 rounded-md bg-neutral-950/75 px-1.5 text-[10px] font-semibold tabular-nums text-amber-300"
                >
                  <UIcon name="i-lucide-star" class="size-2.5 fill-amber-300 text-amber-300" />
                  {{ Number(torrent.rating).toFixed(1) }}
                </span>
              </div>

              <!-- Hover Info Overlay (pure poster at rest on desktop; rises smoothly on hover/focus) -->
              <div
                class="pointer-events-none absolute inset-0 z-20 flex flex-col justify-end bg-gradient-to-t from-neutral-950/95 via-neutral-950/75 to-neutral-950/15 p-3 opacity-100 transition-all duration-200 sm:translate-y-1.5 sm:opacity-0 sm:group-hover:translate-y-0 sm:group-hover:opacity-100 sm:group-focus-visible:translate-y-0 sm:group-focus-visible:opacity-100"
              >
                <p class="line-clamp-2 break-words text-xs font-semibold leading-4 text-white">
                  {{ torrent.name || `#${torrent.id}` }}
                </p>
                <p
                  v-if="torrent.subTitle"
                  class="mt-1 line-clamp-2 break-words text-[11px] leading-[1.35] text-white/75"
                >
                  {{ torrent.subTitle }}
                </p>

                <div class="mt-2 flex items-center justify-between gap-1.5 text-[10px] tabular-nums text-white/70">
                  <span class="truncate">{{ formatBytes(torrent.size) }} · {{ formatRelativeDateTime(torrent.createdAt, locale) }}</span>
                  <span class="inline-flex shrink-0 items-center gap-0.5 font-semibold text-emerald-300">
                    <UIcon name="i-lucide-upload" class="size-2.5" />
                    {{ numberFormatter.format(torrent.seeders) }}
                  </span>
                </div>
              </div>
            </CatalogTorrentCover>
          </NuxtLink>
        </div>
      </div>
    </section>

    <!-- Hot Forum Topics -->
    <section class="app-card overflow-hidden">
      <div class="flex flex-col gap-2 border-b border-neutral-200/80 px-4 py-3 sm:flex-row sm:items-center sm:justify-between dark:border-neutral-800/80">
        <div class="flex items-center gap-2">
          <UIcon name="i-lucide-messages-square" class="size-4 text-primary" />
          <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('home.member.forum.title') }}</h2>
        </div>
        <UButton color="primary" variant="ghost" size="xs" trailing-icon="i-lucide-arrow-right" :to="localePath('/forum')">
          {{ $t('home.member.viewAll') }}
        </UButton>
      </div>
      <div v-if="topicsPending" class="divide-y divide-neutral-100 dark:divide-neutral-800">
        <div v-for="item in 5" :key="item" class="px-4 py-3">
          <div class="h-4 w-3/4 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
          <div class="mt-2 h-3 w-1/2 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
        </div>
      </div>
      <div v-else-if="topicsError" class="px-4 py-4 text-sm text-red-600 dark:text-red-300">{{ topicsError }}</div>
      <div v-else-if="dashboardTopics.length === 0" class="px-4 py-8 text-center text-sm text-neutral-500 dark:text-neutral-400">{{ $t('home.member.empty') }}</div>
      <div v-else>
        <NuxtLink
          v-for="topic in dashboardTopics"
          :key="topic.id"
          :to="localePath(`/forum/topics/${topic.id}`)"
          class="grid gap-3 border-t border-neutral-100/90 px-4 py-3 outline-none transition-colors first:border-t-0 hover:bg-neutral-50/85 focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-300 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center dark:border-neutral-800/80 dark:hover:bg-neutral-950/50 dark:focus-visible:ring-primary-700"
        >
          <div class="flex min-w-0 items-center gap-3">
            <IamUserAvatar :user="topic.author" :id="topic.author?.id || topic.id" size="sm" />
            <div class="min-w-0 flex-1">
              <p class="truncate text-sm font-medium text-neutral-950 dark:text-white">{{ topic.subject || `#${topic.id}` }}</p>
              <div class="mt-1 flex min-w-0 items-center gap-1.5 text-xs text-neutral-500 dark:text-neutral-400">
                <span class="app-selected shrink-0 rounded px-1.5 py-0.25 text-[11px] font-medium">{{ topicNodeName(topic) }}</span>
                <span class="text-neutral-300 dark:text-neutral-700">&middot;</span>
                <IamUserPopover :user="topic.author" class="min-w-0 truncate" />
                <span class="text-neutral-300 dark:text-neutral-700">&middot;</span>
                <span class="shrink-0">{{ formatRelativeDateTime(topicLastActivityAt(topic), locale) }}</span>
              </div>
            </div>
          </div>
          <div class="flex items-center gap-2.5 text-xs sm:justify-end">
            <UTooltip :text="$t('home.member.metrics.views')" :content="{ side: 'top', sideOffset: 8 }" :delay-duration="300">
              <span class="inline-flex items-center gap-1 font-medium text-neutral-400 dark:text-neutral-500">
                <UIcon name="i-lucide-eye" class="size-3.5" />
                <span class="tabular-nums">{{ numberFormatter.format(topic.views) }}</span>
              </span>
            </UTooltip>
            <UTooltip :text="$t('home.member.metrics.replies')" :content="{ side: 'top', sideOffset: 8 }" :delay-duration="300">
              <span class="inline-flex h-6 min-w-9 items-center justify-center gap-1 rounded-full px-2 font-semibold tabular-nums" :class="forumReplyBadgeClass(topic.replyCount)">
                <UIcon name="i-lucide-message-square" class="size-3" />
                <span>{{ numberFormatter.format(topic.replyCount) }}</span>
              </span>
            </UTooltip>
          </div>
        </NuxtLink>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import CatalogTorrentCover from '~/components/catalog/TorrentCover.vue'
import { ApiError } from '~/composables/useApi'
import { useCatalogTorrents, type CatalogCategory, type TorrentHotItem, type TorrentListItem } from '~/composables/useCatalogTorrents'
import { useForum, type ForumTopicHotItem } from '~/composables/useForum'
import { formatBytes, formatRelativeDateTime, localizeI18nName } from '~/utils/format'
import {
  categoryDotClass,
  forumReplyBadgeClass,
  torrentFeaturedBadgeClass,
  torrentPinnedBadgeClass,
  torrentPromotionBadgeClass
} from '~/utils/ptVisual'

type HomeTorrentTab = 'hot' | 'latest'
type PosterTorrentCard = TorrentHotItem | TorrentListItem

const { t, locale } = useI18n()
const localePath = useLocalePath()
const catalogApi = useCatalogTorrents()
const forumApi = useForum()

const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const activeTorrentTab = ref<HomeTorrentTab>('hot')

const hotTorrents = ref<TorrentHotItem[]>([])
const hotPending = ref(false)
const hotError = ref('')

const latestTorrents = ref<TorrentListItem[]>([])
const latestLoaded = ref(false)
const latestPending = ref(false)
const latestError = ref('')
const categories = ref<CatalogCategory[]>([])

const dashboardTopics = ref<ForumTopicHotItem[]>([])
const topicsPending = ref(false)
const topicsError = ref('')

const posterTrackRef = ref<HTMLElement | null>(null)
const canScrollLeft = ref(false)
const canScrollRight = ref(false)

const categoryMap = computed(() => {
  const map = new Map<number, CatalogCategory>()
  for (const cat of categories.value) {
    map.set(cat.id, cat)
  }
  return map
})

const activeTorrents = computed<PosterTorrentCard[]>(() => (
  activeTorrentTab.value === 'hot' ? hotTorrents.value.slice(0, 10) : latestTorrents.value.slice(0, 10)
))
const activeTorrentsPending = computed(() => (
  activeTorrentTab.value === 'hot' ? hotPending.value : latestPending.value
))
const activeTorrentsError = computed(() => (
  activeTorrentTab.value === 'hot' ? hotError.value : latestError.value
))

onMounted(() => {
  void Promise.allSettled([
    loadHotTorrents(),
    loadForumDashboard()
  ])
  if (import.meta.client) {
    window.addEventListener('resize', updatePosterScrollState)
  }
})

onBeforeUnmount(() => {
  if (import.meta.client) {
    window.removeEventListener('resize', updatePosterScrollState)
  }
})

watch(activeTorrents, () => {
  nextTick(updatePosterScrollState)
})

function selectTorrentTab(tab: HomeTorrentTab) {
  if (activeTorrentTab.value === tab) return
  activeTorrentTab.value = tab
  if (tab === 'latest' && !latestLoaded.value && !latestPending.value) {
    void loadLatestTorrents()
  }
  nextTick(() => {
    if (posterTrackRef.value) {
      posterTrackRef.value.scrollLeft = 0
    }
    updatePosterScrollState()
  })
}

function updatePosterScrollState() {
  const el = posterTrackRef.value
  if (!el) {
    canScrollLeft.value = false
    canScrollRight.value = false
    return
  }
  canScrollLeft.value = el.scrollLeft > 4
  canScrollRight.value = el.scrollLeft + el.clientWidth < el.scrollWidth - 4
}

function scrollPosterWall(direction: -1 | 1) {
  const el = posterTrackRef.value
  if (!el) return
  const step = Math.max(320, Math.round(el.clientWidth * 0.78))
  el.scrollBy({ left: direction * step, behavior: 'smooth' })
}

async function loadHotTorrents() {
  hotPending.value = true
  hotError.value = ''
  try {
    const data = await catalogApi.listHotTorrents(10)
    hotTorrents.value = data.list || []
  } catch (error) {
    hotTorrents.value = []
    hotError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    hotPending.value = false
    nextTick(updatePosterScrollState)
  }
}

async function loadLatestTorrents() {
  latestPending.value = true
  latestError.value = ''
  try {
    const [torrentData, categoryData] = await Promise.all([
      catalogApi.listTorrents({ page: 1, size: 10, sort: 'newest' }),
      categories.value.length > 0 ? Promise.resolve(null) : catalogApi.listCategories().catch(() => null)
    ])
    latestTorrents.value = torrentData.list || []
    if (categoryData?.list) {
      categories.value = categoryData.list
    }
    latestLoaded.value = true
  } catch (error) {
    latestTorrents.value = []
    latestError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    latestPending.value = false
    nextTick(updatePosterScrollState)
  }
}

async function loadForumDashboard() {
  topicsPending.value = true
  topicsError.value = ''
  try {
    const data = await forumApi.listHotTopics(5)
    dashboardTopics.value = data.list || []
  } catch (error) {
    dashboardTopics.value = []
    topicsError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    topicsPending.value = false
  }
}

function torrentCategoryName(torrent: PosterTorrentCard) {
  const inlineCategory = 'category' in torrent ? torrent.category : null
  const category = inlineCategory || categoryMap.value.get(torrent.categoryId)
  return category ? localizeI18nName(category.name, locale.value, category.slug || `#${category.id}`) : `#${torrent.categoryId}`
}

function topicNodeName(topic: ForumTopicHotItem) {
  return localizeI18nName(topic.node?.nameI18n, locale.value, topic.node?.slug || `#${topic.node?.id || ''}`)
}

function hotTorrentBadges(torrent: PosterTorrentCard) {
  const badges: Array<{ key: string; label: string; class: string }> = []
  if (torrent.isPinned) {
    badges.push({
      key: 'pinned',
      label: t('catalog.torrents.status.pinned'),
      class: torrentPinnedBadgeClass()
    })
  }
  if (torrent.isFeatured) {
    badges.push({
      key: 'featured',
      label: t('catalog.torrents.status.featured'),
      class: torrentFeaturedBadgeClass()
    })
  }
  const spState = Number(torrent.spState || 0)
  if (spState >= 1 && spState <= 6) {
    const expireAt = torrent.spExpireAt ? new Date(torrent.spExpireAt.replace(' ', 'T')) : null
    if (!expireAt || Number.isNaN(expireAt.getTime()) || expireAt.getTime() > Date.now()) {
      badges.push({
        key: `sp-${spState}`,
        label: t(`catalog.torrents.status.promotion.${spState}`),
        class: torrentPromotionBadgeClass(spState)
      })
    }
  }
  return badges
}

function posterCornerBadges(torrent: PosterTorrentCard) {
  return hotTorrentBadges(torrent).slice(0, 2)
}

function topicLastActivityAt(topic: ForumTopicHotItem) {
  return Number(topic.replyCount || 0) > 0 && topic.lastReplyAt ? topic.lastReplyAt : topic.createdAt
}
</script>

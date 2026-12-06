<template>
  <main class="min-w-0 space-y-4">
    <SiteAdvertisement placement="home" />

    <!-- Hot Torrents -->
    <section class="app-card overflow-hidden">
      <div class="flex flex-col gap-2 border-b border-neutral-200/80 px-4 py-3 sm:flex-row sm:items-center sm:justify-between dark:border-neutral-800/80">
        <div class="flex items-center gap-2">
          <UIcon name="i-lucide-library" class="size-4 text-primary" />
          <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('home.member.torrents.title') }}</h2>
        </div>
        <UButton color="primary" variant="ghost" size="xs" trailing-icon="i-lucide-arrow-right" :to="localePath('/catalog/torrents')">
          {{ $t('home.member.viewAll') }}
        </UButton>
      </div>
      <div v-if="torrentsPending" class="divide-y divide-neutral-100 dark:divide-neutral-800">
        <div v-for="item in 5" :key="item" class="px-4 py-3">
          <div class="h-4 w-3/4 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
          <div class="mt-2 h-3 w-1/2 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
        </div>
      </div>
      <div v-else-if="torrentsError" class="px-4 py-4 text-sm text-red-600 dark:text-red-300">{{ torrentsError }}</div>
      <div v-else-if="torrents.length === 0" class="px-4 py-8 text-center text-sm text-neutral-500 dark:text-neutral-400">{{ $t('home.member.empty') }}</div>
      <div v-else>
        <NuxtLink
          v-for="torrent in torrents"
          :key="torrent.id"
          :to="localePath(`/catalog/torrents/${torrent.id}`)"
          class="grid gap-2.5 border-t border-neutral-100/90 px-4 py-3 outline-none transition-colors first:border-t-0 hover:bg-neutral-50/85 focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-300 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center dark:border-neutral-800/80 dark:hover:bg-neutral-950/50 dark:focus-visible:ring-primary-700"
          :class="torrent.isPinned ? 'app-pinned-row' : ''"
        >
          <div class="min-w-0">
            <div class="flex min-w-0 flex-wrap items-center gap-1.5">
              <span class="inline-flex h-5.5 max-w-28 shrink-0 items-center gap-1.5 rounded-full border border-neutral-200/90 bg-neutral-50/90 px-2 text-[11px] font-medium text-neutral-600 dark:border-neutral-700/80 dark:bg-neutral-950/70 dark:text-neutral-300">
                <span class="size-1.5 shrink-0 rounded-full" :class="categoryDotClass(torrent.categoryId)" />
                <span class="truncate">{{ torrentCategoryName(torrent) }}</span>
              </span>
              <p class="min-w-0 flex-1 truncate text-sm font-medium text-neutral-950 dark:text-white">{{ torrent.name || `#${torrent.id}` }}</p>
              <span
                v-for="badge in hotTorrentBadges(torrent)"
                :key="badge.key"
                class="inline-flex h-5 shrink-0 items-center rounded-full px-2 text-[10px] font-semibold leading-none"
                :class="badge.class"
              >
                {{ badge.label }}
              </span>
            </div>
            <p class="mt-1 truncate text-xs text-neutral-500 dark:text-neutral-400">
              <template v-if="torrent.subTitle">{{ torrent.subTitle }} · </template>
              {{ formatRelativeDateTime(torrent.createdAt, locale) }} · {{ formatBytes(torrent.size) }}
            </p>
          </div>
          <div class="flex items-center gap-3 text-xs sm:justify-end">
            <UTooltip v-for="metric in torrentMetrics(torrent)" :key="metric.key" :text="metric.label" :content="{ side: 'top', sideOffset: 8 }" :delay-duration="300">
              <span class="inline-flex items-center gap-1 font-medium" :class="metric.class">
                <UIcon :name="metric.icon" class="size-3.5" />
                <span class="tabular-nums">{{ numberFormatter.format(metric.value) }}</span>
              </span>
            </UTooltip>
          </div>
        </NuxtLink>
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
import { ApiError } from '~/composables/useApi'
import { useCatalogTorrents, type TorrentHotItem } from '~/composables/useCatalogTorrents'
import { useForum, type ForumTopicHotItem } from '~/composables/useForum'
import { formatBytes, formatRelativeDateTime, localizeI18nName } from '~/utils/format'
import {
  categoryDotClass,
  forumReplyBadgeClass,
  torrentFeaturedBadgeClass,
  torrentPinnedBadgeClass,
  torrentPromotionBadgeClass
} from '~/utils/ptVisual'

const { t, locale } = useI18n()
const localePath = useLocalePath()
const catalogApi = useCatalogTorrents()
const forumApi = useForum()

const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const torrents = ref<TorrentHotItem[]>([])
const torrentsPending = ref(false)
const torrentsError = ref('')
const dashboardTopics = ref<ForumTopicHotItem[]>([])
const topicsPending = ref(false)
const topicsError = ref('')

onMounted(() => {
  void Promise.allSettled([
    loadTorrentDashboard(),
    loadForumDashboard()
  ])
})

async function loadTorrentDashboard() {
  torrentsPending.value = true
  torrentsError.value = ''
  try {
    const torrentData = await catalogApi.listHotTorrents(5)
    torrents.value = torrentData.list || []
  } catch (error) {
    torrents.value = []
    torrentsError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    torrentsPending.value = false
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

function torrentCategoryName(torrent: TorrentHotItem) {
  const category = torrent.category
  return category ? localizeI18nName(category.name, locale.value, category.slug || `#${category.id}`) : `#${torrent.categoryId}`
}

function topicNodeName(topic: ForumTopicHotItem) {
  return localizeI18nName(topic.node?.nameI18n, locale.value, topic.node?.slug || `#${topic.node?.id || ''}`)
}

function torrentMetrics(torrent: TorrentHotItem) {
  return [
    {
      key: 'snatched',
      label: t('home.member.metrics.snatched'),
      value: Number(torrent.snatched || 0),
      icon: 'i-lucide-check',
      class: 'text-neutral-500 dark:text-neutral-400'
    },
    {
      key: 'seeders',
      label: t('home.member.metrics.seeders'),
      value: Number(torrent.seeders || 0),
      icon: 'i-lucide-upload',
      class: 'text-emerald-600 dark:text-emerald-400'
    },
    {
      key: 'leechers',
      label: t('home.member.metrics.leechers'),
      value: Number(torrent.leechers || 0),
      icon: 'i-lucide-download',
      class: 'text-primary-600 dark:text-primary-400'
    }
  ]
}

function hotTorrentBadges(torrent: TorrentHotItem) {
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

function topicLastActivityAt(topic: ForumTopicHotItem) {
  return Number(topic.replyCount || 0) > 0 && topic.lastReplyAt ? topic.lastReplyAt : topic.createdAt
}
</script>

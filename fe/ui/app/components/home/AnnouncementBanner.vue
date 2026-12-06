<template>
  <div class="space-y-4">
    <!-- Adaptive Announcement Spotlight / Welcome Banner -->
    <section class="app-banner overflow-hidden">
      <!-- State 1: Has Unread Announcement -->
      <div
        v-if="featuredUnreadAnnouncement"
        class="flex flex-col gap-3 px-4 py-3.5 sm:px-5 lg:flex-row lg:items-center lg:justify-between"
      >
        <div class="flex min-w-0 items-start gap-3 sm:items-center">
          <span class="app-selected flex size-9 shrink-0 items-center justify-center rounded-lg border border-primary/20">
            <UIcon name="i-lucide-megaphone" class="size-4.5" />
          </span>
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <button
                type="button"
                class="max-w-full truncate text-left text-sm font-semibold text-neutral-950 transition hover:text-primary-700 dark:text-white dark:hover:text-primary-300"
                @click="openAnnouncement(featuredUnreadAnnouncement)"
              >
                {{ featuredUnreadAnnouncement.title }}
              </button>
              <button
                type="button"
                class="app-selected inline-flex shrink-0 items-center rounded-full border border-primary/20 px-2 py-0.5 text-[11px] font-medium transition hover:opacity-85"
                @click="openAllAnnouncements('unread')"
              >
                {{ $t('home.member.unreadAnnouncements', { count: numberFormatter.format(unreadAnnouncementCount) }) }}
              </button>
              <span class="shrink-0 text-xs text-neutral-400 dark:text-neutral-500">
                {{ formatRelativeDateTime(featuredUnreadAnnouncement.publishedAt || featuredUnreadAnnouncement.createdAt, locale) }}
              </span>
            </div>
            <p class="mt-0.5 truncate text-xs text-neutral-500 dark:text-neutral-400">
              <template v-if="claimableTaskCount > 0">
                {{ $t('home.member.claimableTasksHint', { count: numberFormatter.format(claimableTaskCount) }) }}
              </template>
              <template v-else>
                {{ $t('site.announcements.readHint') }}
              </template>
            </p>
          </div>
        </div>

        <div class="flex shrink-0 flex-wrap items-center gap-2">
          <UButton
            color="primary"
            size="sm"
            icon="i-lucide-book-open"
            @click="() => { if (featuredUnreadAnnouncement) openAnnouncement(featuredUnreadAnnouncement) }"
          >
            {{ $t('site.announcements.readMore') }}
          </UButton>
          <UButton
            v-if="claimableTaskCount > 0"
            color="warning"
            variant="soft"
            size="sm"
            icon="i-lucide-gift"
            :to="localePath('/site/tasks')"
          >
            {{ $t('site.tasks.claimReward') }}
          </UButton>
        </div>
      </div>

      <!-- State 2: All Announcements Read -> Compact Fresh Welcome Strip -->
      <div
        v-else
        class="flex flex-col gap-3 px-4 py-3.5 sm:px-5 lg:flex-row lg:items-center lg:justify-between"
      >
        <div class="flex min-w-0 items-start gap-3 sm:items-center">
          <span class="app-selected flex size-9 shrink-0 items-center justify-center rounded-lg border border-primary/20">
            <UIcon name="i-lucide-sparkles" class="size-4.5" />
          </span>
          <div class="min-w-0">
            <p class="truncate text-sm font-semibold text-neutral-950 dark:text-white">
              {{ $t('home.member.welcome', { name: user?.user.username || siteName }) }}
            </p>
            <p class="mt-0.5 truncate text-xs text-neutral-500 dark:text-neutral-400">
              <template v-if="claimableTaskCount > 0">
                {{ $t('home.member.claimableTasksHint', { count: numberFormatter.format(claimableTaskCount) }) }}
              </template>
              <template v-else>
                {{ $t('home.member.welcomeSubtitle', { siteName }) }}
              </template>
            </p>
          </div>
        </div>

        <div class="flex shrink-0 flex-wrap items-center gap-2">
          <UButton color="primary" size="sm" icon="i-lucide-library" :to="localePath('/catalog/torrents')">
            {{ $t('home.member.actions.catalog.title') }}
          </UButton>
          <UButton
            v-if="claimableTaskCount > 0"
            color="warning"
            variant="soft"
            size="sm"
            icon="i-lucide-gift"
            :to="localePath('/site/tasks')"
          >
            {{ $t('site.tasks.claimReward') }}
          </UButton>
          <UButton
            v-else-if="hasPermission(Permission.CatalogTorrentCreate)"
            color="neutral"
            variant="outline"
            size="sm"
            icon="i-lucide-upload"
            :to="localePath('/catalog/torrents/upload')"
          >
            {{ $t('home.member.actions.upload.title') }}
          </UButton>
        </div>
      </div>

      <!-- Compact Announcements Strip -->
      <div
        v-if="stripAnnouncements.length > 0 || announcementTotal > 0"
        class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1.5 border-t border-neutral-200/60 bg-white/55 px-4 py-2 text-xs sm:px-5 dark:border-neutral-800/70 dark:bg-neutral-950/35"
      >
        <div class="flex min-w-0 flex-1 flex-wrap items-center gap-x-4 gap-y-1.5">
          <span class="shrink-0 font-medium text-neutral-400 dark:text-neutral-500">{{ $t('site.announcements.title') }}</span>
          <button
            v-for="item in stripAnnouncements"
            :key="item.id"
            type="button"
            class="group inline-flex max-w-64 items-center gap-1.5 truncate text-left transition hover:text-primary-700 dark:hover:text-primary-300"
            :class="item.isRead ? 'text-neutral-500 dark:text-neutral-400' : 'font-medium text-neutral-800 dark:text-neutral-100'"
            @click="openAnnouncement(item)"
          >
            <span class="size-1.5 shrink-0 rounded-full" :class="item.isRead ? 'bg-neutral-300 dark:bg-neutral-700' : 'bg-primary'" />
            <span class="truncate">{{ item.title }}</span>
          </button>
        </div>

        <button
          type="button"
          class="inline-flex shrink-0 items-center gap-1 font-medium text-primary transition hover:opacity-80"
          @click="openAllAnnouncements(unreadAnnouncementCount > 0 ? 'unread' : 'all')"
        >
          <span>{{ $t('site.announcements.viewAll') }}</span>
          <span v-if="announcementTotal > 0" class="tabular-nums opacity-75">({{ numberFormatter.format(announcementTotal) }})</span>
          <UIcon name="i-lucide-chevron-right" class="size-3.5" />
        </button>
      </div>
    </section>

    <div v-if="announcementError" class="app-card px-4 py-3 text-sm text-red-600 dark:text-red-300">
      {{ announcementError }}
    </div>

    <!-- All Announcements Paginated Archive Modal -->
    <UModal
      :open="archiveModalOpen"
      :title="$t('site.announcements.title')"
      :ui="{
        content: 'sm:max-w-2xl overflow-hidden',
        header: 'min-h-0 px-5 py-4 sm:px-5',
        body: 'p-0 sm:p-0',
        title: 'text-base font-semibold text-neutral-950 dark:text-white',
        close: 'top-3.5 end-4'
      }"
      @update:open="setArchiveModalOpen"
    >
      <template #body>
        <div class="flex flex-col">
          <div class="flex items-center justify-between gap-2 border-b border-neutral-200/80 bg-neutral-50/70 px-5 py-2.5 dark:border-neutral-800 dark:bg-neutral-900/50">
            <div class="inline-flex items-center gap-1">
              <button
                type="button"
                class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
                :class="archiveFilter === 'all' ? 'app-selected' : 'text-neutral-600 hover:bg-neutral-200/60 dark:text-neutral-300 dark:hover:bg-neutral-800'"
                @click="changeArchiveFilter('all')"
              >
                {{ $t('site.announcements.filters.all') }}
                <span class="ml-1 tabular-nums opacity-75">{{ numberFormatter.format(announcementTotal) }}</span>
              </button>
              <button
                type="button"
                class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
                :class="archiveFilter === 'unread' ? 'app-selected' : 'text-neutral-600 hover:bg-neutral-200/60 dark:text-neutral-300 dark:hover:bg-neutral-800'"
                @click="changeArchiveFilter('unread')"
              >
                {{ $t('site.announcements.filters.unread') }}
                <span class="ml-1 tabular-nums opacity-75">{{ numberFormatter.format(unreadAnnouncementCount) }}</span>
              </button>
            </div>
          </div>

          <div class="max-h-[60vh] overflow-y-auto">
            <div v-if="archivePending" class="divide-y divide-neutral-100 dark:divide-neutral-800">
              <div v-for="item in 4" :key="item" class="px-5 py-3.5">
                <div class="h-4 w-1/2 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
                <div class="mt-2 h-3 w-4/5 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
              </div>
            </div>
            <div v-else-if="archiveError" class="px-5 py-6 text-sm text-red-600 dark:text-red-300">
              {{ archiveError }}
            </div>
            <div v-else-if="archiveAnnouncements.length === 0" class="px-5 py-12 text-center text-sm text-neutral-500 dark:text-neutral-400">
              {{ archiveFilter === 'unread' ? $t('site.announcements.unreadEmpty') : $t('site.announcements.empty') }}
            </div>
            <div v-else class="divide-y divide-neutral-100 dark:divide-neutral-800/80">
              <article
                v-for="item in archiveAnnouncements"
                :key="item.id"
                class="flex items-start gap-2.5 px-5 py-3.5 transition hover:bg-neutral-50/80 dark:hover:bg-neutral-900/50"
              >
                <div
                  role="button"
                  tabindex="0"
                  class="group flex min-w-0 flex-1 cursor-pointer items-center gap-2.5 text-left"
                  @click="openAnnouncement(item)"
                  @keydown.enter.prevent="openAnnouncement(item)"
                  @keydown.space.prevent="openAnnouncement(item)"
                >
                  <span class="size-2 shrink-0 rounded-full" :class="item.isRead ? 'bg-neutral-300 dark:bg-neutral-700' : 'bg-primary'" />
                  <h3 class="min-w-0 flex-1 truncate text-sm font-semibold transition group-hover:text-primary-700 dark:group-hover:text-primary-300" :class="item.isRead ? 'text-neutral-600 dark:text-neutral-400' : 'text-neutral-950 dark:text-white'">
                    {{ item.title }}
                  </h3>
                  <span class="shrink-0 text-xs text-neutral-400 dark:text-neutral-500">
                    {{ formatRelativeDateTime(item.publishedAt || item.createdAt, locale) }}
                  </span>
                  <UIcon name="i-lucide-chevron-right" class="size-4 shrink-0 text-neutral-300 transition group-hover:text-primary dark:text-neutral-600" />
                </div>
              </article>
            </div>
          </div>

          <div v-if="archiveTotal > archivePageSize" class="border-t border-neutral-200/80 px-5 py-3 dark:border-neutral-800">
            <AppPager
              size="xs"
              :page="archivePage"
              :total="archiveTotal"
              :page-size="archivePageSize"
              :disabled="archivePending"
              @page-change="goToArchivePage"
            />
          </div>
        </div>
      </template>
    </UModal>

    <!-- Announcement Detail Modal with Reading Countdown & Auto-Advance -->
    <UModal
      :open="announcementModalOpen"
      :ui="{
        content: 'sm:max-w-2xl overflow-hidden',
        header: 'min-h-0 border-b border-neutral-200/80 bg-neutral-50/70 px-6 py-4 sm:px-6 dark:border-neutral-800 dark:bg-neutral-900/50',
        wrapper: 'min-w-0 flex-1 pr-8',
        body: 'p-0 sm:p-0',
        title: 'text-base font-semibold leading-snug text-neutral-950 dark:text-white',
        description: 'mt-1.5 text-xs text-neutral-500 dark:text-neutral-400',
        close: 'top-4 end-4'
      }"
      @update:open="setAnnouncementModalOpen"
    >
      <template #title>
        <div class="flex flex-wrap items-center gap-2">
          <span class="min-w-0 break-words">{{ selectedAnnouncement?.title || $t('site.announcements.title') }}</span>
          <span
            v-if="selectedAnnouncement"
            class="inline-flex shrink-0 items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-medium"
            :class="selectedAnnouncement.isRead
              ? 'border-emerald-200/90 bg-emerald-50 text-emerald-700 dark:border-emerald-500/25 dark:bg-emerald-500/15 dark:text-emerald-300'
              : 'border-primary/25 bg-primary/10 text-primary'"
          >
            <UIcon
              :name="selectedAnnouncement.isRead ? 'i-lucide-check-circle-2' : 'i-lucide-circle-dot'"
              class="size-3"
            />
            <span>{{ selectedAnnouncement.isRead ? $t('site.announcements.alreadyRead') : $t('site.announcements.filters.unread') }}</span>
          </span>
        </div>
      </template>

      <template #description>
        <div v-if="selectedAnnouncement" class="flex flex-wrap items-center gap-x-2.5 gap-y-1">
          <span class="inline-flex items-center gap-1">
            <UIcon name="i-lucide-clock" class="size-3.5 text-neutral-400 dark:text-neutral-500" />
            <span>{{ selectedAnnouncementDescription }}</span>
          </span>
          <template v-if="!selectedAnnouncement.isRead && remainingOtherUnreadCount > 0">
            <span class="text-neutral-300 dark:text-neutral-700">&middot;</span>
            <span class="font-medium text-primary">
              {{ $t('site.announcements.remainingUnread', { count: numberFormatter.format(remainingOtherUnreadCount) }) }}
            </span>
          </template>
        </div>
      </template>

      <template #body>
        <div ref="announcementBodyRef" class="max-h-[65vh] overflow-y-auto px-6 py-5">
          <div
            v-if="selectedAnnouncementContent"
            class="rich-text"
            v-html="selectedAnnouncementContent"
          />
        </div>
        <div
          v-if="selectedAnnouncement && !selectedAnnouncement.isRead"
          class="border-t border-neutral-200/80 bg-neutral-50/75 dark:border-neutral-800 dark:bg-neutral-900/60"
        >
          <div
            v-if="readTotalSeconds > 0"
            :key="selectedAnnouncement.id"
            class="h-0.5 w-full bg-neutral-200/70 dark:bg-neutral-800"
          >
            <div
              class="h-full bg-primary transition-[width] duration-1000 ease-linear"
              :style="{ width: `${readProgressPercent}%` }"
            />
          </div>
          <div class="flex flex-wrap items-center justify-between gap-3 px-6 py-3.5">
            <p class="flex items-center gap-1.5 text-xs text-neutral-500 dark:text-neutral-400">
              <UIcon
                :name="readRemainingSeconds > 0 ? 'i-lucide-hourglass' : (remainingOtherUnreadCount > 0 ? 'i-lucide-list-checks' : 'i-lucide-check-circle-2')"
                class="size-3.5 shrink-0"
                :class="readRemainingSeconds > 0 ? 'text-neutral-400 dark:text-neutral-500' : 'text-primary'"
              />
              <span>
                <template v-if="readRemainingSeconds > 0">
                  {{ $t('site.announcements.readHint') }}
                </template>
                <template v-else-if="remainingOtherUnreadCount > 0">
                  {{ $t('site.announcements.autoNextHint') }}
                </template>
                <template v-else>
                  {{ $t('site.announcements.readyToConfirm') }}
                </template>
              </span>
            </p>

            <UButton
              color="primary"
              size="sm"
              :icon="readRemainingSeconds > 0 || remainingOtherUnreadCount === 0 ? 'i-lucide-check' : undefined"
              :trailing-icon="readRemainingSeconds === 0 && remainingOtherUnreadCount > 0 ? 'i-lucide-arrow-right' : undefined"
              :loading="readingAnnouncementId === selectedAnnouncement.id"
              :disabled="readRemainingSeconds > 0 || readingAnnouncementId === selectedAnnouncement.id"
              @click="() => { void confirmSelectedAnnouncementRead() }"
            >
              {{ readRemainingSeconds > 0
                ? $t('site.announcements.confirmReadCountdown', { seconds: readRemainingSeconds })
                : (remainingOtherUnreadCount > 0
                  ? $t('site.announcements.confirmReadNext')
                  : $t('site.announcements.confirmRead')) }}
            </UButton>
          </div>
        </div>
      </template>
    </UModal>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import type { SiteAnnouncement } from '~/composables/useSite'
import { formatDateTime, formatRelativeDateTime } from '~/utils/format'
import { calculateAnnouncementReadSeconds } from '~/utils/ptVisual'
import { renderUserMarkdown } from '~/utils/richText'

defineProps<{
  claimableTaskCount: number
}>()

const { siteName } = useSiteBranding()
const { t, locale } = useI18n()
const localePath = useLocalePath()
const toast = useToast()
const { user, hasPermission } = useAuth()
const siteApi = useSite()

const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const announcements = ref<SiteAnnouncement[]>([])
const announcementTotal = ref(0)
const unreadTotal = ref(0)
const featuredUnreadAnnouncement = ref<SiteAnnouncement | null>(null)
const announcementError = ref('')
const readingAnnouncementId = ref(0)
const announcementModalOpen = ref(false)
const selectedAnnouncement = ref<SiteAnnouncement | null>(null)
const announcementBodyRef = ref<HTMLElement | null>(null)
const readTotalSeconds = ref(0)
const readRemainingSeconds = ref(0)
let readCountdownTimer: ReturnType<typeof setInterval> | undefined

const archiveModalOpen = ref(false)
const archiveFilter = ref<'all' | 'unread'>('all')
const archiveAnnouncements = ref<SiteAnnouncement[]>([])
const archiveTotal = ref(0)
const archivePage = ref(1)
const archivePageSize = 10
const archivePending = ref(false)
const archiveError = ref('')

const stripAnnouncements = computed(() => announcements.value.slice(0, 4))
const unreadAnnouncementCount = computed(() => unreadTotal.value)
const remainingOtherUnreadCount = computed(() => {
  const current = selectedAnnouncement.value
  if (!current || current.isRead) return unreadAnnouncementCount.value
  return Math.max(0, unreadAnnouncementCount.value - 1)
})
const readProgressPercent = computed(() => {
  if (readTotalSeconds.value <= 0) return 100
  return Math.min(100, Math.round(((readTotalSeconds.value - readRemainingSeconds.value) / readTotalSeconds.value) * 100))
})
const selectedAnnouncementContent = computed(() => renderUserMarkdown(selectedAnnouncement.value?.content || '').trim())
const selectedAnnouncementDescription = computed(() => {
  const item = selectedAnnouncement.value
  if (!item) return ''
  return formatDateTime(item.publishedAt || item.createdAt, locale.value)
})

onMounted(() => {
  void loadAnnouncements()
})

onBeforeUnmount(stopReadCountdown)

async function loadAnnouncements() {
  announcementError.value = ''
  try {
    const [latestData, unreadData] = await Promise.all([
      siteApi.listAnnouncements({ page: 1, size: 5 }),
      siteApi.listAnnouncements({ page: 1, size: 1, isRead: false })
    ])
    announcements.value = latestData.list || []
    announcementTotal.value = Number(latestData.total || announcements.value.length)
    unreadTotal.value = Number(unreadData.total || 0)
    featuredUnreadAnnouncement.value = unreadData.list?.[0] || null
  } catch (error) {
    announcements.value = []
    announcementTotal.value = 0
    unreadTotal.value = 0
    featuredUnreadAnnouncement.value = null
    announcementError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  }
}

async function syncFeaturedUnreadAnnouncement(excludeId?: number): Promise<SiteAnnouncement | null> {
  const current = featuredUnreadAnnouncement.value
  if (current && !current.isRead && current.id !== excludeId) {
    return current
  }

  const nextLocalUnread = announcements.value.find(entry => !entry.isRead && entry.id !== excludeId)
    || archiveAnnouncements.value.find(entry => !entry.isRead && entry.id !== excludeId)
    || null

  if (nextLocalUnread) {
    featuredUnreadAnnouncement.value = nextLocalUnread
    return nextLocalUnread
  }

  if (unreadTotal.value > 0) {
    try {
      const unreadData = await siteApi.listAnnouncements({ page: 1, size: 1, isRead: false })
      unreadTotal.value = Number(unreadData.total || 0)
      featuredUnreadAnnouncement.value = unreadData.list?.[0] || null
      return featuredUnreadAnnouncement.value
    } catch {
      featuredUnreadAnnouncement.value = null
      return null
    }
  }

  featuredUnreadAnnouncement.value = null
  return null
}

async function markAnnouncementRead(item: SiteAnnouncement): Promise<boolean> {
  if (item.isRead) return true

  readingAnnouncementId.value = item.id
  try {
    await siteApi.markAnnouncementRead(item.id)
    item.isRead = true
    const inLatest = announcements.value.find(entry => entry.id === item.id)
    if (inLatest) inLatest.isRead = true
    const inArchive = archiveAnnouncements.value.find(entry => entry.id === item.id)
    if (inArchive) inArchive.isRead = true
    unreadTotal.value = Math.max(0, unreadTotal.value - 1)

    await syncFeaturedUnreadAnnouncement(item.id)

    if (archiveModalOpen.value && archiveFilter.value === 'unread') {
      archiveAnnouncements.value = archiveAnnouncements.value.filter(entry => entry.id !== item.id)
      archiveTotal.value = Math.max(0, archiveTotal.value - 1)
    }
    return true
  } catch (error) {
    toast.add({
      title: error instanceof ApiError ? error.message : t('common.requestFailed'),
      color: 'error'
    })
    return false
  } finally {
    readingAnnouncementId.value = 0
  }
}

function openAllAnnouncements(filter: 'all' | 'unread' = 'all') {
  archiveFilter.value = filter
  archivePage.value = 1
  archiveModalOpen.value = true
  void loadArchiveAnnouncements()
}

function setArchiveModalOpen(value: boolean) {
  archiveModalOpen.value = value
}

function changeArchiveFilter(filter: 'all' | 'unread') {
  if (archiveFilter.value === filter) return
  archiveFilter.value = filter
  archivePage.value = 1
  void loadArchiveAnnouncements()
}

function goToArchivePage(nextPage: number) {
  archivePage.value = Math.max(1, nextPage)
  void loadArchiveAnnouncements()
}

async function loadArchiveAnnouncements() {
  archivePending.value = true
  archiveError.value = ''
  try {
    const data = await siteApi.listAnnouncements({
      page: archivePage.value,
      size: archivePageSize,
      isRead: archiveFilter.value === 'unread' ? false : undefined
    })
    archiveAnnouncements.value = data.list || []
    archiveTotal.value = Number(data.total || 0)
    if (archiveFilter.value === 'unread') {
      unreadTotal.value = archiveTotal.value
    } else {
      announcementTotal.value = archiveTotal.value
    }
  } catch (error) {
    archiveAnnouncements.value = []
    archiveTotal.value = 0
    archiveError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    archivePending.value = false
  }
}

function openAnnouncement(item: SiteAnnouncement) {
  selectedAnnouncement.value = item
  announcementModalOpen.value = true
  startReadCountdown(item)
  void nextTick(() => {
    if (announcementBodyRef.value) {
      announcementBodyRef.value.scrollTop = 0
    }
  })
}

function setAnnouncementModalOpen(value: boolean) {
  announcementModalOpen.value = value
  if (!value) {
    stopReadCountdown()
  }
}

function startReadCountdown(item: SiteAnnouncement) {
  stopReadCountdown()
  if (item.isRead) {
    readTotalSeconds.value = 0
    readRemainingSeconds.value = 0
    return
  }
  const seconds = calculateAnnouncementReadSeconds(item.content)
  readTotalSeconds.value = seconds
  readRemainingSeconds.value = seconds
  readCountdownTimer = setInterval(() => {
    if (readRemainingSeconds.value <= 1) {
      readRemainingSeconds.value = 0
      stopReadCountdown()
      return
    }
    readRemainingSeconds.value -= 1
  }, 1000)
}

function stopReadCountdown() {
  if (!readCountdownTimer) return
  clearInterval(readCountdownTimer)
  readCountdownTimer = undefined
}

async function confirmSelectedAnnouncementRead() {
  const item = selectedAnnouncement.value
  if (!item || item.isRead || readRemainingSeconds.value > 0) return
  const ok = await markAnnouncementRead(item)
  if (!ok) return

  const nextUnread = await syncFeaturedUnreadAnnouncement(item.id)
  if (nextUnread) {
    openAnnouncement(nextUnread)
    return
  }
  setAnnouncementModalOpen(false)
}
</script>

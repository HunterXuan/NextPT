<template>
  <div class="min-h-[calc(100vh-4rem)] py-5">
    <div class="w-full space-y-4 px-3 sm:px-4 lg:px-6">
      <section class="app-banner flex flex-wrap items-center justify-between gap-3 px-4 py-3.5 sm:px-5">
        <div class="flex min-w-0 items-center gap-3">
          <span class="app-selected flex size-9 shrink-0 items-center justify-center rounded-lg border border-primary/20">
            <UIcon name="i-lucide-captions" class="size-4.5" />
          </span>
          <div class="min-w-0">
            <h1 class="truncate text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('catalog.subtitles.title') }}</h1>
            <p class="mt-0.5 text-xs tabular-nums text-neutral-500 dark:text-neutral-400">
              {{ pending || errorMessage ? $t('catalog.subtitles.title') : $t('common.pagination.total', { total }) }}
            </p>
          </div>
        </div>

        <UButton color="neutral" variant="outline" size="sm" icon="i-lucide-library" :to="localePath('/catalog/torrents')">
          {{ $t('catalog.torrents.metaTitle') }}
        </UButton>
      </section>

      <section class="app-card overflow-hidden">
        <div class="hidden grid-cols-[minmax(0,1fr)_86px_92px_126px_96px_112px_76px] items-center gap-2 border-b border-neutral-200/80 bg-neutral-50/80 px-3 py-2 text-xs font-semibold text-neutral-500 lg:grid dark:border-neutral-800 dark:bg-neutral-950/50 dark:text-neutral-400">
          <span>{{ $t('catalog.subtitles.table.file') }}</span>
          <span class="text-center">{{ $t('catalog.subtitles.table.language') }}</span>
          <span class="text-center">{{ $t('catalog.subtitles.table.torrent') }}</span>
          <span>{{ $t('catalog.subtitles.table.uploader') }}</span>
          <span class="text-right">{{ $t('catalog.subtitles.table.size') }}</span>
          <span class="text-right">{{ $t('catalog.subtitles.table.createdAt') }}</span>
          <span class="text-center">{{ $t('catalog.subtitles.table.actions') }}</span>
        </div>

        <div v-if="pending && subtitles.length === 0" class="divide-y divide-neutral-200/80 dark:divide-neutral-800/80">
          <div v-for="index in 8" :key="index" class="grid gap-3 px-3 py-3 lg:grid-cols-[minmax(0,1fr)_86px_92px_126px_96px_112px_76px] lg:items-center lg:gap-2">
            <div class="space-y-2">
              <div class="h-4 w-3/4 animate-pulse rounded bg-neutral-200 dark:bg-neutral-800" />
              <div class="h-3 w-1/2 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800/70" />
            </div>
            <div class="h-5 w-14 animate-pulse rounded bg-neutral-100 lg:justify-self-center dark:bg-neutral-800/70" />
            <div class="h-4 w-16 animate-pulse rounded bg-neutral-100 lg:justify-self-center dark:bg-neutral-800/70" />
            <div class="h-4 w-24 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800/70" />
            <div class="h-4 w-16 animate-pulse rounded bg-neutral-100 lg:justify-self-end dark:bg-neutral-800/70" />
            <div class="h-4 w-20 animate-pulse rounded bg-neutral-100 lg:justify-self-end dark:bg-neutral-800/70" />
            <div class="h-7 w-14 animate-pulse rounded-md bg-neutral-100 lg:justify-self-center dark:bg-neutral-800/70" />
          </div>
        </div>

        <div v-else-if="errorMessage" class="flex flex-col items-center justify-center px-4 py-16 text-center">
          <UIcon name="i-lucide-circle-alert" class="size-9 text-red-500" />
          <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ errorMessage }}</p>
          <UButton class="mt-4" color="neutral" variant="outline" size="sm" icon="i-lucide-refresh-cw" @click="loadSubtitles">
            {{ $t('common.retry') }}
          </UButton>
        </div>

        <div v-else-if="subtitles.length === 0" class="flex flex-col items-center justify-center px-4 py-16 text-center">
          <UIcon name="i-lucide-captions-off" class="size-9 text-neutral-400" />
          <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ $t('catalog.subtitles.empty.title') }}</p>
          <p class="mt-1 max-w-md text-sm text-neutral-500 dark:text-neutral-400">{{ $t('catalog.subtitles.empty.description') }}</p>
        </div>

        <div v-else class="divide-y divide-neutral-200/80 dark:divide-neutral-800/80" :class="pending ? 'opacity-60 transition-opacity' : ''">
          <article
            v-for="subtitle in subtitles"
            :key="subtitle.id"
            class="grid gap-3 px-3 py-3 transition-colors even:bg-neutral-50/75 hover:bg-primary/[0.04] lg:grid-cols-[minmax(0,1fr)_86px_92px_126px_96px_112px_76px] lg:items-center lg:gap-2 lg:py-2.5 dark:even:bg-neutral-800/25 dark:hover:bg-primary/[0.08]"
          >
            <div class="min-w-0">
              <h2 class="truncate text-sm font-medium leading-5 text-neutral-950 dark:text-white" :title="subtitleFileName(subtitle)">
                {{ subtitleFileName(subtitle) }}
              </h2>
              <div class="mt-1.5 flex flex-wrap items-center gap-x-2.5 gap-y-1 text-xs text-neutral-500 lg:hidden dark:text-neutral-400">
                <UBadge color="neutral" variant="soft" size="sm">{{ subtitleLanguageLabel(subtitle.language) }}</UBadge>
                <span class="tabular-nums">{{ formatBytes(subtitle.size) }}</span>
                <span :title="formatDateTime(subtitle.createdAt, locale)">{{ formatDateOnly(subtitle.createdAt, locale) }}</span>
                <IamUserPopover v-if="!subtitle.anonymous && subtitle.uploader?.id" :user="subtitle.uploader" :fallback="uploaderName(subtitle)" />
                <span v-else-if="subtitle.anonymous && subtitle.uploader?.id" class="inline-flex items-center gap-1">
                  <span>{{ $t('catalog.torrents.anonymous') }}</span>
                  <span>(<IamUserPopover :user="subtitle.uploader" class="inline text-neutral-600 dark:text-neutral-300" />)</span>
                </span>
                <span v-else>{{ uploaderName(subtitle) }}</span>
              </div>
            </div>

            <div class="hidden justify-center lg:flex">
              <UBadge color="neutral" variant="soft" size="sm">{{ subtitleLanguageLabel(subtitle.language) }}</UBadge>
            </div>

            <NuxtLink
              :to="localePath(`/catalog/torrents/${subtitle.torrentId}`)"
              class="hidden min-w-0 justify-center gap-1 text-sm font-medium tabular-nums text-primary-700 hover:text-primary-800 lg:inline-flex dark:text-primary-300 dark:hover:text-primary-200"
              :title="$t('catalog.subtitles.actions.openTorrent')"
            >
              <UIcon name="i-lucide-arrow-up-right" class="size-4" />
              #{{ subtitle.torrentId }}
            </NuxtLink>

            <IamUserPopover
              v-if="!subtitle.anonymous && subtitle.uploader?.id"
              :user="subtitle.uploader"
              :fallback="uploaderName(subtitle)"
              class="hidden truncate text-sm text-neutral-600 lg:block dark:text-neutral-300"
            />
            <span
              v-else-if="subtitle.anonymous && subtitle.uploader?.id"
              class="hidden items-center gap-1 truncate text-sm text-neutral-500 lg:inline-flex dark:text-neutral-400"
              :title="uploaderName(subtitle)"
            >
              <span class="shrink-0">{{ $t('catalog.torrents.anonymous') }}</span>
              <span class="truncate">(<IamUserPopover :user="subtitle.uploader" class="inline text-neutral-700 dark:text-neutral-200" />)</span>
            </span>
            <p v-else class="hidden truncate text-sm text-neutral-600 lg:block dark:text-neutral-300" :title="uploaderName(subtitle)">{{ uploaderName(subtitle) }}</p>
            <p class="hidden text-right text-sm font-medium tabular-nums text-neutral-950 lg:block dark:text-white">{{ formatBytes(subtitle.size) }}</p>
            <p class="hidden text-right text-sm tabular-nums text-neutral-500 lg:block dark:text-neutral-400" :title="formatDateTime(subtitle.createdAt, locale)">
              {{ formatDateOnly(subtitle.createdAt, locale) }}
            </p>

            <div class="hidden justify-center gap-1 lg:flex">
              <AppPermissionButton
                :permission="Permission.CatalogSubtitleDownload"
                color="neutral"
                variant="ghost"
                size="xs"
                icon="i-lucide-download"
                :tooltip="$t('catalog.subtitles.actions.download')"
                :loading="downloadPendingId === subtitle.id"
                :disabled="downloadPendingId > 0"
                :aria-label="$t('catalog.subtitles.actions.download')"
                @click="handleDownload(subtitle)"
              />
              <UTooltip
                :text="$t('catalog.subtitles.actions.report')"
                :content="{ side: 'top', sideOffset: 8 }"
                :delay-duration="120"
              >
                <UButton
                  color="neutral"
                  :variant="activeReportId === subtitle.id ? 'soft' : 'ghost'"
                  size="xs"
                  icon="i-lucide-flag"
                  :aria-label="$t('catalog.subtitles.actions.report')"
                  @click="startReport(subtitle.id)"
                />
              </UTooltip>
            </div>

            <div class="flex flex-wrap items-center gap-2 lg:hidden">
              <UButton color="neutral" variant="outline" size="xs" icon="i-lucide-arrow-up-right" :to="localePath(`/catalog/torrents/${subtitle.torrentId}`)">
                #{{ subtitle.torrentId }}
              </UButton>
              <AppPermissionButton
                :permission="Permission.CatalogSubtitleDownload"
                color="neutral"
                variant="outline"
                size="xs"
                icon="i-lucide-download"
                :tooltip="$t('catalog.subtitles.actions.download')"
                :loading="downloadPendingId === subtitle.id"
                :disabled="downloadPendingId > 0"
                @click="handleDownload(subtitle)"
              >
                {{ $t('catalog.subtitles.actions.download') }}
              </AppPermissionButton>
              <UButton color="neutral" :variant="activeReportId === subtitle.id ? 'soft' : 'ghost'" size="xs" icon="i-lucide-flag" @click="startReport(subtitle.id)">
                {{ $t('catalog.subtitles.actions.report') }}
              </UButton>
            </div>

            <form v-if="activeReportId === subtitle.id" class="grid gap-2 rounded-md border border-neutral-200 bg-neutral-50 p-3 lg:col-span-7 dark:border-neutral-800 dark:bg-neutral-950" @submit.prevent="handleReport(subtitle.id)">
              <UTextarea v-model="reportReason" :rows="2" :placeholder="$t('catalog.subtitles.report.reason')" :disabled="reportPending" />
              <div class="flex flex-wrap items-center justify-between gap-2">
                <p v-if="reportReason.trim().length > 0 && reportReason.trim().length < 5" class="text-xs text-neutral-500 dark:text-neutral-400">
                  {{ $t('catalog.subtitles.report.minLengthHint') }}
                </p>
                <span v-else />
                <div class="flex items-center gap-2">
                  <UButton color="neutral" variant="ghost" size="xs" type="button" @click="() => { activeReportId = 0 }">{{ $t('common.cancel') }}</UButton>
                  <UButton color="error" variant="soft" size="xs" type="submit" :loading="reportPending" :disabled="reportReason.trim().length < 5">
                    {{ $t('catalog.subtitles.report.submit') }}
                  </UButton>
                </div>
              </div>
            </form>
          </article>
        </div>

        <div
          v-if="!errorMessage && total > 0"
          class="border-t border-neutral-200/80 px-4 py-3 dark:border-neutral-800/80"
        >
          <AppPager
            :page="page"
            :total="total"
            :page-size="size"
            :page-size-options="pageSizes"
            :disabled="pending"
            @page-change="goToPage"
            @page-size-change="handlePageSizeChange"
          />
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import type { SubtitleItem } from '~/composables/useCatalogTorrents'
import { subtitleLanguageLabel } from '~/utils/catalogPresentation'
import { downloadBlob } from '~/utils/download'
import { formatBytes, formatDateOnly, formatDateTime } from '~/utils/format'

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

const subtitles = ref<SubtitleItem[]>([])
const total = ref(0)
const page = ref(readPositiveIntQuery('page', 1))
const selectedSize = ref(String(readPageSizeQuery()))
const pending = ref(true)
const errorMessage = ref('')
const downloadPendingId = ref(0)
const activeReportId = ref(0)
const reportPending = ref(false)
const reportReason = ref('')
const pageSizes = [20, 50, 100]
let loadSeq = 0

const size = computed(() => Number(selectedSize.value))
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / size.value)))
const canDownloadSubtitle = computed(() => hasPermission(Permission.CatalogSubtitleDownload))

useHead(() => ({
  title: t('catalog.subtitles.metaTitle')
}))

onMounted(() => {
  void loadSubtitles()
})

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

async function loadSubtitles() {
  const seq = ++loadSeq
  pending.value = true
  errorMessage.value = ''
  syncQuery()

  try {
    let data = await catalogTorrents.listAllSubtitles(page.value, size.value)
    if (seq !== loadSeq) return
    const nextTotal = data.total || 0
    const nextTotalPages = Math.max(1, Math.ceil(nextTotal / size.value))
    if (page.value > nextTotalPages) {
      page.value = nextTotalPages
      data = await catalogTorrents.listAllSubtitles(page.value, size.value)
      if (seq !== loadSeq) return
    }
    subtitles.value = data.list || []
    total.value = data.total || 0
  } catch (error) {
    if (seq !== loadSeq) return
    subtitles.value = []
    total.value = 0
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    if (seq === loadSeq) pending.value = false
  }
}

function goToPage(nextPage: number) {
  page.value = Math.min(Math.max(1, nextPage), totalPages.value)
  void loadSubtitles()
  if (import.meta.client) window.scrollTo({ top: 0, behavior: 'smooth' })
}

function handlePageSizeChange(nextSize: number) {
  selectedSize.value = String(nextSize)
  page.value = 1
  void loadSubtitles()
}

function syncQuery() {
  void router.replace({
    query: {
      ...route.query,
      page: page.value > 1 ? String(page.value) : undefined,
      size: size.value !== 50 ? String(size.value) : undefined
    }
  })
}

function subtitleFileName(subtitle: SubtitleItem) {
  return subtitle.fileName || `subtitle-${subtitle.id}`
}

function uploaderName(subtitle: SubtitleItem) {
  if (subtitle.anonymous) {
    const name = rawUploaderName(subtitle)
    return name ? t('catalog.torrents.anonymousOwner', { name }) : t('catalog.torrents.anonymous')
  }
  return subtitle.uploader?.id > 0 ? rawUploaderName(subtitle) : '-'
}

function rawUploaderName(subtitle: SubtitleItem) {
  return subtitle.uploader?.username || (subtitle.uploader?.id > 0 ? `#${subtitle.uploader.id}` : '')
}

async function handleDownload(subtitle: SubtitleItem) {
  if (!canDownloadSubtitle.value || downloadPendingId.value > 0) return

  downloadPendingId.value = subtitle.id
  try {
    const out = await catalogTorrents.downloadSubtitle(subtitle.id)
    downloadBlob(out.blob, out.filename || subtitle.fileName || `subtitle-${subtitle.id}`)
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

function startReport(subtitleId: number) {
  activeReportId.value = activeReportId.value === subtitleId ? 0 : subtitleId
  reportReason.value = ''
}

async function handleReport(subtitleId: number) {
  const reason = reportReason.value.trim()
  if (reportPending.value || reason.length < 5) return

  reportPending.value = true
  try {
    await catalogTorrents.reportSubtitle(subtitleId, reason)
    activeReportId.value = 0
    reportReason.value = ''
    toast.add({
      title: t('catalog.subtitles.report.success'),
      color: 'success',
      icon: 'i-lucide-check-circle'
    })
  } catch (error) {
    toast.add({
      title: error instanceof ApiError ? error.message : t('common.requestFailed'),
      color: 'error',
      icon: 'i-lucide-circle-alert'
    })
  } finally {
    reportPending.value = false
  }
}
</script>

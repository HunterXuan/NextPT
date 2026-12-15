<template>
  <section id="torrent-subtitles" class="app-card scroll-mt-24 overflow-hidden">
    <button
      type="button"
      class="flex w-full items-center justify-between gap-4 px-4 py-3 text-left transition hover:bg-neutral-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-200 dark:hover:bg-neutral-950 dark:focus-visible:ring-primary-900"
      :aria-expanded="open"
      @click="togglePanel"
    >
      <div class="flex min-w-0 items-center gap-2">
        <UIcon name="i-lucide-captions" class="size-4 shrink-0 text-primary" />
        <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('catalog.torrents.detail.subtitles.title') }}</h2>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <UBadge v-if="subtitlesLoaded" color="neutral" variant="soft">
          {{ $t('catalog.torrents.detail.subtitles.summary', { count: numberFormatter.format(subtitleTotal) }) }}
        </UBadge>
        <UIcon :name="open ? 'i-lucide-chevron-up' : 'i-lucide-chevron-down'" class="size-4 text-neutral-400" />
      </div>
    </button>

    <div v-if="open" class="border-t border-neutral-200 p-4 dark:border-neutral-800">
      <form
        v-if="canCreateSubtitle"
        class="flex flex-col gap-2 rounded-md border border-neutral-200 bg-neutral-50 p-2.5 md:flex-row md:items-center dark:border-neutral-800 dark:bg-neutral-950"
        @submit.prevent="handleSubtitleUpload"
      >
        <label class="flex h-8 min-w-0 flex-1 cursor-pointer items-center gap-2 rounded-md border border-neutral-200 bg-white px-2.5 text-xs text-neutral-700 transition hover:border-neutral-300 dark:border-neutral-700 dark:bg-neutral-900 dark:text-neutral-200 dark:hover:border-neutral-600">
          <UIcon name="i-lucide-file-up" class="size-3.5 shrink-0 text-neutral-400" />
          <span class="min-w-0 truncate">{{ selectedSubtitleFile?.name || $t('catalog.torrents.detail.subtitles.choose') }}</span>
          <input
            :key="subtitleFileInputKey"
            class="sr-only"
            type="file"
            accept=".srt,.ass,.ssa,.vtt,.sub,.sup,.idx,.zip,.rar,.7z"
            :disabled="subtitleUploadPending"
            @change="handleSubtitleFileChange"
          >
        </label>
        <USelect
          v-model="subtitleForm.language"
          class="w-full shrink-0 md:w-36"
          size="sm"
          :ui="{ base: 'h-8 w-full' }"
          :items="subtitleLanguageOptions"
          value-key="value"
          :disabled="subtitleUploadPending"
        />
        <div class="flex h-8 shrink-0 items-center justify-between gap-2 rounded-md border border-neutral-200 bg-white px-2.5 text-xs font-medium text-neutral-700 dark:border-neutral-700 dark:bg-neutral-900 dark:text-neutral-200">
          <span>{{ $t('catalog.torrents.detail.subtitles.anonymous') }}</span>
          <USwitch v-model="subtitleForm.anonymous" size="xs" :disabled="subtitleUploadPending" />
        </div>
        <AppPermissionButton
          :permission="Permission.CatalogSubtitleCreate"
          type="submit"
          color="primary"
          size="sm"
          class="h-8 shrink-0 justify-center px-3"
          icon="i-lucide-upload"
          :tooltip="$t('catalog.torrents.detail.subtitles.upload')"
          :loading="subtitleUploadPending"
          :disabled="!selectedSubtitleFile || !subtitleForm.language || subtitleUploadPending"
        >
          {{ $t('catalog.torrents.detail.subtitles.upload') }}
        </AppPermissionButton>
      </form>

      <div v-if="subtitlesError" class="mt-4 flex items-center justify-between gap-3 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700 dark:border-red-900/70 dark:bg-red-950/40 dark:text-red-200">
        <span>{{ subtitlesError }}</span>
        <UButton color="error" variant="ghost" size="xs" icon="i-lucide-refresh-cw" @click="loadSubtitles(subtitlePage)">
          {{ $t('common.retry') }}
        </UButton>
      </div>

      <div v-if="subtitlesPending && subtitles.length === 0" class="mt-4 space-y-2">
        <div v-for="item in 3" :key="item" class="h-14 animate-pulse rounded-md bg-neutral-100 dark:bg-neutral-800" />
      </div>
      <div v-else-if="!subtitlesError && subtitles.length === 0" class="mt-3 rounded-md border border-dashed border-neutral-200 px-4 py-6 text-center text-xs text-neutral-500 dark:border-neutral-800 dark:text-neutral-400">
        {{ $t('catalog.torrents.detail.subtitles.empty') }}
      </div>
      <div v-else-if="subtitles.length > 0" class="mt-4 overflow-hidden rounded-md border border-neutral-200 dark:border-neutral-800">
        <div v-for="subtitle in subtitles" :key="subtitle.id" class="grid gap-3 border-b border-neutral-100 px-3 py-3 last:border-b-0 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center dark:border-neutral-800">
          <div class="min-w-0">
            <div class="flex min-w-0 items-center gap-2">
              <UIcon name="i-lucide-captions" class="size-4 shrink-0 text-primary-500" />
              <p class="truncate text-sm font-medium text-neutral-950 dark:text-white">{{ subtitle.fileName }}</p>
              <UBadge color="neutral" variant="soft" size="sm">{{ subtitleLanguageLabel(subtitle.language) }}</UBadge>
            </div>
            <div class="mt-1 flex flex-wrap items-center gap-1.5 text-xs text-neutral-500 dark:text-neutral-400">
              <IamUserPopover
                v-if="!subtitle.anonymous && subtitle.uploader?.id"
                :user="subtitle.uploader"
                :fallback="subtitleUploaderName(subtitle)"
              />
              <span v-else-if="subtitle.anonymous && subtitle.uploader?.id" class="inline-flex items-center gap-1">
                <span>{{ $t('catalog.torrents.anonymous') }}</span>
                <span>(<IamUserPopover :user="subtitle.uploader" class="inline text-neutral-600 dark:text-neutral-300" />)</span>
              </span>
              <span v-else>{{ subtitleUploaderName(subtitle) }}</span>
              <span>·</span>
              <span class="tabular-nums">{{ formatBytes(subtitle.size) }}</span>
              <span>·</span>
              <span>{{ formatDateTime(subtitle.createdAt, locale) }}</span>
            </div>
          </div>
          <div class="flex items-center gap-2">
            <AppPermissionButton
              :permission="Permission.CatalogSubtitleDownload"
              color="neutral"
              variant="outline"
              size="xs"
              icon="i-lucide-download"
              :tooltip="$t('catalog.torrents.detail.subtitles.download')"
              :loading="subtitleDownloadPendingId === subtitle.id"
              :disabled="subtitleDownloadPendingId > 0"
              @click="handleSubtitleDownload(subtitle)"
            >
              {{ $t('catalog.torrents.detail.subtitles.download') }}
            </AppPermissionButton>
            <UButton color="neutral" :variant="activeSubtitleReportId === subtitle.id ? 'soft' : 'ghost'" size="xs" icon="i-lucide-flag" @click="startSubtitleReport(subtitle.id)">
              {{ $t('catalog.torrents.detail.actions.report') }}
            </UButton>
          </div>
          <form v-if="activeSubtitleReportId === subtitle.id" class="grid gap-2 rounded-md border border-neutral-200 bg-neutral-50 p-3 sm:col-span-2 dark:border-neutral-800 dark:bg-neutral-950" @submit.prevent="handleSubtitleReport(subtitle.id)">
            <UTextarea v-model="subtitleReportReason" :rows="2" :placeholder="$t('catalog.torrents.detail.report.reason')" :disabled="reportPending" />
            <div class="flex flex-wrap items-center justify-between gap-2">
              <p v-if="subtitleReportReason.trim().length > 0 && subtitleReportReason.trim().length < 5" class="text-xs text-neutral-500 dark:text-neutral-400">
                {{ $t('catalog.subtitles.report.minLengthHint') }}
              </p>
              <span v-else />
              <div class="flex items-center gap-2">
                <UButton color="neutral" variant="ghost" size="xs" type="button" @click="() => { activeSubtitleReportId = 0 }">{{ $t('common.cancel') }}</UButton>
                <UButton color="error" variant="soft" size="xs" type="submit" :loading="reportPending" :disabled="subtitleReportReason.trim().length < 5">
                  {{ $t('catalog.torrents.detail.report.submit') }}
                </UButton>
              </div>
            </div>
          </form>
        </div>
      </div>

      <AppPager
        v-if="!subtitlesError && subtitleTotal > subtitleSize"
        class="mt-4 border-t border-neutral-200 pt-4 dark:border-neutral-800"
        size="xs"
        :page="subtitlePage"
        :total="subtitleTotal"
        :page-size="subtitleSize"
        :disabled="subtitlesPending"
        @page-change="loadSubtitles"
      />
    </div>
  </section>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import type { SubtitleItem } from '~/composables/useCatalogTorrents'
import { SUBTITLE_LANGUAGE_OPTIONS, subtitleLanguageLabel } from '~/utils/catalogPresentation'
import { downloadBlob } from '~/utils/download'
import { formatBytes, formatDateTime } from '~/utils/format'

const props = defineProps<{
  torrentId: number
  open: boolean
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
}>()

const { t, locale } = useI18n()
const toast = useToast()
const catalogTorrents = useCatalogTorrents()
const { hasPermission } = useAuth()

const subtitles = ref<SubtitleItem[]>([])
const subtitleTotal = ref(0)
const subtitlePage = ref(1)
const subtitleSize = 10
const subtitlesPending = ref(false)
const subtitlesLoaded = ref(false)
const subtitlesError = ref('')
const selectedSubtitleFile = ref<File | null>(null)
const subtitleFileInputKey = ref(0)
const subtitleUploadPending = ref(false)
const subtitleDownloadPendingId = ref(0)
const activeSubtitleReportId = ref(0)
const subtitleReportReason = ref('')
const reportPending = ref(false)
const subtitleForm = reactive({
  language: 'zh-CN',
  anonymous: false
})

const subtitleLanguageOptions: Array<{ value: string; label: string }> = SUBTITLE_LANGUAGE_OPTIONS.map(option => ({ ...option }))
const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const canCreateSubtitle = computed(() => hasPermission(Permission.CatalogSubtitleCreate))
const canDownloadSubtitle = computed(() => hasPermission(Permission.CatalogSubtitleDownload))
const canUploadSubtitle = computed(() => Boolean(canCreateSubtitle.value && selectedSubtitleFile.value && subtitleForm.language && !subtitleUploadPending.value))

watch(
  () => props.torrentId,
  () => {
    subtitles.value = []
    subtitleTotal.value = 0
    subtitlePage.value = 1
    subtitlesLoaded.value = false
    subtitlesError.value = ''
    selectedSubtitleFile.value = null
    subtitleFileInputKey.value += 1
    activeSubtitleReportId.value = 0
    subtitleReportReason.value = ''
  }
)

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen && !subtitlesLoaded.value && !subtitlesPending.value) {
      void loadSubtitles(1)
    }
  },
  { immediate: true }
)

function togglePanel() {
  emit('update:open', !props.open)
}

async function loadSubtitles(page = subtitlePage.value) {
  const id = props.torrentId
  if (id <= 0 || subtitlesPending.value) return

  subtitlePage.value = Math.max(1, page)
  subtitlesPending.value = true
  subtitlesError.value = ''
  try {
    const data = await catalogTorrents.listSubtitles(id, subtitlePage.value, subtitleSize)
    if (id !== props.torrentId) return
    subtitles.value = data.list || []
    subtitleTotal.value = data.total || 0
    subtitlesLoaded.value = true

    const totalPages = Math.max(1, Math.ceil(subtitleTotal.value / subtitleSize))
    if (subtitlePage.value > totalPages) {
      subtitlePage.value = totalPages
      const nextData = await catalogTorrents.listSubtitles(id, subtitlePage.value, subtitleSize)
      if (id !== props.torrentId) return
      subtitles.value = nextData.list || []
      subtitleTotal.value = nextData.total || 0
    }
  } catch (error) {
    if (id !== props.torrentId) return
    subtitles.value = []
    subtitleTotal.value = 0
    subtitlesLoaded.value = false
    subtitlesError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    subtitlesPending.value = false
  }
}

function handleSubtitleFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  selectedSubtitleFile.value = input.files?.[0] || null
}

function subtitleUploaderName(subtitle: SubtitleItem) {
  if (subtitle.anonymous) {
    const name = rawSubtitleUploaderName(subtitle)
    return name ? t('catalog.torrents.anonymousOwner', { name }) : t('catalog.torrents.anonymous')
  }
  return subtitle.uploader?.id > 0 ? rawSubtitleUploaderName(subtitle) : '-'
}

function rawSubtitleUploaderName(subtitle: SubtitleItem) {
  return subtitle.uploader?.username || (subtitle.uploader?.id > 0 ? `#${subtitle.uploader.id}` : '')
}

async function handleSubtitleUpload() {
  if (!canUploadSubtitle.value || !selectedSubtitleFile.value) return

  subtitleUploadPending.value = true
  try {
    await catalogTorrents.uploadSubtitle(props.torrentId, selectedSubtitleFile.value, subtitleForm.language, subtitleForm.anonymous)
    selectedSubtitleFile.value = null
    subtitleFileInputKey.value += 1
    toast.add({
      title: t('catalog.torrents.detail.subtitles.uploaded'),
      color: 'success',
      icon: 'i-lucide-check-circle'
    })
    await loadSubtitles(1)
  } catch (error) {
    toast.add({
      title: error instanceof ApiError ? error.message : t('common.requestFailed'),
      color: 'error',
      icon: 'i-lucide-circle-alert'
    })
  } finally {
    subtitleUploadPending.value = false
  }
}

async function handleSubtitleDownload(subtitle: SubtitleItem) {
  if (!canDownloadSubtitle.value || subtitleDownloadPendingId.value > 0) return

  subtitleDownloadPendingId.value = subtitle.id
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
    subtitleDownloadPendingId.value = 0
  }
}

function startSubtitleReport(subtitleId: number) {
  activeSubtitleReportId.value = activeSubtitleReportId.value === subtitleId ? 0 : subtitleId
  subtitleReportReason.value = ''
}

async function handleSubtitleReport(subtitleId: number) {
  if (reportPending.value) return

  const reason = subtitleReportReason.value.trim()
  if (reason.length < 5) return

  reportPending.value = true
  try {
    await catalogTorrents.reportSubtitle(subtitleId, reason)
    activeSubtitleReportId.value = 0
    subtitleReportReason.value = ''
    toast.add({
      title: t('catalog.torrents.detail.report.success'),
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

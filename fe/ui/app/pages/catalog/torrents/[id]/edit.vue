<template>
  <div class="min-h-[calc(100vh-4rem)] py-5">
    <div class="w-full space-y-4 px-3 sm:px-4 lg:px-6">
      <section class="app-banner flex flex-wrap items-center justify-between gap-3 px-4 py-3.5 sm:px-5">
        <div class="flex min-w-0 items-center gap-3">
          <span class="app-selected flex size-9 shrink-0 items-center justify-center rounded-lg border border-primary/20">
            <UIcon name="i-lucide-pen-line" class="size-4.5" />
          </span>
          <div class="min-w-0">
            <h1 class="truncate text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('catalog.torrents.edit.title') }}</h1>
            <p v-if="torrentId > 0" class="mt-0.5 text-xs tabular-nums text-neutral-500 dark:text-neutral-400">#{{ torrentId }}</p>
          </div>
        </div>
        <UButton
          v-if="torrentId > 0"
          color="neutral"
          variant="outline"
          size="xs"
          icon="i-lucide-arrow-left"
          :to="localePath(`/catalog/torrents/${torrentId}`)"
        >
          {{ $t('catalog.torrents.edit.back') }}
        </UButton>
      </section>

      <div v-if="pending" class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_340px]">
        <div class="app-card h-96 animate-pulse" />
        <div class="app-card h-64 animate-pulse" />
      </div>

      <div v-else-if="errorMessage" class="app-card flex flex-col items-center justify-center px-4 py-16 text-center">
        <UIcon name="i-lucide-circle-alert" class="size-9 text-red-500" />
        <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ errorMessage }}</p>
        <div class="mt-4 flex flex-wrap items-center justify-center gap-2">
          <UButton color="neutral" variant="outline" size="sm" icon="i-lucide-refresh-cw" @click="loadPage">
            {{ $t('common.retry') }}
          </UButton>
          <UButton color="neutral" variant="ghost" size="sm" icon="i-lucide-arrow-left" :to="torrentId > 0 ? localePath(`/catalog/torrents/${torrentId}`) : localePath('/catalog/torrents')">
            {{ $t('catalog.torrents.edit.back') }}
          </UButton>
        </div>
      </div>

      <form v-else class="grid min-w-0 grid-cols-1 gap-4 lg:grid-cols-[minmax(0,1fr)_340px] lg:items-start" @submit.prevent="handleSubmit">
        <main class="min-w-0 space-y-4">
          <section class="app-card overflow-hidden">
            <div class="border-b border-neutral-200 px-4 py-3 dark:border-neutral-800">
              <h2 class="text-base font-semibold text-neutral-950 dark:text-white">{{ $t('catalog.torrents.edit.sections.info') }}</h2>
            </div>

            <div class="grid grid-cols-1 gap-4 p-4">
              <UFormField id="edit-category" :label="$t('catalog.torrents.upload.fields.category')" required>
                <USelect
                  v-model="form.categoryId"
                  class="w-full"
                  size="lg"
                  :ui="{ base: 'h-10 w-full' }"
                  :items="categoryOptions"
                  value-key="value"
                  :disabled="savePending || categories.length === 0"
                />
              </UFormField>

              <CatalogTorrentReleaseFieldsForm
                v-model="releaseFields"
                :category="selectedCategory"
                :tag-groups="tagGroups"
                :disabled="savePending"
                :options-pending="false"
                :show-errors="submitAttempted"
                @state-change="handleReleaseStateChange"
              />

              <CatalogTorrentTagSelector
                v-model="selectedTagIds"
                :category="selectedCategory"
                :groups="tagGroups"
                :disabled="savePending"
              />

              <UFormField v-if="showManualTitleInput" :label="manualTitleLabel">
                <UInput v-model="form.name" class="w-full" :disabled="savePending" />
              </UFormField>

              <div id="edit-title" :class="finalTitleCardClass">
                <div class="flex items-center justify-between gap-3">
                  <p class="text-xs font-medium text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.upload.finalTitle') }}</p>
                  <UBadge v-if="isGeneratedTitleMode && generatedTitle && generatedTitle === finalTitle" color="neutral" variant="soft">{{ $t('catalog.torrents.upload.generatedTitle') }}</UBadge>
                </div>
                <p class="mt-1 break-words text-sm font-semibold text-neutral-950 dark:text-white">{{ finalTitle || $t('catalog.torrents.upload.finalTitleEmpty') }}</p>
                <p v-if="isGeneratedTitleMode && generatedTitle && generatedTitle !== finalTitle" class="mt-2 break-words text-xs text-neutral-500 dark:text-neutral-400">
                  {{ $t('catalog.torrents.upload.generatedTitle') }}: {{ generatedTitle }}
                </p>
                <p v-if="submitAttempted && titleError" class="mt-2 text-xs text-red-600 dark:text-red-300">{{ titleError }}</p>
              </div>

              <UFormField :label="$t('catalog.torrents.upload.fields.subTitle')">
                <UInput v-model="form.subTitle" class="w-full" :disabled="savePending" />
              </UFormField>

              <CatalogTorrentMetadataForm v-model="metadataBinding" :initial-data="torrent?.metadata?.data" :disabled="savePending" />

              <CatalogTorrentDescriptionEditor v-model="form.description" :disabled="savePending" :rows="12" />
            </div>
          </section>
        </main>

        <aside class="app-sticky-offset min-w-0 space-y-4 lg:sticky">
          <section class="app-card overflow-hidden">
            <div class="border-b border-neutral-200 px-4 py-3 dark:border-neutral-800">
              <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('catalog.torrents.edit.sections.publish') }}</h2>
            </div>

            <div class="space-y-4 p-4">
              <div class="flex items-center justify-between gap-4 rounded-md border border-neutral-200 px-3 py-2 dark:border-neutral-800">
                <span class="text-sm font-medium text-neutral-700 dark:text-neutral-200">{{ $t('catalog.torrents.upload.fields.anonymous') }}</span>
                <USwitch v-model="form.anonymous" :disabled="savePending" />
              </div>

              <dl class="divide-y divide-neutral-100 text-sm dark:divide-neutral-800">
                <div class="flex items-center justify-between gap-3 py-2">
                  <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.edit.summary.torrentId') }}</dt>
                  <dd class="font-medium tabular-nums text-neutral-950 dark:text-white">#{{ torrentId }}</dd>
                </div>
                <div class="flex items-center justify-between gap-3 py-2">
                  <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.edit.summary.category') }}</dt>
                  <dd class="min-w-0 truncate font-medium text-neutral-950 dark:text-white">{{ selectedCategoryName }}</dd>
                </div>
              </dl>

              <div v-if="submitAttempted && submitError" class="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700 dark:border-red-900/70 dark:bg-red-950/40 dark:text-red-200">
                {{ submitError }}
              </div>

              <div v-if="initialEditSnapshot && !hasChanges" class="rounded-md border border-neutral-200 bg-neutral-50 px-3 py-2 text-xs text-neutral-500 dark:border-neutral-800 dark:bg-neutral-950 dark:text-neutral-400">
                {{ $t('catalog.torrents.edit.noChanges') }}
              </div>

              <div class="grid grid-cols-2 gap-2">
                <UButton color="neutral" variant="outline" block :to="localePath(`/catalog/torrents/${torrentId}`)">
                  {{ $t('common.cancel') }}
                </UButton>
                <UButton type="submit" color="primary" icon="i-lucide-save" block :loading="savePending" :disabled="savePending || !torrent || !canEditTorrent || !hasChanges">
                  {{ $t('catalog.torrents.edit.submit') }}
                </UButton>
              </div>
            </div>
          </section>
        </aside>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import type { CatalogCategory, CatalogTagGroup, ReleaseFieldsState, ReleaseFieldValue, TorrentDetail, TorrentMetadataBinding } from '~/composables/useCatalogTorrents'
import { localizeI18nName } from '~/utils/format'

definePageMeta({
  middleware: 'auth'
})

const { t, locale } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const toast = useToast()
const catalogTorrents = useCatalogTorrents()
const adminApi = useAdmin()
const { user, hasPermission, fetchUser } = useAuth()

const torrent = ref<TorrentDetail | null>(null)
const categories = ref<CatalogCategory[]>([])
const tagGroups = ref<CatalogTagGroup[]>([])
const pending = ref(true)
const savePending = ref(false)
const errorMessage = ref('')
const submitAttempted = ref(false)
let pageLoadSeq = 0

const form = reactive({
  categoryId: '0',
  name: '',
  subTitle: '',
  description: '',
  anonymous: false
})
const releaseFields = ref<Record<string, ReleaseFieldValue>>({})
const selectedTagIds = ref<number[]>([])
const metadataBinding = ref<TorrentMetadataBinding>({
  imdbId: '',
  doubanId: '',
  bangumiId: '',
  tmdbId: '',
  tmdbType: ''
})
const releaseState = ref<ReleaseFieldsState>({
  generatedTitle: '',
  valid: true,
  firstError: '',
  missingLabels: [],
  output: {}
})
const initialEditSnapshot = ref('')
const initialSnapshotPending = ref(false)
let initialSnapshotTimer: ReturnType<typeof setTimeout> | null = null
const initialSnapshotSettleMs = 30

const torrentId = computed(() => readRouteId())
const canEditTorrent = computed(() => Boolean(torrent.value && (hasPermission(Permission.AdminCatalogTorrentManage) || user.value?.user.id === torrent.value.owner?.id)))
const selectedCategory = computed(() => categories.value.find((item) => item.id === Number(form.categoryId)) || null)
const selectedCategoryName = computed(() => selectedCategory.value ? categoryDisplayName(selectedCategory.value) : '-')
const categoryOptions = computed(() => [
  { value: '0', label: t('catalog.torrents.upload.fields.categoryPlaceholder') },
  ...categories.value.map(category => ({ value: String(category.id), label: categoryDisplayName(category) }))
])
const selectedUploadConfig = computed(() => selectedCategory.value?.uploadConfig || null)
const isGeneratedTitleMode = computed(() => selectedUploadConfig.value?.title?.mode === 'generated')
const showManualTitleInput = computed(() => !isGeneratedTitleMode.value || Boolean(selectedUploadConfig.value?.title?.allowManualOverride))
const manualTitleLabel = computed(() => isGeneratedTitleMode.value ? t('catalog.torrents.upload.fields.titleOverride') : t('catalog.torrents.upload.fields.name'))
const generatedTitle = computed(() => releaseState.value.generatedTitle)
const releaseFieldsValid = computed(() => releaseState.value.valid)
const effectiveTitle = computed(() => {
  const manualTitle = form.name.trim()
  if (showManualTitleInput.value && manualTitle) return manualTitle
  if (isGeneratedTitleMode.value) {
    if (generatedTitle.value) return generatedTitle.value
  }
  return manualTitle
})
const finalTitle = computed(() => effectiveTitle.value)
const titleError = computed(() => finalTitle.value ? '' : t('catalog.torrents.upload.errors.titleRequired'))
const submitError = computed(() => {
  if (Number(form.categoryId) <= 0) return t('catalog.torrents.upload.errors.categoryRequired')
  if (!releaseFieldsValid.value) return releaseState.value.firstError
  if (titleError.value) return titleError.value
  return ''
})
const currentEditSnapshot = computed(() => editSnapshot())
const hasChanges = computed(() => Boolean(!initialSnapshotPending.value && initialEditSnapshot.value && currentEditSnapshot.value !== initialEditSnapshot.value))
const canSubmit = computed(() => Boolean(hasChanges.value && !submitError.value && torrent.value && canEditTorrent.value && !savePending.value))
const finalTitleCardClass = computed(() => [
  'rounded-md border bg-white px-3 py-2.5 dark:bg-neutral-950',
  submitAttempted.value && titleError.value
    ? 'border-red-200 dark:border-red-900'
    : 'border-neutral-200 dark:border-neutral-800'
].join(' '))

useSeoMeta({
  title: () => t('catalog.torrents.edit.metaTitle'),
  robots: 'noindex, nofollow'
})

onMounted(() => {
  void loadPage()
})

watch(torrentId, (nextId, prevId) => {
  if (nextId !== prevId) void loadPage()
})

onBeforeUnmount(clearInitialSnapshotTimer)

watch(currentEditSnapshot, () => {
  if (initialSnapshotPending.value) {
    scheduleInitialSnapshotCapture()
  }
})

watch(selectedCategory, () => {
  if (isGeneratedTitleMode.value && !selectedUploadConfig.value?.title?.allowManualOverride) {
    form.name = ''
  }
})

function readRouteId() {
  const raw = Array.isArray(route.params.id) ? route.params.id[0] : route.params.id
  const id = Number(raw)
  return Number.isInteger(id) && id > 0 ? id : 0
}

async function loadPage() {
  const seq = ++pageLoadSeq
  if (torrentId.value <= 0) {
    errorMessage.value = t('catalog.torrents.detail.invalidId')
    pending.value = false
    return
  }

  pending.value = true
  errorMessage.value = ''
  initialEditSnapshot.value = ''
  initialSnapshotPending.value = true
  try {
    if (!user.value) {
      await fetchUser()
    }

    const [detail, categoryList, tagGroupList] = await Promise.all([
      catalogTorrents.getTorrent(torrentId.value),
      catalogTorrents.listCategories().catch(() => ({ list: [] })),
      catalogTorrents.listTagGroups().catch(() => ({ list: [] }))
    ])
    if (seq !== pageLoadSeq) return

    torrent.value = detail
    categories.value = categoryList.list || []
    tagGroups.value = tagGroupList.list || []
    form.categoryId = String(detail.categoryId || 0)
    form.name = detail.name || ''
    form.subTitle = detail.subTitle || ''
    form.description = detail.description || ''
    form.anonymous = Boolean(detail.anonymous)
    releaseFields.value = normalizeStoredReleaseFields(detail.releaseFields)
    selectedTagIds.value = (detail.tags || []).map(tag => tag.id)
    metadataBinding.value = normalizeMetadataBinding(detail.metadata?.binding)

    if (!canEditTorrent.value) {
      errorMessage.value = t('catalog.torrents.edit.forbidden')
    }
    initialSnapshotPending.value = true
    scheduleInitialSnapshotCapture()
  } catch (error) {
    if (seq !== pageLoadSeq) return
    torrent.value = null
    categories.value = []
    initialSnapshotPending.value = false
    clearInitialSnapshotTimer()
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    if (seq === pageLoadSeq) pending.value = false
  }
}

async function handleSubmit() {
  submitAttempted.value = true
  if (!hasChanges.value) {
    toast.add({
      title: t('catalog.torrents.edit.noChanges'),
      color: 'neutral',
      icon: 'i-lucide-circle-check'
    })
    return
  }
  if (!canSubmit.value) {
    toast.add({
      title: submitError.value || t('common.requestFailed'),
      color: 'error',
      icon: 'i-lucide-circle-alert'
    })
    scrollToEditIssue()
    return
  }

  savePending.value = true
  try {
    const input = {
      categoryId: Number(form.categoryId),
      name: submitTitleValue(),
      subTitle: form.subTitle.trim(),
      description: form.description.trim(),
      releaseFields: releaseState.value.output,
      metadata: metadataBinding.value,
      tagIds: selectedTagIds.value,
      anonymous: form.anonymous
    }
    if (hasPermission(Permission.AdminCatalogTorrentManage)) {
      await adminApi.updateCatalogTorrent(torrentId.value, input)
    } else {
      await catalogTorrents.updateTorrent(torrentId.value, input)
    }
    toast.add({
      title: t('catalog.torrents.edit.saved'),
      color: 'success',
      icon: 'i-lucide-check-circle'
    })
    await navigateTo(localePath(`/catalog/torrents/${torrentId.value}`))
  } catch (error) {
    toast.add({
      title: error instanceof ApiError ? error.message : t('common.requestFailed'),
      color: 'error',
      icon: 'i-lucide-circle-alert'
    })
  } finally {
    savePending.value = false
  }
}

function categoryDisplayName(category: CatalogCategory) {
  return localizeI18nName(category.name, locale.value, category.slug || `#${category.id}`)
}

function submitTitleValue() {
  if (showManualTitleInput.value && form.name.trim()) {
    return form.name.trim()
  }
  if (isGeneratedTitleMode.value) {
    return ''
  }
  return form.name.trim()
}

function normalizeStoredReleaseFields(source?: Record<string, unknown> | null) {
  const fields: Record<string, ReleaseFieldValue> = {}
  if (!source) return fields
  for (const [key, value] of Object.entries(source)) {
    if (Array.isArray(value)) {
      fields[key] = value.map((item) => String(item)).filter(Boolean)
      continue
    }
    fields[key] = String(value || '')
  }
  return fields
}

function normalizeMetadataBinding(source?: TorrentMetadataBinding | null): TorrentMetadataBinding {
  return {
    imdbId: source?.imdbId || '',
    doubanId: source?.doubanId || '',
    bangumiId: source?.bangumiId || '',
    tmdbId: source?.tmdbId || '',
    tmdbType: source?.tmdbType === 'movie' || source?.tmdbType === 'tv' ? source.tmdbType : '',
    imdbRating: source?.imdbRating,
    doubanRating: source?.doubanRating,
    bangumiRating: source?.bangumiRating,
    tmdbRating: source?.tmdbRating
  }
}

function handleReleaseStateChange(state: ReleaseFieldsState) {
  releaseState.value = state
  if (initialSnapshotPending.value) {
    scheduleInitialSnapshotCapture()
  }
}

function editSnapshot() {
  return JSON.stringify({
    categoryId: Number(form.categoryId),
    name: submitTitleValue(),
    subTitle: form.subTitle.trim(),
    description: form.description.trim(),
    anonymous: form.anonymous,
    releaseFields: releaseState.value.output,
    metadata: metadataBinding.value,
    tagIds: selectedTagIds.value
  })
}

function scheduleInitialSnapshotCapture() {
  clearInitialSnapshotTimer()
  initialSnapshotTimer = setTimeout(() => {
    initialSnapshotTimer = null
    if (!initialSnapshotPending.value) return
    initialEditSnapshot.value = currentEditSnapshot.value
    initialSnapshotPending.value = false
    submitAttempted.value = false
  }, initialSnapshotSettleMs)
}

function clearInitialSnapshotTimer() {
  if (!initialSnapshotTimer) return
  clearTimeout(initialSnapshotTimer)
  initialSnapshotTimer = null
}

function scrollToEditIssue() {
  let target = '#edit-title'
  if (Number(form.categoryId) <= 0) {
    target = '#edit-category'
  } else if (!releaseFieldsValid.value) {
    target = '#upload-release-fields'
  }
  document.querySelector(target)?.scrollIntoView({ behavior: 'smooth', block: 'center' })
}
</script>

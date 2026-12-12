<template>
  <div class="min-h-[calc(100vh-4rem)] py-5">
    <div class="w-full px-3 sm:px-4 lg:px-6">
      <section class="app-card overflow-hidden">
        <div class="flex flex-col gap-3 border-b border-neutral-200/80 p-3 lg:flex-row lg:items-center dark:border-neutral-800/80">
          <div class="min-w-0 overflow-x-auto pb-1 lg:pb-0">
            <div :class="SEGMENTED_TRACK_CLASS">
              <button
                v-for="item in viewOptions"
                :key="item.value"
                type="button"
                :class="segmentedItemClass(view === item.value)"
                :disabled="pending"
                @click="setView(item.value)"
              >
                {{ item.label }}
              </button>
            </div>
          </div>

          <div class="flex min-w-0 flex-col gap-2 sm:flex-row sm:items-center lg:ml-auto">
            <div class="grid grid-cols-2 gap-2 sm:flex sm:items-center">
              <USelect
                :model-value="requestType"
                class="w-full sm:w-28"
                :items="requestTypeOptions"
                value-key="value"
                :disabled="pending"
                @update:model-value="changeRequestType"
              />
              <USelect
                :model-value="statusValue"
                class="w-full sm:w-28"
                :items="statusSelectOptions"
                value-key="value"
                :disabled="pending"
                @update:model-value="changeStatus"
              />
            </div>

            <div class="flex min-w-0 items-center gap-2 sm:flex-1 lg:flex-none">
              <form class="grid min-w-0 flex-1 grid-cols-[minmax(0,1fr)_32px] items-center gap-1.5 lg:w-52 xl:w-64" @submit.prevent="handleSearch">
                <UInput
                  v-model="keyword"
                  class="min-w-0"
                  :ui="{ trailing: 'pe-1' }"
                  :placeholder="$t('catalog.requests.search.placeholder')"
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
                <UTooltip :text="$t('catalog.requests.search.submit')" :delay-duration="600">
                  <UButton type="submit" color="primary" size="sm" icon="i-lucide-search" class="size-8 justify-center p-0" :loading="pending" :aria-label="$t('catalog.requests.search.submit')" />
                </UTooltip>
              </form>

              <AppPermissionButton
                :permission="Permission.CatalogRequestCreate"
                color="primary"
                variant="soft"
                size="sm"
                icon="i-lucide-plus"
                class="h-8 shrink-0"
                :to="localePath('/catalog/requests/create')"
                :tooltip="$t('catalog.requests.create.action')"
              >
                {{ $t('catalog.requests.create.action') }}
              </AppPermissionButton>
            </div>
          </div>
        </div>

        <div v-if="pending && requests.length === 0" class="divide-y divide-neutral-100 dark:divide-neutral-800">
          <div v-for="index in 6" :key="index" class="grid gap-2 px-4 py-3 lg:grid-cols-[minmax(240px,1fr)_100px_110px_116px_140px_140px] lg:items-center lg:gap-4">
            <div class="h-4 w-3/4 animate-pulse rounded bg-neutral-200 dark:bg-neutral-800" />
            <div class="h-5 w-16 animate-pulse rounded bg-neutral-100 lg:mx-auto dark:bg-neutral-800/70" />
            <div class="h-4 w-16 animate-pulse rounded bg-neutral-100 lg:mx-auto dark:bg-neutral-800/70" />
            <div class="h-4 w-20 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800/70" />
            <div class="h-4 w-24 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800/70" />
            <div class="h-4 w-20 animate-pulse rounded bg-neutral-100 lg:ml-auto dark:bg-neutral-800/70" />
          </div>
        </div>

        <div v-else-if="errorMessage" class="flex flex-col items-center justify-center px-4 py-16 text-center">
          <UIcon name="i-lucide-circle-alert" class="size-9 text-red-500" />
          <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ errorMessage }}</p>
          <UButton class="mt-4" color="neutral" variant="outline" size="sm" icon="i-lucide-refresh-cw" @click="loadRequests">
            {{ $t('common.retry') }}
          </UButton>
        </div>

        <div v-else-if="requests.length === 0" class="flex flex-col items-center justify-center px-4 py-16 text-center">
          <UIcon name="i-lucide-inbox" class="size-9 text-neutral-300 dark:text-neutral-600" />
          <h2 class="mt-3 text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('catalog.requests.empty.title') }}</h2>
          <p class="mt-1 text-sm text-neutral-500 dark:text-neutral-400">{{ $t('catalog.requests.empty.description') }}</p>
          <UButton
            v-if="hasActiveFilters"
            class="mt-4"
            color="neutral"
            variant="outline"
            size="sm"
            icon="i-lucide-rotate-ccw"
            @click="resetFilters"
          >
            {{ $t('common.resetFilters') }}
          </UButton>
        </div>

        <div v-else :class="pending ? 'opacity-60 transition-opacity' : ''">
          <div class="hidden grid-cols-[minmax(240px,1fr)_100px_110px_116px_140px_140px] items-center gap-4 border-b border-neutral-200/80 bg-neutral-50/70 px-4 py-2 text-xs font-medium text-neutral-500 lg:grid dark:border-neutral-800 dark:bg-neutral-950/40 dark:text-neutral-400">
            <span>{{ $t('catalog.requests.fields.title') }}</span>
            <span class="text-center">{{ $t('catalog.requests.fields.status') }}</span>
            <span class="text-center">{{ $t('catalog.requests.fields.reward') }}</span>
            <span>{{ $t('catalog.requests.fields.publishedAt') }}</span>
            <span>{{ $t('catalog.requests.fields.publisher') }}</span>
            <span class="text-right">{{ $t('catalog.requests.fields.claimer') }}</span>
          </div>

          <div class="divide-y divide-neutral-200/70 dark:divide-neutral-800/80">
            <article
              v-for="item in requests"
              :key="item.id"
              class="grid gap-2 px-4 py-2.5 transition-colors even:bg-neutral-50/75 hover:bg-primary/[0.04] lg:grid-cols-[minmax(240px,1fr)_100px_110px_116px_140px_140px] lg:items-center lg:gap-4 dark:even:bg-neutral-800/25 dark:hover:bg-primary/[0.08]"
            >
              <div class="min-w-0">
                <div class="flex min-w-0 items-center gap-2">
                  <UBadge :color="item.requestType === CatalogRequestType.Reseed ? 'warning' : 'primary'" variant="soft" size="sm">
                    {{ requestTypeLabel(item.requestType) }}
                  </UBadge>
                  <NuxtLink
                    :to="localePath(`/catalog/requests/${item.id}`)"
                    class="min-w-0 flex-1 truncate text-sm font-semibold text-neutral-950 transition-colors hover:text-primary-600 dark:text-white dark:hover:text-primary-400"
                  >
                    {{ item.title }}
                  </NuxtLink>
                </div>
              </div>

              <div class="grid grid-cols-2 gap-x-4 gap-y-2 border-t border-neutral-100 pt-2 lg:contents dark:border-neutral-800">
                <div class="flex items-center justify-between lg:justify-center">
                  <span class="text-xs text-neutral-500 lg:hidden dark:text-neutral-400">{{ $t('catalog.requests.fields.status') }}</span>
                  <UBadge :color="requestStatusColor(item.status)" variant="soft" size="sm">{{ requestStatusLabel(item.status) }}</UBadge>
                </div>

                <div class="flex items-center justify-between lg:flex lg:justify-center">
                  <span class="text-xs text-neutral-500 lg:hidden dark:text-neutral-400">{{ $t('catalog.requests.fields.reward') }}</span>
                  <span class="inline-flex items-center gap-1 text-sm font-semibold tabular-nums text-amber-600 dark:text-amber-400">
                    <UIcon name="i-lucide-coins" class="size-4" />
                    {{ numberFormatter.format(item.rewardAmount) }}
                  </span>
                </div>

                <div class="flex items-center justify-between gap-2 lg:justify-start">
                  <span class="text-xs text-neutral-500 lg:hidden dark:text-neutral-400">{{ $t('catalog.requests.fields.publishedAt') }}</span>
                  <UTooltip :text="formatDateTime(item.createdAt, locale)" :delay-duration="600">
                    <span class="text-xs text-neutral-600 dark:text-neutral-300">{{ formatRelativeDateTime(item.createdAt, locale) }}</span>
                  </UTooltip>
                </div>

                <div class="flex min-w-0 items-center justify-between gap-2 lg:justify-start">
                  <span class="text-xs text-neutral-500 lg:hidden dark:text-neutral-400">{{ $t('catalog.requests.fields.publisher') }}</span>
                  <IamUserPopover :user="item.requester" show-avatar avatar-size="xs" class="truncate text-sm text-neutral-700 dark:text-neutral-200" />
                </div>

                <div class="col-span-2 flex min-w-0 items-center justify-between gap-2 lg:col-span-1 lg:justify-end">
                  <span class="text-xs text-neutral-500 lg:hidden dark:text-neutral-400">{{ $t('catalog.requests.fields.claimer') }}</span>
                  <IamUserPopover v-if="item.claimer" :user="item.claimer" show-avatar avatar-size="xs" class="truncate text-sm text-neutral-700 dark:text-neutral-200" />
                  <span v-else class="text-xs text-neutral-400">{{ $t('catalog.requests.list.unclaimed') }}</span>
                </div>
              </div>
            </article>
          </div>
        </div>

        <div
          v-if="!errorMessage && total > 0"
          class="border-t border-neutral-200/80 px-4 py-3 dark:border-neutral-800/80"
        >
          <AppPager
            :page="page"
            :total="total"
            :page-size="pageSize"
            :page-size-options="pageSizeOptions"
            :disabled="pending"
            @page-change="goToPage"
            @page-size-change="changePageSize"
          />
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { SEGMENTED_TRACK_CLASS, segmentedItemClass } from '~/utils/segmented'
import { ApiError } from '~/composables/useApi'
import { CatalogRequestStatus, CatalogRequestType, type CatalogRequestListItem, type CatalogRequestView } from '~/composables/useCatalogRequests'
import { formatDateTime, formatRelativeDateTime } from '~/utils/format'

definePageMeta({ middleware: 'auth' })

const { t, locale } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const router = useRouter()
const requestApi = useCatalogRequests()

const requests = ref<CatalogRequestListItem[]>([])
const total = ref(0)
const pending = ref(true)
const errorMessage = ref('')
const keyword = ref(readStringQuery('keyword'))
const appliedKeyword = ref(keyword.value)
const requestType = ref(readNumberQuery('requestType'))
const statusValue = ref(readStringQuery('status') || 'all')
const view = ref<CatalogRequestView>(readViewQuery())
const page = ref(Math.max(1, readNumberQuery('page') || 1))
const pageSize = ref([20, 50, 100].includes(readNumberQuery('size')) ? readNumberQuery('size') : 20)
const pageSizeOptions = [20, 50, 100]
let loadSeq = 0

const numberFormatter = computed(() => new Intl.NumberFormat(locale.value, { maximumFractionDigits: 1 }))
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize.value)))
const hasActiveFilters = computed(() => Boolean(appliedKeyword.value || requestType.value > 0 || statusValue.value !== 'all' || view.value !== 'all'))

const viewOptions = computed(() => [
  { value: 'all' as const, label: t('catalog.requests.views.all') },
  { value: 'created' as const, label: t('catalog.requests.views.created') },
  { value: 'claimed' as const, label: t('catalog.requests.views.claimed') }
])
const statusOptions = computed(() => Object.values(CatalogRequestStatus).map(value => ({ value, label: requestStatusLabel(value) })))
const requestTypeOptions = computed(() => [
  { value: 0, label: t('catalog.requests.filters.allTypes') },
  { value: CatalogRequestType.Torrent, label: t('catalog.requests.types.torrent') },
  { value: CatalogRequestType.Reseed, label: t('catalog.requests.types.reseed') }
])
const statusSelectOptions = computed(() => [
  { value: 'all', label: t('catalog.requests.filters.allStatuses') },
  ...statusOptions.value.map(item => ({ value: String(item.value), label: item.label }))
])

useHead(() => ({ title: t('catalog.requests.metaTitle') }))

onMounted(() => {
  void loadRequests()
})

async function loadRequests() {
  const seq = ++loadSeq
  pending.value = true
  errorMessage.value = ''
  syncQuery()
  try {
    const data = await requestApi.listRequests({
      page: page.value,
      size: pageSize.value,
      keyword: appliedKeyword.value,
      requestType: requestType.value || undefined,
      status: statusValue.value === 'all' ? undefined : Number(statusValue.value),
      view: view.value
    })
    if (seq !== loadSeq) return
    requests.value = data.list || []
    total.value = data.total || 0

    if (page.value > totalPages.value) {
      page.value = totalPages.value
      await loadRequests()
    }
  } catch (error) {
    if (seq !== loadSeq) return
    requests.value = []
    total.value = 0
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    if (seq === loadSeq) pending.value = false
  }
}

function handleSearch() {
  appliedKeyword.value = keyword.value.trim()
  page.value = 1
  void loadRequests()
}

function clearKeyword() {
  keyword.value = ''
  if (!appliedKeyword.value) return
  appliedKeyword.value = ''
  page.value = 1
  void loadRequests()
}

function applyFilters() {
  page.value = 1
  void loadRequests()
}

function resetFilters() {
  keyword.value = ''
  appliedKeyword.value = ''
  requestType.value = 0
  statusValue.value = 'all'
  view.value = 'all'
  page.value = 1
  void loadRequests()
}

function changeRequestType(value: unknown) {
  const nextValue = Number(value)
  requestType.value = Number.isFinite(nextValue) ? nextValue : 0
  applyFilters()
}

function changeStatus(value: unknown) {
  statusValue.value = value == null ? 'all' : String(value)
  applyFilters()
}

function setView(value: CatalogRequestView) {
  if (view.value === value) return
  view.value = value
  applyFilters()
}

function goToPage(value: number) {
  page.value = Math.min(Math.max(1, value), totalPages.value)
  void loadRequests()
  if (import.meta.client) window.scrollTo({ top: 0, behavior: 'smooth' })
}

function changePageSize(value: number) {
  pageSize.value = value
  page.value = 1
  void loadRequests()
}

function syncQuery() {
  const query: Record<string, string> = {}
  if (page.value > 1) query.page = String(page.value)
  if (pageSize.value !== 20) query.size = String(pageSize.value)
  if (appliedKeyword.value) query.keyword = appliedKeyword.value
  if (requestType.value) query.requestType = String(requestType.value)
  if (statusValue.value !== 'all') query.status = statusValue.value
  if (view.value !== 'all') query.view = view.value
  void router.replace({ query })
}

function readStringQuery(key: string) {
  const value = route.query[key]
  return String(Array.isArray(value) ? value[0] || '' : value || '')
}

function readNumberQuery(key: string) {
  const value = Number(readStringQuery(key))
  return Number.isFinite(value) && value >= 0 ? value : 0
}

function readViewQuery(): CatalogRequestView {
  const value = readStringQuery('view')
  return value === 'created' || value === 'claimed' ? value : 'all'
}

function requestTypeLabel(value: number) {
  return value === CatalogRequestType.Reseed ? t('catalog.requests.types.reseed') : t('catalog.requests.types.torrent')
}

function requestStatusLabel(value: number) {
  return t(`catalog.requests.status.${value}`)
}

function requestStatusColor(value: number): 'neutral' | 'primary' | 'warning' | 'success' | 'error' {
  if (value === CatalogRequestStatus.Open) return 'primary'
  if (value === CatalogRequestStatus.Claimed || value === CatalogRequestStatus.Submitted) return 'warning'
  if (value === CatalogRequestStatus.Completed) return 'success'
  if (value === CatalogRequestStatus.Cancelled) return 'error'
  return 'neutral'
}
</script>

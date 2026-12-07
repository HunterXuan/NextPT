<template>
  <div class="min-h-[calc(100vh-4rem)] py-5">
    <div class="w-full px-3 sm:px-4 lg:px-6">
      <section class="app-card overflow-hidden">
        <div class="flex flex-col gap-3 border-b border-neutral-200 p-3 xl:flex-row xl:items-center dark:border-neutral-800">
          <div class="flex min-w-0 gap-2 overflow-x-auto pb-1 xl:pb-0">
            <button
              v-for="item in viewOptions"
              :key="item.value"
              type="button"
              :class="filterButtonClass(view === item.value)"
              :disabled="pending"
              @click="setView(item.value)"
            >
              {{ item.label }}
            </button>
          </div>

          <div class="flex min-w-0 flex-col gap-2 sm:flex-row sm:items-center xl:ml-auto">
            <div class="grid grid-cols-2 gap-2 sm:flex sm:items-center">
              <USelect
                :model-value="requestType"
                class="w-full sm:w-32"
                size="lg"
                :ui="{ base: 'h-9 w-full' }"
                :items="requestTypeOptions"
                value-key="value"
                :disabled="pending"
                @update:model-value="changeRequestType"
              />
              <USelect
                :model-value="statusValue"
                class="w-full sm:w-32"
                size="lg"
                :ui="{ base: 'h-9 w-full' }"
                :items="statusSelectOptions"
                value-key="value"
                :disabled="pending"
                @update:model-value="changeStatus"
              />
            </div>

            <div class="flex min-w-0 gap-2 sm:flex-1 xl:flex-none">
              <form class="grid min-w-0 flex-1 grid-cols-[minmax(0,1fr)_36px] items-center gap-2 xl:w-[400px] 2xl:w-[480px]" @submit.prevent="handleSearch">
                <UInput
                  v-model="keyword"
                  class="min-w-0"
                  :ui="{ base: 'h-9' }"
                  :placeholder="$t('catalog.requests.search.placeholder')"
                  :disabled="pending"
                />
                <UTooltip :text="$t('catalog.requests.search.submit')" :delay-duration="600">
                  <UButton type="submit" color="primary" icon="i-lucide-search" class="h-9 w-9 justify-center" :loading="pending" :aria-label="$t('catalog.requests.search.submit')" />
                </UTooltip>
              </form>

              <AppPermissionButton
                :permission="Permission.CatalogRequestCreate"
                color="primary"
                variant="soft"
                icon="i-lucide-plus"
                class="h-9 w-9 shrink-0 justify-center"
                :to="localePath('/catalog/requests/create')"
                :tooltip="$t('catalog.requests.create.action')"
                :aria-label="$t('catalog.requests.create.action')"
              />
            </div>
          </div>
        </div>

        <div v-if="pending && requests.length === 0" class="divide-y divide-neutral-100 dark:divide-neutral-800">
          <div v-for="index in 6" :key="index" class="grid gap-2 px-4 py-3 xl:grid-cols-[minmax(280px,1fr)_120px_130px_140px_180px_170px] xl:items-center xl:gap-4">
            <div class="h-4 w-3/4 animate-pulse rounded bg-neutral-200 dark:bg-neutral-800" />
            <div class="h-5 w-16 animate-pulse rounded bg-neutral-100 xl:mx-auto dark:bg-neutral-800/70" />
            <div class="h-4 w-16 animate-pulse rounded bg-neutral-100 xl:mx-auto dark:bg-neutral-800/70" />
            <div class="h-4 w-20 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800/70" />
            <div class="h-4 w-24 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800/70" />
            <div class="h-4 w-20 animate-pulse rounded bg-neutral-100 xl:ml-auto dark:bg-neutral-800/70" />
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
          <div class="hidden grid-cols-[minmax(280px,1fr)_120px_130px_140px_180px_170px] items-center gap-4 border-b border-neutral-200 bg-neutral-50/70 px-4 py-2 text-xs font-medium text-neutral-500 xl:grid dark:border-neutral-800 dark:bg-neutral-950/40 dark:text-neutral-400">
            <span>{{ $t('catalog.requests.fields.title') }}</span>
            <span class="text-center">{{ $t('catalog.requests.fields.status') }}</span>
            <span class="text-center">{{ $t('catalog.requests.fields.reward') }}</span>
            <span>{{ $t('catalog.requests.fields.publishedAt') }}</span>
            <span>{{ $t('catalog.requests.fields.publisher') }}</span>
            <span class="text-right">{{ $t('catalog.requests.fields.claimer') }}</span>
          </div>

          <div class="divide-y divide-neutral-100 dark:divide-neutral-800">
            <NuxtLink
              v-for="item in requests"
              :key="item.id"
              :to="localePath(`/catalog/requests/${item.id}`)"
              class="group grid gap-2 px-4 py-2.5 outline-none transition-colors hover:bg-neutral-50/70 focus-visible:bg-primary-50/70 xl:grid-cols-[minmax(280px,1fr)_120px_130px_140px_180px_170px] xl:items-center xl:gap-4 dark:hover:bg-neutral-950/50 dark:focus-visible:bg-primary-950/30"
            >
              <div class="min-w-0">
                <div class="flex min-w-0 items-center gap-2">
                  <UBadge :color="item.requestType === CatalogRequestType.Reseed ? 'warning' : 'primary'" variant="soft" size="sm">
                    {{ requestTypeLabel(item.requestType) }}
                  </UBadge>
                  <span class="min-w-0 flex-1 truncate text-sm font-semibold text-neutral-950 transition-colors group-hover:text-primary-600 dark:text-white dark:group-hover:text-primary-400">
                    {{ item.title }}
                  </span>
                </div>
              </div>

              <div class="grid grid-cols-2 gap-x-4 gap-y-2 border-t border-neutral-100 pt-2 xl:contents dark:border-neutral-800">
                <div class="flex items-center justify-between xl:justify-center">
                  <span class="text-xs text-neutral-500 xl:hidden dark:text-neutral-400">{{ $t('catalog.requests.fields.status') }}</span>
                  <UBadge :color="requestStatusColor(item.status)" variant="soft" size="sm">{{ requestStatusLabel(item.status) }}</UBadge>
                </div>

                <div class="flex items-center justify-between xl:flex xl:justify-center">
                  <span class="text-xs text-neutral-500 xl:hidden dark:text-neutral-400">{{ $t('catalog.requests.fields.reward') }}</span>
                  <span class="inline-flex items-center gap-1 text-sm font-semibold tabular-nums text-amber-600 dark:text-amber-400">
                    <UIcon name="i-lucide-coins" class="size-4" />
                    {{ numberFormatter.format(item.rewardAmount) }}
                  </span>
                </div>

                <div class="flex items-center justify-between gap-2 xl:justify-start">
                  <span class="text-xs text-neutral-500 xl:hidden dark:text-neutral-400">{{ $t('catalog.requests.fields.publishedAt') }}</span>
                  <UTooltip :text="formatDateTime(item.createdAt, locale)" :delay-duration="600">
                    <span class="text-sm text-neutral-600 dark:text-neutral-300">{{ formatRelativeDateTime(item.createdAt, locale) }}</span>
                  </UTooltip>
                </div>

                <div class="flex min-w-0 items-center justify-between gap-2 xl:justify-start">
                  <span class="text-xs text-neutral-500 xl:hidden dark:text-neutral-400">{{ $t('catalog.requests.fields.publisher') }}</span>
                  <IamUserPopover :user="item.requester" show-avatar avatar-size="xs" class="truncate text-sm text-neutral-700 dark:text-neutral-200" />
                </div>

                <div class="col-span-2 flex min-w-0 items-center justify-between gap-2 xl:col-span-1 xl:justify-end">
                  <span class="text-xs text-neutral-500 xl:hidden dark:text-neutral-400">{{ $t('catalog.requests.fields.claimer') }}</span>
                  <IamUserPopover v-if="item.claimer" :user="item.claimer" show-avatar avatar-size="xs" class="truncate text-sm text-neutral-700 dark:text-neutral-200" />
                  <span v-else class="text-sm text-neutral-400">{{ $t('catalog.requests.list.unclaimed') }}</span>
                </div>
              </div>
            </NuxtLink>
          </div>
        </div>
      </section>

      <AppPager
        v-if="!errorMessage && total > 0"
        class="mt-4"
        :page="page"
        :total="total"
        :page-size="pageSize"
        :page-size-options="pageSizeOptions"
        :disabled="pending"
        @page-change="goToPage"
        @page-size-change="changePageSize"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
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

function filterButtonClass(active: boolean) {
  return [
    'inline-flex h-9 shrink-0 items-center rounded-md border px-3 text-sm font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-60',
    active
      ? 'app-selected border-primary/30'
      : 'border-neutral-200 text-neutral-600 hover:bg-neutral-50 dark:border-neutral-700 dark:text-neutral-300 dark:hover:bg-neutral-800/60'
  ]
}
</script>

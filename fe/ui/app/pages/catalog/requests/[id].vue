<template>
  <div class="min-h-[calc(100vh-4rem)] py-5">
    <div class="w-full px-3 sm:px-4 lg:px-6">
      <div v-if="pending && !request" class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_300px]">
        <div class="app-card h-80 animate-pulse" />
        <div class="app-card h-64 animate-pulse" />
      </div>

      <section v-else-if="errorMessage && !request" class="app-card flex flex-col items-center justify-center px-4 py-16 text-center">
        <UIcon name="i-lucide-circle-alert" class="size-9 text-red-500" />
        <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ errorMessage }}</p>
        <div class="mt-4 flex flex-wrap items-center justify-center gap-2">
          <UButton color="neutral" variant="outline" size="sm" icon="i-lucide-refresh-cw" @click="() => { void loadRequest() }">
            {{ $t('common.retry') }}
          </UButton>
          <UButton color="neutral" variant="ghost" size="sm" icon="i-lucide-arrow-left" :to="localePath('/catalog/requests')">
            {{ $t('common.back') }}
          </UButton>
        </div>
      </section>

      <div v-else-if="request" class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_300px] lg:items-start">
        <main class="min-w-0 space-y-3">
          <nav class="flex items-center text-xs text-neutral-500 dark:text-neutral-400">
            <NuxtLink
              :to="localePath('/catalog/requests')"
              class="inline-flex items-center gap-1 font-medium transition-colors hover:text-primary dark:hover:text-primary"
            >
              <UIcon name="i-lucide-arrow-left" class="size-3.5" />
              <span>{{ $t('catalog.requests.title') }}</span>
            </NuxtLink>
          </nav>

          <section class="app-card overflow-hidden">
            <div class="p-4">
              <div class="flex flex-wrap items-center gap-2">
                <UBadge :color="request.requestType === CatalogRequestType.Reseed ? 'warning' : 'primary'" variant="soft">{{ requestTypeLabel }}</UBadge>
                <UBadge :color="requestStatusColor(request.status)" variant="soft">{{ requestStatusLabel(request.status) }}</UBadge>
                <UBadge v-if="categoryName" color="neutral" variant="soft">{{ categoryName }}</UBadge>
              </div>
              <h1 class="mt-3 break-words text-xl font-semibold leading-8 text-neutral-950 dark:text-white">{{ request.title }}</h1>
              <div class="mt-2 flex flex-wrap items-center gap-x-2 text-xs text-neutral-500 dark:text-neutral-400">
                <IamUserPopover :user="request.requester" class="font-medium text-neutral-600 dark:text-neutral-300" />
                <span>/</span>
                <UTooltip :text="formatDateTime(request.createdAt, locale)" :delay-duration="600">
                  <span>{{ formatRelativeDateTime(request.createdAt, locale) }}</span>
                </UTooltip>
              </div>
            </div>
            <div v-if="renderedDescription" class="border-t border-neutral-200 px-4 py-4 dark:border-neutral-800">
              <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('catalog.requests.fields.description') }}</h2>
              <div class="rich-text mt-3" v-html="renderedDescription" />
            </div>
          </section>

          <section v-if="hasRelatedTorrent" class="app-card overflow-hidden">
            <div class="border-b border-neutral-200 px-4 py-3 dark:border-neutral-800">
              <h2 class="text-base font-semibold text-neutral-950 dark:text-white">{{ $t('catalog.requests.detail.relatedTorrent') }}</h2>
            </div>
            <div class="grid gap-2 p-4" :class="hasBothRelatedTorrents ? 'xl:grid-cols-2' : 'grid-cols-1'">
              <NuxtLink v-if="request.targetTorrent?.exist" :to="localePath(`/catalog/torrents/${request.targetTorrent.id}`)" class="group flex min-w-0 items-center gap-3 rounded-md border border-neutral-200 px-3 py-2.5 transition hover:border-neutral-300 hover:bg-neutral-50 dark:border-neutral-800 dark:hover:border-neutral-700 dark:hover:bg-neutral-950">
                <span class="flex size-9 shrink-0 items-center justify-center rounded-md bg-neutral-100 text-neutral-500 dark:bg-neutral-800 dark:text-neutral-300">
                  <UIcon name="i-lucide-library" class="size-4" />
                </span>
                <span class="min-w-0 flex-1">
                  <span class="block text-xs text-neutral-500 dark:text-neutral-400">{{ $t('catalog.requests.fields.targetTorrent') }}</span>
                  <span class="mt-0.5 block truncate text-sm font-medium text-neutral-950 dark:text-white">{{ request.targetTorrent.name }}</span>
                </span>
                <UIcon name="i-lucide-arrow-up-right" class="size-4 shrink-0 text-neutral-400 transition group-hover:text-primary-600 dark:group-hover:text-primary-300" />
              </NuxtLink>
              <NuxtLink v-if="request.resultTorrent?.exist" :to="localePath(`/catalog/torrents/${request.resultTorrent.id}`)" class="group flex min-w-0 items-center gap-3 rounded-md border border-emerald-200 bg-emerald-50/40 px-3 py-2.5 transition hover:border-emerald-300 hover:bg-emerald-50 dark:border-emerald-900 dark:bg-emerald-950/20 dark:hover:border-emerald-800 dark:hover:bg-emerald-950/40">
                <span class="flex size-9 shrink-0 items-center justify-center rounded-md bg-emerald-100 text-emerald-600 dark:bg-emerald-950 dark:text-emerald-300">
                  <UIcon name="i-lucide-circle-check" class="size-4" />
                </span>
                <span class="min-w-0 flex-1">
                  <span class="block text-xs text-neutral-500 dark:text-neutral-400">{{ $t('catalog.requests.fields.resultTorrent') }}</span>
                  <span class="mt-0.5 block truncate text-sm font-medium text-neutral-950 dark:text-white">{{ request.resultTorrent.name }}</span>
                </span>
                <UIcon name="i-lucide-arrow-up-right" class="size-4 shrink-0 text-neutral-400 transition group-hover:text-emerald-600 dark:group-hover:text-emerald-300" />
              </NuxtLink>
            </div>
          </section>
        </main>

        <aside class="app-sticky-offset space-y-3 lg:sticky lg:col-start-2 lg:row-span-2 lg:row-start-1">
          <section class="app-card overflow-hidden">
            <div class="border-b border-neutral-200 px-4 py-3 dark:border-neutral-800">
              <h2 class="text-base font-semibold text-neutral-950 dark:text-white">{{ $t('catalog.requests.detail.progress') }}</h2>
            </div>
            <div class="p-4">
              <dl class="divide-y divide-neutral-100 text-sm dark:divide-neutral-800">
                <div class="flex items-center justify-between gap-3 pb-2.5">
                  <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.requests.fields.reward') }}</dt>
                  <dd class="inline-flex items-center gap-1 font-semibold tabular-nums text-amber-600 dark:text-amber-400">
                    <UIcon name="i-lucide-coins" class="size-4" />
                    {{ numberFormatter.format(request.rewardAmount) }}
                  </dd>
                </div>
                <div class="grid grid-cols-[80px_minmax(0,1fr)] gap-3 py-2.5">
                  <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.requests.fields.claimer') }}</dt>
                  <dd class="truncate text-right font-medium">
                    <IamUserPopover
                      v-if="request.claimer?.id"
                      :user="request.claimer"
                      class="text-neutral-950 transition-colors hover:text-primary-700 dark:text-white dark:hover:text-primary-300"
                    />
                    <span v-else class="text-neutral-400">-</span>
                  </dd>
                </div>
                <div v-if="request.claimExpiresAt" class="grid grid-cols-[80px_minmax(0,1fr)] gap-3 pt-2.5">
                  <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.requests.fields.claimExpiresAt') }}</dt>
                  <dd class="text-right font-medium tabular-nums text-neutral-950 dark:text-white">{{ formatDateTime(request.claimExpiresAt, locale) }}</dd>
                </div>
              </dl>

              <div v-if="request.status === CatalogRequestStatus.Cancelled && request.cancelReason" class="mt-3 border-t border-red-100 pt-3 text-sm dark:border-red-950">
                <p class="font-medium text-red-700 dark:text-red-300">{{ $t('catalog.requests.fields.cancelReason') }}</p>
                <p class="mt-1 break-words leading-5 text-neutral-600 dark:text-neutral-300">{{ request.cancelReason }}</p>
              </div>
            </div>
          </section>

          <section v-if="hasActions" class="app-card p-3">
            <div class="grid gap-2">
              <UButton
                v-if="request.actions.canClaim"
                color="primary"
                icon="i-lucide-hand"
                block
                :loading="actionPending === 'claim'"
                :disabled="Boolean(actionPending)"
                @click="handleClaim"
              >
                {{ $t('catalog.requests.actions.claim') }}
              </UButton>

              <UPopover v-if="request.actions.canAbandon" :content="{ side: 'bottom', align: 'end', sideOffset: 8 }" :ui="{ content: 'w-64 p-3' }">
                <UButton
                  color="neutral"
                  variant="outline"
                  icon="i-lucide-log-out"
                  block
                  :loading="actionPending === 'abandon'"
                  :disabled="Boolean(actionPending)"
                >
                  {{ $t('catalog.requests.actions.abandon') }}
                </UButton>
                <template #content="{ close }">
                  <p class="text-sm font-medium text-neutral-950 dark:text-white">{{ $t('catalog.requests.actions.abandonConfirm') }}</p>
                  <p class="mt-1 text-xs leading-5 text-neutral-500 dark:text-neutral-400">{{ $t('catalog.requests.actions.abandonHint') }}</p>
                  <div class="mt-3 flex justify-end gap-2">
                    <UButton color="neutral" variant="ghost" size="xs" :disabled="actionPending === 'abandon'" @click="close">{{ $t('common.cancel') }}</UButton>
                    <UButton color="warning" size="xs" :loading="actionPending === 'abandon'" @click="handleAbandon(close)">{{ $t('common.confirm') }}</UButton>
                  </div>
                </template>
              </UPopover>

              <div v-if="request.actions.canSubmit && request.requestType === CatalogRequestType.Torrent" class="rounded-md border border-neutral-200 p-3 dark:border-neutral-800">
                <UFormField :label="$t('catalog.requests.fields.resultTorrent')">
                  <UInput
                    v-model="resultTorrentId"
                    class="w-full"
                    type="number"
                    min="1"
                    inputmode="numeric"
                    :disabled="Boolean(actionPending)"
                    :placeholder="$t('catalog.requests.detail.resultTorrentPlaceholder')"
                  />
                </UFormField>
                <UButton
                  class="mt-2"
                  color="primary"
                  variant="soft"
                  icon="i-lucide-send"
                  block
                  :loading="actionPending === 'submit'"
                  :disabled="parsedResultTorrentId <= 0 || Boolean(actionPending)"
                  @click="handleSubmitResult"
                >
                  {{ $t('catalog.requests.actions.submit') }}
                </UButton>
              </div>
              <UButton
                v-else-if="request.actions.canSubmit"
                color="primary"
                variant="soft"
                icon="i-lucide-send"
                block
                :loading="actionPending === 'submit'"
                :disabled="Boolean(actionPending)"
                @click="handleSubmitResult"
              >
                {{ $t('catalog.requests.actions.submitReseed') }}
              </UButton>

              <UPopover v-if="request.actions.canComplete" :content="{ side: 'bottom', align: 'end', sideOffset: 8 }" :ui="{ content: 'w-64 p-3' }">
                <UButton
                  color="success"
                  icon="i-lucide-circle-check"
                  block
                  :loading="actionPending === 'complete'"
                  :disabled="Boolean(actionPending)"
                >
                  {{ $t('catalog.requests.actions.complete') }}
                </UButton>
                <template #content="{ close }">
                  <p class="text-sm font-medium text-neutral-950 dark:text-white">{{ $t('catalog.requests.actions.completeConfirm') }}</p>
                  <p class="mt-1 text-xs leading-5 text-neutral-500 dark:text-neutral-400">{{ $t('catalog.requests.actions.completeHint') }}</p>
                  <div class="mt-3 flex justify-end gap-2">
                    <UButton color="neutral" variant="ghost" size="xs" :disabled="actionPending === 'complete'" @click="close">{{ $t('common.cancel') }}</UButton>
                    <UButton color="success" size="xs" :loading="actionPending === 'complete'" @click="handleComplete(close)">{{ $t('common.confirm') }}</UButton>
                  </div>
                </template>
              </UPopover>

              <UPopover v-if="request.actions.canCancel" :content="{ side: 'bottom', align: 'end', sideOffset: 8 }" :ui="{ content: 'w-72 p-3' }">
                <UButton
                  color="error"
                  variant="soft"
                  icon="i-lucide-x-circle"
                  block
                  :loading="actionPending === 'cancel'"
                  :disabled="Boolean(actionPending)"
                >
                  {{ $t('catalog.requests.actions.cancel') }}
                </UButton>
                <template #content="{ close }">
                  <p class="text-sm font-medium text-neutral-950 dark:text-white">{{ $t('catalog.requests.actions.cancelConfirm') }}</p>
                  <p class="mt-1 text-xs leading-5 text-neutral-500 dark:text-neutral-400">{{ $t('catalog.requests.actions.cancelHint') }}</p>
                  <UTextarea v-model="cancelReason" class="mt-3 w-full" :rows="2" :disabled="actionPending === 'cancel'" :placeholder="$t('catalog.requests.actions.cancelReason')" />
                  <div class="mt-3 flex justify-end gap-2">
                    <UButton color="neutral" variant="ghost" size="xs" :disabled="actionPending === 'cancel'" @click="close">{{ $t('common.cancel') }}</UButton>
                    <UButton color="error" size="xs" :loading="actionPending === 'cancel'" @click="handleCancel(close)">{{ $t('common.confirm') }}</UButton>
                  </div>
                </template>
              </UPopover>
            </div>
          </section>

          <UAlert v-if="errorMessage" color="error" variant="soft" icon="i-lucide-circle-alert" :title="errorMessage" />
        </aside>

        <CatalogCommentSection
          v-model:content="commentContent"
          v-model:editor-mode="commentEditorMode"
          v-model:active-report-id="activeCommentReportId"
          v-model:report-reason="commentReportReason"
          class="lg:col-start-1"
          section-id="request-comments"
          composer-id="request-comment-composer"
          :comments="comments"
          :total="commentTotal"
          :page="commentPage"
          :page-size="commentPageSize"
          :can-create="canCreateCatalogComment"
          :submit-pending="commentSubmitPending"
          :pending="commentsPending"
          :error="commentsError"
          :like-pending-id="commentLikePendingId"
          :report-pending="commentReportPending"
          :submit-reward="submitCommentReward"
          @submit="handleCommentSubmit"
          @page-change="goToCommentPage"
          @toggle-like="handleCommentLike"
          @reward-success="() => { void loadComments() }"
          @report="handleCommentReport"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import { CatalogRequestStatus, CatalogRequestType, type CatalogRequestDetail } from '~/composables/useCatalogRequests'
import type { CommentItem, CatalogCategory } from '~/composables/useCatalogTorrents'
import { formatDateTime, formatRelativeDateTime, localizeI18nName } from '~/utils/format'
import { renderUserMarkdown } from '~/utils/richText'

type CommentEditorMode = 'write' | 'preview'

definePageMeta({ middleware: 'auth' })

const { t, locale } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const toast = useToast()
const requestApi = useCatalogRequests()
const catalogApi = useCatalogTorrents()
const { fetchUser, hasPermission } = useAuth()

const request = ref<CatalogRequestDetail | null>(null)
const categories = ref<CatalogCategory[]>([])
const pending = ref(true)
const errorMessage = ref('')
const actionPending = ref('')
const resultTorrentId = ref('')
const cancelReason = ref('')
const comments = ref<CommentItem[]>([])
const commentTotal = ref(0)
const commentPage = ref(1)
const commentPageSize = 20
const commentsPending = ref(false)
const commentsError = ref('')
const commentContent = ref('')
const commentEditorMode = ref<CommentEditorMode>('write')
const commentSubmitPending = ref(false)
const commentLikePendingId = ref(0)
const activeCommentReportId = ref(0)
const commentReportReason = ref('')
const commentReportPending = ref(false)
let pageLoadSeq = 0

const numberFormatter = computed(() => new Intl.NumberFormat(locale.value, { maximumFractionDigits: 1 }))
const requestId = computed(() => Number(route.params.id))
const parsedResultTorrentId = computed(() => {
  const n = Number(resultTorrentId.value)
  return Number.isInteger(n) && n > 0 ? n : 0
})
const renderedDescription = computed(() => renderUserMarkdown(request.value?.description || '').trim())
const canCreateCatalogComment = computed(() => hasPermission(Permission.CatalogCommentCreate))
const requestTypeLabel = computed(() => request.value?.requestType === CatalogRequestType.Reseed ? t('catalog.requests.types.reseed') : t('catalog.requests.types.torrent'))
const hasRelatedTorrent = computed(() => Boolean(request.value?.targetTorrent?.exist || request.value?.resultTorrent?.exist))
const hasBothRelatedTorrents = computed(() => Boolean(request.value?.targetTorrent?.exist && request.value?.resultTorrent?.exist))
const categoryName = computed(() => {
  const category = categories.value.find(item => item.id === request.value?.categoryId)
  return category ? localizeI18nName(category.name, locale.value) : ''
})
const hasActions = computed(() => request.value ? Object.values(request.value.actions).some(Boolean) : false)

useHead(() => ({ title: request.value?.title || t('catalog.requests.detail.metaTitle') }))

onMounted(() => {
  void loadPage()
})

watch(requestId, (nextId, prevId) => {
  if (nextId === prevId) return
  resultTorrentId.value = ''
  cancelReason.value = ''
  commentPage.value = 1
  commentContent.value = ''
  activeCommentReportId.value = 0
  commentReportReason.value = ''
  void loadPage()
})

async function loadPage() {
  const seq = ++pageLoadSeq
  await Promise.all([loadCategories(), loadRequest(seq)])
  if (seq === pageLoadSeq && request.value) {
    await loadComments(seq)
  }
}

async function loadCategories() {
  if (categories.value.length > 0) return
  try {
    categories.value = (await catalogApi.listCategories()).list || []
  } catch {
    categories.value = []
  }
}

async function loadRequest(seq = ++pageLoadSeq) {
  if (!Number.isInteger(requestId.value) || requestId.value <= 0) {
    request.value = null
    errorMessage.value = t('catalog.requests.detail.invalidId')
    pending.value = false
    return
  }
  pending.value = true
  errorMessage.value = ''
  try {
    const data = await requestApi.getRequest(requestId.value)
    if (seq !== pageLoadSeq) return
    request.value = data
  } catch (error) {
    if (seq !== pageLoadSeq) return
    request.value = null
    errorMessage.value = apiErrorMessage(error)
  } finally {
    if (seq === pageLoadSeq) pending.value = false
  }
}

async function runAction(name: string, action: () => Promise<void>, successKey: string, refreshUser = false): Promise<boolean> {
  if (actionPending.value) return false
  actionPending.value = name
  errorMessage.value = ''
  try {
    await action()
    if (refreshUser) await fetchUser()
    toast.add({ title: t(successKey), color: 'success', icon: 'i-lucide-circle-check' })
    await loadRequest()
    return true
  } catch (error) {
    errorMessage.value = apiErrorMessage(error)
    return false
  } finally {
    actionPending.value = ''
  }
}

async function handleClaim() {
  await runAction('claim', () => requestApi.claimRequest(requestId.value), 'catalog.requests.actions.claimed')
}

async function handleAbandon(close: () => void) {
  const ok = await runAction('abandon', () => requestApi.abandonRequest(requestId.value), 'catalog.requests.actions.abandoned')
  if (ok) close()
}

async function handleSubmitResult() {
  const resultId = request.value?.requestType === CatalogRequestType.Torrent ? parsedResultTorrentId.value : 0
  await runAction('submit', () => requestApi.submitRequest(requestId.value, resultId), 'catalog.requests.actions.submitted')
}

async function handleComplete(close: () => void) {
  const action = hasPermission(Permission.AdminCatalogRequestManage)
    ? () => requestApi.completeRequestByAdmin(requestId.value)
    : () => requestApi.completeRequest(requestId.value)
  const ok = await runAction('complete', action, 'catalog.requests.actions.completed', true)
  if (ok) close()
}

async function handleCancel(close: () => void) {
  const action = hasPermission(Permission.AdminCatalogRequestManage)
    ? () => requestApi.cancelRequestByAdmin(requestId.value, cancelReason.value)
    : () => requestApi.cancelRequest(requestId.value, cancelReason.value)
  const ok = await runAction('cancel', action, 'catalog.requests.actions.cancelled', true)
  if (ok) close()
}

async function loadComments(seq = pageLoadSeq) {
  if (!request.value) return
  commentsPending.value = true
  commentsError.value = ''
  try {
    const data = await requestApi.listComments(requestId.value, commentPage.value, commentPageSize)
    if (seq !== pageLoadSeq) return
    comments.value = data.list || []
    commentTotal.value = data.total || 0
  } catch (error) {
    if (seq !== pageLoadSeq) return
    commentsError.value = apiErrorMessage(error)
  } finally {
    if (seq === pageLoadSeq) commentsPending.value = false
  }
}

async function handleCommentSubmit() {
  const content = commentContent.value.trim()
  if (content.length < 3 || commentSubmitPending.value) return
  commentSubmitPending.value = true
  try {
    const created = await requestApi.createComment(requestId.value, content)
    commentContent.value = ''
    commentEditorMode.value = 'write'
    commentPage.value = Math.max(1, Math.ceil((commentTotal.value + 1) / commentPageSize))
    toast.add({ title: t('catalog.torrents.detail.comments.created'), color: 'success', icon: 'i-lucide-circle-check' })
    await loadComments()
    const lastPage = Math.max(1, Math.ceil(commentTotal.value / commentPageSize))
    if (commentPage.value < lastPage) {
      commentPage.value = lastPage
      await loadComments()
    }
    await nextTick()
    document.getElementById(`comment-${created.id}`)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  } catch (error) {
    toast.add({ title: apiErrorMessage(error), color: 'error', icon: 'i-lucide-circle-alert' })
  } finally {
    commentSubmitPending.value = false
  }
}

async function handleCommentLike(comment: CommentItem) {
  if (commentLikePendingId.value) return
  commentLikePendingId.value = comment.id
  try {
    const data = await requestApi.toggleCommentLike(requestId.value, comment.id)
    comment.isLiked = data.isLiked
    comment.likeCount += data.isLiked ? 1 : -1
  } catch (error) {
    toast.add({ title: apiErrorMessage(error), color: 'error', icon: 'i-lucide-circle-alert' })
  } finally {
    commentLikePendingId.value = 0
  }
}

async function submitCommentReward(comment: CommentItem, amount: number) {
  await requestApi.rewardComment(requestId.value, comment.id, amount)
  await fetchUser()
}

async function handleCommentReport(commentId: number) {
  const reason = commentReportReason.value.trim()
  if (reason.length < 5 || commentReportPending.value) return
  commentReportPending.value = true
  try {
    await requestApi.reportComment(requestId.value, commentId, reason)
    toast.add({ title: t('catalog.torrents.detail.report.success'), color: 'success', icon: 'i-lucide-circle-check' })
    activeCommentReportId.value = 0
    commentReportReason.value = ''
  } catch (error) {
    toast.add({ title: apiErrorMessage(error), color: 'error', icon: 'i-lucide-circle-alert' })
  } finally {
    commentReportPending.value = false
  }
}

function goToCommentPage(value: number) {
  commentPage.value = value
  void loadComments()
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

function apiErrorMessage(error: unknown) {
  return error instanceof ApiError ? error.message : t('common.requestFailed')
}
</script>

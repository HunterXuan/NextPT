<template>
  <div class="min-h-[calc(100vh-4rem)] py-5">
    <div class="w-full px-3 sm:px-4 lg:px-6">
      <div v-if="pending" class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
        <div class="min-w-0 space-y-4">
          <div class="app-card h-64 animate-pulse" />
          <div class="app-card h-80 animate-pulse" />
        </div>
        <div class="app-card h-64 animate-pulse" />
      </div>

      <div v-else-if="errorMessage" class="app-card flex flex-col items-center justify-center px-4 py-16 text-center">
        <UIcon name="i-lucide-circle-alert" class="size-9 text-red-500" />
        <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ errorMessage }}</p>
        <div class="mt-4 flex flex-wrap items-center justify-center gap-2">
          <UButton color="neutral" variant="outline" size="sm" icon="i-lucide-refresh-cw" @click="loadPage">
            {{ $t('common.retry') }}
          </UButton>
          <UButton color="neutral" variant="ghost" size="sm" icon="i-lucide-arrow-left" :to="localePath('/forum')">
            {{ $t('forum.topicList.back') }}
          </UButton>
        </div>
      </div>

      <div v-else-if="topic && topicEditOpen" class="mx-auto grid w-full max-w-6xl grid-cols-1 gap-4 xl:grid-cols-[minmax(0,1fr)_300px] xl:items-start">
        <main class="min-w-0">
          <ForumTopicEditForm
            v-model:selected-category-id="editSelectedCategoryId"
            v-model:node-id="editForm.nodeId"
            v-model:subject="editForm.subject"
            v-model:content="editForm.content"
            v-model:editor-mode="topicEditEditorMode"
            :categories="editCategories"
            :nodes-pending="editNodesPending"
            :nodes-error="editNodesError"
            :action-pending="topicActionPending"
            :can-submit="canSubmitTopicEdit"
            :is-dirty="isTopicEditDirty"
            :submit-disabled-reason="topicEditSubmitDisabledReason"
            @submit="handleUpdateTopic"
            @cancel="closeTopicEdit"
          />
        </main>

        <aside class="app-sticky-offset space-y-3 xl:sticky">
          <section class="app-card p-3">
            <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('forum.detail.edit.guide.title') }}</h2>
            <ul class="mt-3 space-y-2 text-sm leading-6 text-neutral-600 dark:text-neutral-300">
              <li class="flex gap-2">
                <span class="mt-2 size-1.5 shrink-0 rounded-full bg-neutral-300 dark:bg-neutral-600" />
                <span>{{ $t('forum.detail.edit.guide.window') }}</span>
              </li>
              <li class="flex gap-2">
                <span class="mt-2 size-1.5 shrink-0 rounded-full bg-neutral-300 dark:bg-neutral-600" />
                <span>{{ $t('forum.detail.edit.guide.markdown') }}</span>
              </li>
              <li class="flex gap-2">
                <span class="mt-2 size-1.5 shrink-0 rounded-full bg-neutral-300 dark:bg-neutral-600" />
                <span>{{ $t('forum.detail.edit.guide.node') }}</span>
              </li>
              <li class="flex gap-2 rounded-md bg-amber-50 px-2 py-1.5 text-amber-800 dark:bg-amber-950/40 dark:text-amber-200">
                <UIcon name="i-lucide-triangle-alert" class="mt-1 size-4 shrink-0" />
                <span>{{ $t('forum.detail.edit.guide.discard') }}</span>
              </li>
            </ul>
          </section>

          <section class="app-card p-3">
            <dl class="space-y-2 text-sm">
              <div class="flex items-center justify-between gap-3">
                <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('forum.detail.edit.windowStatus') }}</dt>
                <dd>
                  <UBadge :color="topicEditStatusColor" variant="soft">
                    {{ topicEditStatusText }}
                  </UBadge>
                </dd>
              </div>
              <div class="flex items-center justify-between gap-3">
                <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('forum.create.summary.subjectLength') }}</dt>
                <dd class="font-medium tabular-nums text-neutral-950 dark:text-white">{{ numberFormatter.format(editForm.subject.trim().length) }}</dd>
              </div>
              <div class="flex items-center justify-between gap-3">
                <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('forum.create.summary.content') }}</dt>
                <dd class="font-medium tabular-nums text-neutral-950 dark:text-white">{{ numberFormatter.format(editForm.content.trim().length) }}</dd>
              </div>
            </dl>
          </section>
        </aside>
      </div>

      <div v-else-if="topic" class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_340px] lg:items-start">
        <main class="min-w-0 space-y-5">
          <nav class="flex items-center text-xs text-neutral-500 dark:text-neutral-400">
            <NuxtLink
              :to="localePath('/forum')"
              class="inline-flex items-center gap-1 font-medium transition-colors hover:text-primary dark:hover:text-primary"
            >
              <UIcon name="i-lucide-arrow-left" class="size-3.5" />
              <span>{{ $t('forum.topicList.back') }}</span>
            </NuxtLink>
          </nav>

          <ForumTopicCard
            v-model:append-content="topicAppendContent"
            v-model:append-editor-mode="topicAppendEditorMode"
            v-model:report-reason="topicReportReason"
            :topic="topic"
            :appends="topicAppends"
            :active-panel="activeTopicPanel"
            :action-pending="topicActionPending"
            :can-edit="canEditTopic"
            :can-append="canAppendTopic"
            :can-use-owner-actions="canUseTopicOwnerActions"
            @toggle-like="handleToggleTopicLike"
            @toggle-bookmark="handleToggleTopicBookmark"
            @edit="openTopicEdit"
            @open-panel="openTopicPanel"
            @close-panel="closeTopicPanel"
            @append="handleAppendTopic"
            @report="handleReportTopic"
          />

          <section class="app-card overflow-hidden">
            <div class="flex items-center justify-between gap-3 border-b border-neutral-200 px-4 py-3 dark:border-neutral-800">
              <div class="flex min-w-0 items-center gap-2">
                <h2 class="text-base font-semibold text-neutral-950 dark:text-white">{{ $t('forum.detail.replies.title') }}</h2>
                <UBadge color="neutral" variant="soft">
                  {{ $t('forum.detail.replies.summary', { count: numberFormatter.format(replyTotal) }) }}
                </UBadge>
              </div>
              <UTooltip :text="topic.isLocked ? $t('forum.detail.replyForm.locked') : !canCreateForumReply ? $t('common.noPermission') : $t('forum.detail.replyForm.title')">
                <span class="inline-flex shrink-0">
                  <UButton
                    color="neutral"
                    variant="ghost"
                    size="sm"
                    icon="i-lucide-reply"
                    :disabled="topic.isLocked || !canCreateForumReply"
                    @click="focusReplyComposer"
                  >
                    {{ $t('forum.detail.replyForm.submit') }}
                  </UButton>
                </span>
              </UTooltip>
            </div>

            <ForumReplyList
              v-model:active-report-id="activeReplyReportId"
              v-model:report-reason="replyReportReason"
              :replies="replies"
              :total="replyTotal"
              :page="replyPage"
              :page-size="replySize"
              :pending="repliesPending"
              :error="repliesError"
              :action-pending="replyActionPending"
              :can-quote="canCreateForumReply && !topic.isLocked"
              :submit-reward="submitReplyReward"
              @page-change="goToReplyPage"
              @toggle-like="handleToggleReplyLike"
              @reward-success="handleReplyRewardSuccess"
              @quote="insertReplyQuote"
              @report="handleReportReply"
            />

            <RichTextComposer
              id="forum-reply-composer"
              v-model="replyContent"
              v-model:mode="replyEditorMode"
              class="scroll-mt-32 border-t border-neutral-200 bg-neutral-50/60 p-4 dark:border-neutral-800 dark:bg-neutral-950/40"
              :placeholder="$t('forum.detail.replyForm.placeholder')"
              :disabled="replyCreatePending || topic.isLocked || !canCreateForumReply"
              :pending="replyCreatePending"
              :submit-disabled="!canCreateReply"
              :submit-disabled-text="canCreateForumReply ? '' : $t('common.noPermission')"
              :submit-label="$t('forum.detail.replyForm.submit')"
              :write-label="$t('common.editor.edit')"
              :preview-label="$t('common.editor.preview')"
              :preview-empty="$t('common.editor.previewEmpty')"
              :locked-text="!canCreateForumReply ? $t('common.noPermission') : topic.isLocked ? $t('forum.detail.replyForm.locked') : ''"
              @submit="handleCreateReply"
            />
          </section>
        </main>

        <ForumTopicSidebar
          v-model:move-node-id="moveNodeId"
          :topic="topic"
          :can-manage-topic="canManageForumTopic"
          :admin-nodes="adminNodes"
          :admin-categories="adminCategories"
          :admin-nodes-pending="adminNodesPending"
          :admin-action-pending="adminActionPending"
          :admin-error="adminError"
          :load-rewards="loadTopicRewards"
          :submit-reward="submitTopicReward"
          @admin-action="handleAdminTopicAction"
          @move="handleMoveTopic"
          @delete="handleAdminDeleteTopic"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import { useForum, type ForumReplyItem, type ForumTopicAppend, type ForumTopicDetail } from '~/composables/useForum'
import type { ForumTopicEditorMode } from '~/composables/useForumTopicEdit'

definePageMeta({
  middleware: 'auth'
})

type TopicPanel = 'append' | 'report'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const localePath = useLocalePath()
const toast = useToast()
const forum = useForum()
const { hasPermission, user } = useAuth()

const topicId = computed(() => Number(route.params.id || 0))
const topic = ref<ForumTopicDetail | null>(null)
const replies = ref<ForumReplyItem[]>([])
const replyTotal = ref(0)
const pending = ref(true)
const repliesPending = ref(false)
const errorMessage = ref('')
const repliesError = ref('')
const topicActionPending = ref('')
const replyActionPending = ref('')
const replyCreatePending = ref(false)

const replyPage = ref(readPositiveIntQuery('page', 1))
const replySize = 50
const activeTopicPanel = ref<TopicPanel | null>(null)
const activeReplyReportId = ref(0)
const topicAppendContent = ref('')
const topicAppendEditorMode = ref<ForumTopicEditorMode>('write')
const topicReportReason = ref('')
const replyReportReason = ref('')
const replyContent = ref('')
const replyEditorMode = ref<ForumTopicEditorMode>('write')
const replyTarget = ref<{ id: number, marker: string } | null>(null)
let pageLoadSeq = 0

const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const replyTotalPages = computed(() => Math.max(1, Math.ceil(replyTotal.value / replySize)))
const topicAppends = computed<ForumTopicAppend[]>(() => {
  return Array.isArray(topic.value?.appends) ? topic.value.appends.filter((append) => append?.content) : []
})

const {
  topicEditOpen,
  editCategories,
  editNodesPending,
  editNodesError,
  editSelectedCategoryId,
  editForm,
  topicEditEditorMode,
  canEditTopic,
  isTopicEditDirty,
  canSubmitTopicEdit,
  topicEditSubmitDisabledReason,
  topicEditStatusColor,
  topicEditStatusText,
  openTopicEdit,
  closeTopicEdit,
  handleUpdateTopic
} = useForumTopicEdit({
  topic,
  topicActionPending,
  onBeforeOpen: closeTopicPanel,
  onUpdated: loadTopic,
  onError: showErrorToast
})

const {
  canManageForumTopic,
  adminNodes,
  adminCategories,
  adminNodesPending,
  adminActionPending,
  adminError,
  moveNodeId,
  handleAdminTopicAction,
  handleMoveTopic,
  handleAdminDeleteTopic
} = useForumTopicModeration({
  topic,
  onUpdated: loadTopic
})

const canAppendTopic = computed(() => {
  return Boolean(topic.value && !topic.value.isLocked && user.value?.user.id && topic.value.author?.id === user.value.user.id && topicAppends.value.length < 3)
})
const canUseTopicOwnerActions = computed(() => canEditTopic.value || canAppendTopic.value || activeTopicPanel.value === 'append')
const canCreateForumReply = computed(() => hasPermission(Permission.ForumReplyCreate))
const canCreateReply = computed(() => {
  return Boolean(canCreateForumReply.value && topic.value && !topic.value.isLocked && replyContent.value.trim().length >= 2 && !replyCreatePending.value)
})

useHead(() => ({
  title: topic.value?.subject || t('forum.detail.metaTitle')
}))

onMounted(() => {
  void loadPage()
})

watch(topicId, (nextId, prevId) => {
  if (nextId === prevId) return
  closeTopicEdit()
  closeTopicPanel()
  activeReplyReportId.value = 0
  replyReportReason.value = ''
  replyContent.value = ''
  replyTarget.value = null
  replyPage.value = readPositiveIntQuery('page', 1)
  void loadPage()
})

watch(() => route.hash, () => {
  void nextTick(scrollToReplyHash)
})

function readFirstQueryValue(key: string) {
  const value = route.query[key]
  return Array.isArray(value) ? value[0] : value
}

function readPositiveIntQuery(key: string, fallback: number) {
  const parsed = Number(readFirstQueryValue(key))
  return Number.isInteger(parsed) && parsed > 0 ? parsed : fallback
}

async function loadPage() {
  const seq = ++pageLoadSeq
  if (!Number.isInteger(topicId.value) || topicId.value <= 0) {
    topic.value = null
    replies.value = []
    replyTotal.value = 0
    pending.value = false
    errorMessage.value = t('forum.detail.invalidId')
    return
  }

  pending.value = true
  errorMessage.value = ''
  try {
    await Promise.all([loadTopic(seq), loadReplies(seq)])
  } catch (error) {
    if (seq !== pageLoadSeq) return
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    if (seq === pageLoadSeq) pending.value = false
  }
}

async function loadTopic(seq = pageLoadSeq) {
  const data = await forum.getTopic(topicId.value)
  if (seq !== pageLoadSeq) return
  topic.value = data
  moveNodeId.value = data.nodeId
}

async function loadReplies(seq = pageLoadSeq) {
  repliesPending.value = true
  repliesError.value = ''
  try {
    const data = await forum.listReplies(topicId.value, replyPage.value, replySize)
    if (seq !== pageLoadSeq) return
    replies.value = data.list || []
    replyTotal.value = data.total || 0

    if (replyPage.value > replyTotalPages.value) {
      replyPage.value = replyTotalPages.value
      await loadReplies(seq)
      return
    }

    await nextTick(scrollToReplyHash)
  } catch (error) {
    if (seq !== pageLoadSeq) return
    replies.value = []
    replyTotal.value = 0
    repliesError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
    if (pending.value) throw error
  } finally {
    if (seq === pageLoadSeq) repliesPending.value = false
  }
}

function goToReplyPage(nextPage: number) {
  replyPage.value = Math.min(Math.max(1, nextPage), replyTotalPages.value)
  void router.replace({
    path: route.path,
    query: nextReplyQuery(replyPage.value)
  })
  void loadReplies()
}

function nextReplyQuery(page: number) {
  const query = { ...route.query }
  if (page <= 1) {
    delete query.page
  } else {
    query.page = String(page)
  }
  return query
}

function scrollToReplyHash() {
  const id = route.hash.replace(/^#/, '')
  if (!id.startsWith('reply-')) return
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

async function handleToggleTopicLike() {
  if (!topic.value) return
  topicActionPending.value = 'like'
  try {
    const nextLiked = !topic.value.isLiked
    await forum.toggleTopicLike(topic.value.id)
    topic.value.isLiked = nextLiked
    topic.value.likeCount = Math.max(0, Number(topic.value.likeCount || 0) + (nextLiked ? 1 : -1))
  } catch (error) {
    showErrorToast(error)
  } finally {
    topicActionPending.value = ''
  }
}

async function handleToggleTopicBookmark() {
  if (!topic.value) return
  topicActionPending.value = 'bookmark'
  try {
    if (topic.value.isBookmarked) {
      await forum.unbookmarkTopic(topic.value.id)
    } else {
      await forum.bookmarkTopic(topic.value.id)
    }
    topic.value.isBookmarked = !topic.value.isBookmarked
  } catch (error) {
    showErrorToast(error)
  } finally {
    topicActionPending.value = ''
  }
}

function openTopicPanel(panel: TopicPanel) {
  if (topicEditOpen.value) closeTopicEdit()
  activeTopicPanel.value = activeTopicPanel.value === panel ? null : panel
  if (activeTopicPanel.value === 'append') {
    topicAppendEditorMode.value = 'write'
  }
}

function closeTopicPanel() {
  activeTopicPanel.value = null
  topicAppendContent.value = ''
  topicAppendEditorMode.value = 'write'
  topicReportReason.value = ''
}

async function handleAppendTopic() {
  if (!topic.value || !topicAppendContent.value.trim()) return

  topicActionPending.value = 'append'
  try {
    await forum.appendTopic(topic.value.id, topicAppendContent.value.trim())
    toast.add({ title: t('forum.detail.append.success'), color: 'success', icon: 'i-lucide-check-circle' })
    closeTopicPanel()
    await loadTopic()
  } catch (error) {
    showErrorToast(error)
  } finally {
    topicActionPending.value = ''
  }
}

async function submitTopicReward(amount: number) {
  if (!topic.value) return
  await forum.rewardTopic(topic.value.id, amount)
}

async function loadTopicRewards(page: number, size: number) {
  if (!topic.value) return { list: [], total: 0 }
  return await forum.listTopicRewards(topic.value.id, page, size)
}

async function handleReportTopic() {
  if (!topic.value || !topicReportReason.value.trim()) return

  topicActionPending.value = 'report'
  try {
    await forum.reportTopic(topic.value.id, topicReportReason.value.trim())
    toast.add({ title: t('forum.detail.report.success'), color: 'success', icon: 'i-lucide-check-circle' })
    closeTopicPanel()
  } catch (error) {
    showErrorToast(error)
  } finally {
    topicActionPending.value = ''
  }
}

async function handleCreateReply() {
  if (!topic.value || !canCreateReply.value) return

  replyCreatePending.value = true
  try {
    const content = replyContent.value.trim()
    const replyTo = replyTarget.value && content.includes(replyTarget.value.marker) ? replyTarget.value.id : 0
    const created = await forum.createReply(topic.value.id, content, replyTo)
    toast.add({ title: t('forum.detail.replyForm.success'), color: 'success', icon: 'i-lucide-check-circle' })
    replyContent.value = ''
    replyTarget.value = null
    replyEditorMode.value = 'write'
    replyPage.value = Math.max(1, Math.ceil((replyTotal.value + 1) / replySize))
    await Promise.all([loadTopic(), loadReplies()])
    if (replyPage.value < replyTotalPages.value) {
      replyPage.value = replyTotalPages.value
      await loadReplies()
    }
    await router.replace({ path: route.path, query: nextReplyQuery(replyPage.value) })
    await nextTick()
    document.getElementById(`reply-${created.id}`)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  } catch (error) {
    showErrorToast(error)
  } finally {
    replyCreatePending.value = false
  }
}

async function handleToggleReplyLike(reply: ForumReplyItem) {
  replyActionPending.value = `like:${reply.id}`
  try {
    const nextLiked = !reply.isLiked
    await forum.toggleReplyLike(reply.id)
    reply.isLiked = nextLiked
    reply.likeCount = Math.max(0, Number(reply.likeCount || 0) + (nextLiked ? 1 : -1))
  } catch (error) {
    showErrorToast(error)
  } finally {
    replyActionPending.value = ''
  }
}

async function submitReplyReward(reply: ForumReplyItem, amount: number) {
  await forum.rewardReply(reply.id, amount)
}

function handleReplyRewardSuccess(reply: ForumReplyItem) {
  reply.rewardCount = Number(reply.rewardCount || 0) + 1
}

async function handleReportReply(replyId: number) {
  const reason = replyReportReason.value.trim()
  if (reason.length < 5) return

  replyActionPending.value = `report:${replyId}`
  try {
    await forum.reportReply(replyId, reason)
    toast.add({ title: t('forum.detail.report.success'), color: 'success', icon: 'i-lucide-check-circle' })
    activeReplyReportId.value = 0
    replyReportReason.value = ''
  } catch (error) {
    showErrorToast(error)
  } finally {
    replyActionPending.value = ''
  }
}

function insertReplyQuote(quote: string, replyId: number) {
  if (!canCreateForumReply.value || topic.value?.isLocked) return
  replyContent.value = replyContent.value.trim() ? `${replyContent.value.trim()}\n\n${quote}` : quote
  replyTarget.value = { id: replyId, marker: quote.trim() }
  focusReplyComposer()
}

function focusReplyComposer() {
  if (topic.value?.isLocked || !canCreateForumReply.value) return
  replyEditorMode.value = 'write'
  void nextTick(() => {
    const composer = document.getElementById('forum-reply-composer')
    composer?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    composer?.querySelector('textarea')?.focus({ preventScroll: true })
  })
}

function showErrorToast(error: unknown) {
  toast.add({
    title: error instanceof ApiError ? error.message : t('common.requestFailed'),
    color: 'error',
    icon: 'i-lucide-circle-alert'
  })
}
</script>

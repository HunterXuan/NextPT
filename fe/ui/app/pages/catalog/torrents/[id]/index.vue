<template>
  <div class="min-h-[calc(100vh-4rem)] overflow-x-hidden py-5 lg:overflow-x-visible">
    <div class="w-full px-3 sm:px-4 lg:px-6">
      <div v-if="pending" class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_44px_320px] lg:items-start">
        <div class="min-w-0 space-y-4">
          <div class="app-card h-48 animate-pulse" />
          <div class="app-card h-64 animate-pulse" />
        </div>
        <div class="hidden lg:block" />
        <div class="app-card h-80 animate-pulse" />
      </div>

      <div v-else-if="errorMessage" class="app-card flex flex-col items-center justify-center px-4 py-16 text-center">
        <UIcon name="i-lucide-circle-alert" class="size-9 text-red-500" />
        <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ errorMessage }}</p>
        <div class="mt-4 flex flex-wrap items-center justify-center gap-2">
          <UButton color="neutral" variant="outline" size="sm" icon="i-lucide-refresh-cw" @click="loadPage">
            {{ $t('common.retry') }}
          </UButton>
          <UButton color="neutral" variant="ghost" size="sm" icon="i-lucide-arrow-left" :to="localePath('/catalog/torrents')">
            {{ $t('catalog.torrents.metaTitle') }}
          </UButton>
        </div>
      </div>

      <div v-else-if="torrent" class="grid min-w-0 gap-4 lg:grid-cols-[minmax(0,1fr)_44px_320px] lg:items-start">
        <main class="min-w-0 space-y-5">
          <CatalogTorrentDetailHeader
            :torrent="torrent"
            :category-name="categoryName"
            :can-owner-edit="canOwnerEditTorrent"
            :can-resubmit="canResubmitTorrent"
            :resubmit-pending="resubmitPending"
            :download-pending="downloadPending"
            :like-pending="likePending"
            :bookmark-pending="bookmarkPending"
            :file-panel-open="filePanelOpen"
            :peer-view="peerView"
            @resubmit="handleResubmit"
            @download="handleDownload"
            @toggle-like="handleToggleLike"
            @toggle-bookmark="handleToggleBookmark"
            @toggle-files="handleFileStatClick"
            @select-peer-view="handlePeerStatClick"
          />

          <CatalogTorrentSubtitlesPanel
            v-model:open="subtitlesPanelOpen"
            :torrent-id="torrent.id"
          />

          <CatalogTorrentMetadataDetail v-if="hasTorrentMetadata && torrent.metadata" :metadata="torrent.metadata" />

          <section id="torrent-description" class="app-card scroll-mt-24 overflow-hidden">
            <div class="flex items-center gap-2 border-b border-neutral-200/80 px-4 py-3 dark:border-neutral-800">
              <UIcon name="i-lucide-file-text" class="size-4 shrink-0 text-primary" />
              <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('catalog.torrents.detail.description.title') }}</h2>
            </div>
            <div class="p-4">
              <div
                v-if="renderedDescription"
                class="rich-text"
                v-html="renderedDescription"
              />
              <p v-else class="text-sm text-neutral-500 dark:text-neutral-400">
                {{ $t('catalog.torrents.detail.description.empty') }}
              </p>
            </div>
          </section>

          <CatalogTorrentRelatedPanel :items="relatedTorrents" />

          <CatalogCommentSection
            v-model:content="commentForm.content"
            v-model:editor-mode="commentEditorMode"
            v-model:active-report-id="activeCommentReportId"
            v-model:report-reason="commentReportReason"
            section-id="torrent-comments"
            composer-id="torrent-comment-composer"
            :comments="comments"
            :total="commentTotal"
            :page="commentPage"
            :page-size="commentSize"
            :can-create="canCreateCatalogComment"
            :submit-pending="commentSubmitPending"
            :pending="commentsPending"
            :error="commentsError"
            :like-pending-id="commentLikePendingId"
            :report-pending="reportPending"
            :submit-reward="submitCommentReward"
            @submit="handleCommentSubmit"
            @page-change="goToCommentPage"
            @toggle-like="handleCommentLike"
            @reward-success="handleCommentRewardSuccess"
            @report="handleCommentReport"
          />
          <div id="torrent-bottom" class="h-px scroll-mt-24" />
        </main>

        <CatalogTorrentSectionRail
          :items="sectionNavItems"
          :active-id="activeSectionId"
          @select="scrollToSection"
        />

        <aside class="app-sticky-offset app-sticky-scroll min-w-0 space-y-3 lg:sticky lg:-mx-1.5 lg:max-h-[calc(100vh-var(--app-sticky-top,5rem)-1rem)] lg:overflow-y-auto lg:px-1.5 lg:pb-2">
          <CatalogTorrentReviewPanel
            v-if="canReviewCatalogTorrent"
            :torrent-id="torrent.id"
            @reviewed="handleTorrentReviewed"
          />

          <CatalogTorrentInfoCard
            :torrent="torrent"
            :category-name="categoryName"
            :can-owner-edit="canOwnerEditTorrent"
          />

          <RewardPanel
            :title="$t('catalog.torrents.detail.reward.title')"
            :source-key="torrent.id"
            summary-key="catalog.torrents.detail.reward.summary"
            all-title-key="catalog.torrents.detail.reward.allTitle"
            all-description-key="catalog.torrents.detail.reward.allDescription"
            success-key="catalog.torrents.detail.reward.success"
            :load-rewards="loadTorrentRewards"
            :submit-reward="submitTorrentReward"
          />

          <CatalogTorrentAdminPanel
            v-if="canManageCatalogTorrent"
            :torrent="torrent"
            @patch="handleTorrentPatch"
          />
        </aside>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import CatalogTorrentRelatedPanel from '~/components/catalog/TorrentRelatedPanel.vue'
import type { TorrentPeerView } from '~/components/catalog/TorrentPeersPanel.vue'
import type { TorrentSectionNavItem } from '~/components/catalog/TorrentSectionRail.vue'
import { ApiError } from '~/composables/useApi'
import { TorrentStatus, type CatalogCategory, type CommentItem, type TorrentDetail, type TorrentRelatedItem } from '~/composables/useCatalogTorrents'
import { downloadBlob, fallbackTorrentFilename } from '~/utils/download'
import { localizeI18nName } from '~/utils/format'
import { renderUserMarkdown } from '~/utils/richText'

type CommentEditorMode = 'write' | 'preview'

definePageMeta({
  middleware: 'auth'
})

const { t, locale } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const toast = useToast()
const catalogTorrents = useCatalogTorrents()
const { user, hasPermission } = useAuth()

const torrent = ref<TorrentDetail | null>(null)
const categories = ref<CatalogCategory[]>([])
const pending = ref(true)
const errorMessage = ref('')

const downloadPending = ref(false)
const likePending = ref(false)
const bookmarkPending = ref(false)
const resubmitPending = ref(false)

const filePanelOpen = ref(false)
const peerView = ref<TorrentPeerView | null>(null)
const subtitlesPanelOpen = ref(false)

const comments = ref<CommentItem[]>([])
const relatedTorrents = ref<TorrentRelatedItem[]>([])
const commentTotal = ref(0)
const commentSize = 20
const commentPage = ref(1)
const commentsPending = ref(false)
const commentsError = ref('')
const commentSubmitPending = ref(false)
const commentLikePendingId = ref(0)
const activeCommentReportId = ref(0)
const commentReportReason = ref('')
const reportPending = ref(false)
const commentEditorMode = ref<CommentEditorMode>('write')
const commentForm = reactive({ content: '' })

const activeSectionId = ref('torrent-top')
let sectionObserver: IntersectionObserver | null = null
let pageLoadSeq = 0

const torrentId = computed(() => readRouteId())
const commentTotalPages = computed(() => Math.max(1, Math.ceil(commentTotal.value / commentSize)))
const renderedDescription = computed(() => renderUserMarkdown(torrent.value?.description || '').trim())
const hasTorrentMetadata = computed(() => {
  const metadata = torrent.value?.metadata
  if (metadata?.data) return true
  const binding = metadata?.binding
  return Boolean(binding && (binding.tmdbId || binding.imdbId || binding.doubanId || binding.bangumiId))
})
const canDownloadTorrent = computed(() => hasPermission(Permission.CatalogTorrentDownload))
const canCreateCatalogComment = computed(() => hasPermission(Permission.CatalogCommentCreate))
const canManageCatalogTorrent = computed(() => hasPermission(Permission.AdminCatalogTorrentManage))
const canReviewCatalogTorrent = computed(() => Boolean(canManageCatalogTorrent.value && torrent.value?.status === TorrentStatus.Pending))
const canOwnerEditTorrent = computed(() => Boolean(torrent.value && !canManageCatalogTorrent.value && user.value?.user.id === torrent.value.owner?.id))
const canResubmitTorrent = computed(() => Boolean(canOwnerEditTorrent.value && torrent.value?.status === TorrentStatus.Rejected))

const categoryName = computed(() => {
  if (!torrent.value) return '-'
  const category = categories.value.find(item => item.id === torrent.value?.categoryId)
  return category ? localizeI18nName(category.name, locale.value, category.slug || `#${category.id}`) : t('catalog.torrents.unknownCategory')
})

const sectionNavItems = computed<TorrentSectionNavItem[]>(() => {
  const items: TorrentSectionNavItem[] = [
    { id: 'torrent-top', icon: 'i-lucide-arrow-up', label: t('catalog.torrents.detail.navigation.top') },
    { id: 'torrent-subtitles', icon: 'i-lucide-captions', label: t('catalog.torrents.detail.subtitles.title') }
  ]
  if (hasTorrentMetadata.value) {
    items.push({ id: 'torrent-metadata', icon: 'i-lucide-clapperboard', label: t('catalog.torrents.metadata.title') })
  }
  items.push({ id: 'torrent-description', icon: 'i-lucide-align-left', label: t('catalog.torrents.detail.description.title') })
  if (relatedTorrents.value.length > 0) {
    items.push({ id: 'torrent-related', icon: 'i-lucide-layers', label: t('catalog.torrents.detail.related.title') })
  }
  items.push(
    { id: 'torrent-comments', icon: 'i-lucide-message-square', label: t('catalog.torrents.detail.comments.title') },
    { id: 'torrent-bottom', icon: 'i-lucide-arrow-down', label: t('catalog.torrents.detail.navigation.bottom') }
  )
  return items
})

onMounted(() => {
  void loadPage()
})

watch(torrentId, (nextId, prevId) => {
  if (nextId !== prevId) void loadPage()
})

watch(() => route.hash, () => {
  void nextTick(() => scrollToCommentHash())
})

onBeforeUnmount(() => {
  sectionObserver?.disconnect()
  sectionObserver = null
})

function readRouteId() {
  const raw = Array.isArray(route.params.id) ? route.params.id[0] : route.params.id
  const id = Number(raw)
  return Number.isInteger(id) && id > 0 ? id : 0
}

function readCommentPageQuery() {
  const raw = Array.isArray(route.query.commentPage) ? route.query.commentPage[0] : route.query.commentPage
  const page = Number(raw)
  return Number.isInteger(page) && page > 0 ? page : 1
}

async function loadPage() {
  const seq = ++pageLoadSeq
  if (torrentId.value <= 0) {
    torrent.value = null
    errorMessage.value = t('catalog.torrents.detail.invalidId')
    pending.value = false
    return
  }

  pending.value = true
  errorMessage.value = ''
  try {
    const [detail, categoryList] = await Promise.all([
      catalogTorrents.getTorrent(torrentId.value),
      categories.value.length > 0
        ? Promise.resolve({ list: categories.value })
        : catalogTorrents.listCategories().catch(() => ({ list: [] }))
    ])
    if (seq !== pageLoadSeq) return

    torrent.value = detail
    categories.value = categoryList.list || []
    resetInteractionState()
    void loadComments(seq)
    if (hasTorrentMetadata.value) {
      void loadRelatedTorrents(seq)
    }
  } catch (error) {
    if (seq !== pageLoadSeq) return
    torrent.value = null
    resetInteractionState()
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    if (seq === pageLoadSeq) {
      pending.value = false
      if (torrent.value) {
        void nextTick(setupSectionObserver)
      }
    }
  }
}

function resetInteractionState() {
  filePanelOpen.value = false
  peerView.value = null
  subtitlesPanelOpen.value = false
  relatedTorrents.value = []
  comments.value = []
  commentPage.value = readCommentPageQuery()
  commentTotal.value = 0
  commentsError.value = ''
  activeCommentReportId.value = 0
  commentReportReason.value = ''
  commentForm.content = ''
  commentEditorMode.value = 'write'
  activeSectionId.value = 'torrent-top'
}

async function loadRelatedTorrents(seq: number) {
  if (!torrent.value) return
  try {
    const out = await catalogTorrents.listRelatedTorrents(torrent.value.id, 8)
    if (seq !== pageLoadSeq) return
    relatedTorrents.value = out.list || []
  } catch {
    if (seq !== pageLoadSeq) return
    relatedTorrents.value = []
  }
}

function handleTorrentPatch(patch: Partial<TorrentDetail>) {
  if (!torrent.value) return
  Object.assign(torrent.value, patch)
}

function handleFileStatClick() {
  filePanelOpen.value = !filePanelOpen.value
  if (filePanelOpen.value) peerView.value = null
}

function handlePeerStatClick(view: TorrentPeerView) {
  if (peerView.value === view) {
    peerView.value = null
    return
  }
  filePanelOpen.value = false
  peerView.value = view
}

function scrollToSection(id: string) {
  activeSectionId.value = id
  if (id === 'torrent-subtitles') {
    subtitlesPanelOpen.value = true
  }
  if (id === 'torrent-bottom') {
    window.scrollTo({ top: document.documentElement.scrollHeight, behavior: 'smooth' })
    return
  }
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function setupSectionObserver() {
  if (typeof window === 'undefined' || !('IntersectionObserver' in window)) return

  sectionObserver?.disconnect()
  sectionObserver = new IntersectionObserver((entries) => {
    const visibleEntry = entries
      .filter((entry) => entry.isIntersecting)
      .sort((a, b) => {
        if (b.intersectionRatio !== a.intersectionRatio) return b.intersectionRatio - a.intersectionRatio
        return a.boundingClientRect.top - b.boundingClientRect.top
      })[0]
    if (visibleEntry?.target.id) {
      activeSectionId.value = visibleEntry.target.id
    }
  }, {
    rootMargin: '-24% 0px -62% 0px',
    threshold: [0, 0.1, 0.25, 0.5]
  })

  for (const item of sectionNavItems.value) {
    const element = document.getElementById(item.id)
    if (element) sectionObserver.observe(element)
  }
}

async function handleResubmit() {
  if (!torrent.value || resubmitPending.value) return
  resubmitPending.value = true
  try {
    const out = await catalogTorrents.resubmitTorrent(torrent.value.id)
    toast.add({
      title: out.status === TorrentStatus.Published ? t('catalog.torrents.detail.review.published') : t('catalog.torrents.detail.review.resubmitted'),
      color: 'success',
      icon: 'i-lucide-check-circle'
    })
    await loadPage()
  } catch (error) {
    showErrorToast(error)
  } finally {
    resubmitPending.value = false
  }
}

async function handleTorrentReviewed() {
  await navigateTo(localePath('/admin/catalog/reviews'))
}

async function handleDownload() {
  if (!canDownloadTorrent.value || !torrent.value || downloadPending.value) return
  downloadPending.value = true
  try {
    const out = await catalogTorrents.downloadTorrent(torrent.value.id)
    downloadBlob(out.blob, out.filename || fallbackTorrentFilename(torrent.value))
  } catch (error) {
    showErrorToast(error)
  } finally {
    downloadPending.value = false
  }
}

async function handleToggleLike() {
  if (!torrent.value || likePending.value) return
  likePending.value = true
  try {
    const out = await catalogTorrents.toggleLike(torrent.value.id)
    if (torrent.value.isLiked !== out.isLiked) {
      torrent.value.likeCount = Math.max(0, Number(torrent.value.likeCount || 0) + (out.isLiked ? 1 : -1))
    }
    torrent.value.isLiked = out.isLiked
  } catch (error) {
    showErrorToast(error)
  } finally {
    likePending.value = false
  }
}

async function handleToggleBookmark() {
  if (!torrent.value || bookmarkPending.value) return
  bookmarkPending.value = true
  try {
    if (torrent.value.isBookmarked) {
      await catalogTorrents.unbookmark(torrent.value.id)
      torrent.value.isBookmarked = false
    } else {
      await catalogTorrents.bookmark(torrent.value.id)
      torrent.value.isBookmarked = true
    }
  } catch (error) {
    showErrorToast(error)
  } finally {
    bookmarkPending.value = false
  }
}

async function loadTorrentRewards(page: number, size: number) {
  if (torrentId.value <= 0) return { list: [], total: 0 }
  return await catalogTorrents.listRewards(torrentId.value, page, size)
}

async function submitTorrentReward(amount: number) {
  if (!torrent.value) return
  await catalogTorrents.rewardTorrent(torrent.value.id, amount)
}

async function loadComments(seq = pageLoadSeq) {
  if (torrentId.value <= 0 || commentsPending.value) return
  commentsPending.value = true
  commentsError.value = ''
  try {
    const data = await catalogTorrents.listComments(torrentId.value, commentPage.value, commentSize)
    if (seq !== pageLoadSeq) return
    comments.value = data.list || []
    commentTotal.value = data.total || 0

    if (commentPage.value > commentTotalPages.value) {
      commentPage.value = commentTotalPages.value
      const nextData = await catalogTorrents.listComments(torrentId.value, commentPage.value, commentSize)
      if (seq !== pageLoadSeq) return
      comments.value = nextData.list || []
      commentTotal.value = nextData.total || 0
    }
    await nextTick()
    scrollToCommentHash('auto')
  } catch (error) {
    if (seq !== pageLoadSeq) return
    comments.value = []
    commentTotal.value = 0
    commentsError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    if (seq === pageLoadSeq) commentsPending.value = false
  }
}

function goToCommentPage(nextPage: number) {
  commentPage.value = Math.min(Math.max(1, nextPage), commentTotalPages.value)
  void loadComments()
}

function scrollToCommentAnchor(id: string, behavior: ScrollBehavior = 'smooth') {
  document.getElementById(id)?.scrollIntoView({ behavior, block: 'start' })
}

function scrollToCommentHash(behavior: ScrollBehavior = 'smooth') {
  const id = route.hash.startsWith('#') ? route.hash.slice(1) : ''
  if (!id.startsWith('comment-')) return
  scrollToCommentAnchor(id, behavior)
}

async function handleCommentSubmit() {
  const content = commentForm.content.trim()
  if (!canCreateCatalogComment.value || !torrent.value || content.length < 3 || commentSubmitPending.value) return

  commentSubmitPending.value = true
  try {
    const created = await catalogTorrents.createComment(torrent.value.id, content)
    commentForm.content = ''
    commentEditorMode.value = 'write'
    toast.add({
      title: t('catalog.torrents.detail.comments.created'),
      color: 'success',
      icon: 'i-lucide-check-circle'
    })
    commentPage.value = Math.max(1, Math.ceil((commentTotal.value + 1) / commentSize))
    await loadComments()
    if (commentPage.value < commentTotalPages.value) {
      commentPage.value = commentTotalPages.value
      await loadComments()
    }
    await nextTick()
    scrollToCommentAnchor(`comment-${created.id}`)
  } catch (error) {
    showErrorToast(error)
  } finally {
    commentSubmitPending.value = false
  }
}

async function handleCommentLike(comment: CommentItem) {
  if (!torrent.value || commentLikePendingId.value > 0) return
  commentLikePendingId.value = comment.id
  try {
    const out = await catalogTorrents.toggleCommentLike(torrent.value.id, comment.id)
    if (comment.isLiked !== out.isLiked) {
      comment.likeCount = Math.max(0, comment.likeCount + (out.isLiked ? 1 : -1))
    }
    comment.isLiked = out.isLiked
  } catch (error) {
    showErrorToast(error)
  } finally {
    commentLikePendingId.value = 0
  }
}

async function submitCommentReward(comment: CommentItem, amount: number) {
  if (!torrent.value) return
  await catalogTorrents.rewardComment(torrent.value.id, comment.id, amount)
}

function handleCommentRewardSuccess(comment: CommentItem) {
  comment.rewardCount += 1
}

async function handleCommentReport(commentId: number) {
  if (!torrent.value || reportPending.value) return
  const reason = commentReportReason.value.trim()
  if (reason.length < 5) return

  reportPending.value = true
  try {
    await catalogTorrents.reportComment(torrent.value.id, commentId, reason)
    activeCommentReportId.value = 0
    commentReportReason.value = ''
    toast.add({
      title: t('catalog.torrents.detail.report.success'),
      color: 'success',
      icon: 'i-lucide-check-circle'
    })
  } catch (error) {
    showErrorToast(error)
  } finally {
    reportPending.value = false
  }
}

function showErrorToast(error: unknown) {
  toast.add({
    title: error instanceof ApiError ? error.message : t('common.requestFailed'),
    color: 'error',
    icon: 'i-lucide-circle-alert'
  })
}

useSeoMeta({
  title: () => torrent.value?.name || t('catalog.torrents.detail.metaTitle'),
  robots: 'noindex, nofollow'
})
</script>

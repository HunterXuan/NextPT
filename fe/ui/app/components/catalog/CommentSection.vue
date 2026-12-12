<template>
  <section :id="sectionId" class="app-card scroll-mt-24 overflow-hidden">
    <div class="flex items-center justify-between gap-3 border-b border-neutral-200/80 px-4 py-3 dark:border-neutral-800">
      <div class="flex min-w-0 items-center gap-2">
        <UIcon name="i-lucide-message-square" class="size-4 shrink-0 text-primary" />
        <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ t('catalog.torrents.detail.comments.title') }}</h2>
        <UBadge color="neutral" variant="soft" size="sm">
          {{ t('catalog.torrents.detail.comments.summary', { count: numberFormatter.format(total) }) }}
        </UBadge>
      </div>
      <UTooltip :text="canCreate ? t('catalog.torrents.detail.comments.submit') : t('common.noPermission')">
        <span class="inline-flex shrink-0">
          <UButton color="neutral" variant="ghost" size="xs" icon="i-lucide-reply" :disabled="!canCreate" @click="focusComposer">
            {{ t('catalog.torrents.detail.comments.submit') }}
          </UButton>
        </span>
      </UTooltip>
    </div>

    <CatalogCommentList
      v-model:active-report-id="activeReportIdValue"
      v-model:report-reason="reportReasonValue"
      :comments="comments"
      :total="total"
      :page="page"
      :page-size="pageSize"
      :pending="pending"
      :error="error"
      :like-pending-id="likePendingId"
      :report-pending="reportPending"
      :submit-reward="submitReward"
      @page-change="emit('pageChange', $event)"
      @toggle-like="emit('toggleLike', $event)"
      @reward-success="emit('rewardSuccess', $event)"
      @quote="insertQuote"
      @report="emit('report', $event)"
    />

    <RichTextComposer
      :id="composerId"
      ref="commentComposer"
      v-model="contentValue"
      v-model:mode="editorModeValue"
      class="scroll-mt-32 border-t border-neutral-200 bg-neutral-50/60 p-4 dark:border-neutral-800 dark:bg-neutral-950/40"
      :rows="4"
      :placeholder="canCreate ? t('catalog.torrents.detail.comments.placeholder') : t('common.noPermission')"
      :disabled="!canCreate || submitPending"
      :pending="submitPending"
      :submit-label="t('catalog.torrents.detail.comments.submit')"
      :write-label="t('catalog.torrents.detail.comments.edit')"
      :preview-label="t('catalog.torrents.detail.comments.preview')"
      :preview-empty="t('catalog.torrents.detail.comments.previewEmpty')"
      @submit="emit('submit')"
    >
      <template #actions>
        <AppPermissionButton
          :permission="Permission.CatalogCommentCreate"
          type="submit"
          color="primary"
          size="sm"
          class="h-8 justify-center px-3.5"
          icon="i-lucide-send"
          :tooltip="t('catalog.torrents.detail.comments.submit')"
          :loading="submitPending"
          :disabled="!canCreate || contentValue.trim().length < 3"
        >
          {{ t('catalog.torrents.detail.comments.submit') }}
        </AppPermissionButton>
      </template>
    </RichTextComposer>
  </section>
</template>

<script setup lang="ts">
import type { CommentItem } from '~/composables/useCatalogTorrents'

type EditorMode = 'write' | 'preview'

const props = withDefaults(defineProps<{
  content: string
  editorMode: EditorMode
  comments: CommentItem[]
  total: number
  page: number
  pageSize: number
  activeReportId: number
  reportReason: string
  submitReward: (comment: CommentItem, amount: number) => Promise<void>
  sectionId?: string
  composerId?: string
  canCreate?: boolean
  submitPending?: boolean
  pending?: boolean
  error?: string
  likePendingId?: number
  reportPending?: boolean
}>(), {
  sectionId: 'catalog-comments',
  composerId: 'catalog-comment-composer',
  canCreate: true,
  submitPending: false,
  pending: false,
  error: '',
  likePendingId: 0,
  reportPending: false
})

const emit = defineEmits<{
  submit: []
  pageChange: [page: number]
  toggleLike: [comment: CommentItem]
  rewardSuccess: [comment: CommentItem]
  report: [commentId: number]
  'update:content': [content: string]
  'update:editorMode': [mode: EditorMode]
  'update:activeReportId': [commentId: number]
  'update:reportReason': [reason: string]
}>()

const { t, locale } = useI18n()
const commentComposer = ref<{ focus: (options?: FocusOptions) => void } | null>(null)
const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))

const contentValue = computed({
  get: () => props.content,
  set: value => emit('update:content', value)
})

const editorModeValue = computed({
  get: () => props.editorMode,
  set: value => emit('update:editorMode', value)
})

const activeReportIdValue = computed({
  get: () => props.activeReportId,
  set: value => emit('update:activeReportId', value)
})

const reportReasonValue = computed({
  get: () => props.reportReason,
  set: value => emit('update:reportReason', value)
})

function insertQuote(quote: string) {
  if (!props.canCreate) return
  contentValue.value = contentValue.value.trim() ? `${contentValue.value.trim()}\n\n${quote}` : quote
  focusComposer()
}

function focusComposer() {
  if (!props.canCreate) return
  editorModeValue.value = 'write'
  void nextTick(() => {
    document.getElementById(props.composerId)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    commentComposer.value?.focus({ preventScroll: true })
  })
}
</script>

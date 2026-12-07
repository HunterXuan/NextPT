import type { Ref } from 'vue'
import { ApiError } from '~/composables/useApi'
import { useForum, type ForumNodeCategory, type ForumTopicDetail } from '~/composables/useForum'

export type ForumTopicEditorMode = 'write' | 'preview'

interface TopicEditSnapshot {
  nodeId: string
  subject: string
  content: string
}

interface UseForumTopicEditOptions {
  topic: Ref<ForumTopicDetail | null>
  topicActionPending: Ref<string>
  onBeforeOpen?: () => void
  onUpdated?: () => Promise<void> | void
  onError?: (error: unknown) => void
}

const TOPIC_EDIT_WINDOW_MS = 5 * 60 * 1000

export function useForumTopicEdit(options: UseForumTopicEditOptions) {
  const { t } = useI18n()
  const toast = useToast()
  const forum = useForum()
  const { user } = useAuth()

  const topicEditOpen = ref(false)
  const currentTimeMs = ref(Date.now())
  const editCategories = ref<ForumNodeCategory[]>([])
  const editNodesPending = ref(false)
  const editNodesError = ref('')
  const editSelectedCategoryId = ref(0)
  const editForm = reactive({
    nodeId: '0',
    subject: '',
    content: ''
  })
  const editInitialForm = ref<TopicEditSnapshot | null>(null)
  const topicEditEditorMode = ref<ForumTopicEditorMode>('write')

  let countdownTimer: ReturnType<typeof setInterval> | null = null
  let isActive = true

  const isTopicAuthor = computed(() => {
    const currentUserId = user.value?.user.id
    return Boolean(options.topic.value && currentUserId && options.topic.value.author?.id === currentUserId)
  })

  const topicEditExpiresAtMs = computed(() => {
    const createdAt = Date.parse(options.topic.value?.createdAt || '')
    return Number.isFinite(createdAt) ? createdAt + TOPIC_EDIT_WINDOW_MS : 0
  })

  const topicEditRemainingMs = computed(() => {
    if (!topicEditExpiresAtMs.value) return 0
    return Math.max(0, topicEditExpiresAtMs.value - currentTimeMs.value)
  })

  const topicEditRemainingSeconds = computed(() => Math.ceil(topicEditRemainingMs.value / 1000))
  const isTopicEditExpired = computed(() => Boolean(topicEditOpen.value && topicEditRemainingMs.value <= 0))
  const topicEditStatusColor = computed<'warning' | 'error'>(() => (
    isTopicEditExpired.value || topicEditRemainingSeconds.value <= 60 ? 'error' : 'warning'
  ))

  const topicEditStatusText = computed(() => {
    if (isTopicEditExpired.value) return t('forum.detail.edit.expired')
    return t('forum.detail.edit.remaining', { time: formatTopicEditRemaining(topicEditRemainingSeconds.value) })
  })

  const canEditTopic = computed(() => {
    if (!options.topic.value || options.topic.value.isLocked || !isTopicAuthor.value) return false
    const createdAt = Date.parse(options.topic.value.createdAt || '')
    return Number.isFinite(createdAt) && currentTimeMs.value - createdAt <= TOPIC_EDIT_WINDOW_MS
  })

  const isTopicEditDirty = computed(() => {
    const initial = editInitialForm.value
    if (!initial) return false
    return editForm.nodeId !== initial.nodeId
      || editForm.subject.trim() !== initial.subject
      || editForm.content.trim() !== initial.content
  })

  const canSubmitTopicEdit = computed(() => {
    return Boolean(
      options.topic.value
      && isTopicEditDirty.value
      && !isTopicEditExpired.value
      && Number(editForm.nodeId) > 0
      && editForm.subject.trim().length >= 2
      && editForm.content.trim().length >= 2
      && options.topicActionPending.value !== 'update'
    )
  })

  const topicEditSubmitDisabledReason = computed(() => {
    if (options.topicActionPending.value === 'update') return ''
    if (isTopicEditExpired.value) return t('forum.detail.edit.errors.expired')
    if (Number(editForm.nodeId) <= 0) return t('forum.detail.edit.errors.nodeRequired')
    if (editForm.subject.trim().length < 2) return t('forum.detail.edit.errors.subjectTooShort')
    if (editForm.content.trim().length < 2) return t('forum.detail.edit.errors.contentTooShort')
    if (!isTopicEditDirty.value) return t('forum.detail.edit.errors.noChanges')
    return ''
  })

  const shouldTrackCountdown = computed(() => {
    if (!isActive || !options.topic.value || options.topic.value.isLocked || !isTopicAuthor.value) return false
    return topicEditExpiresAtMs.value > currentTimeMs.value
  })

  function formatTopicEditRemaining(seconds: number) {
    const safeSeconds = Math.max(0, seconds)
    const minutes = Math.floor(safeSeconds / 60)
    const restSeconds = safeSeconds % 60
    return `${minutes}:${String(restSeconds).padStart(2, '0')}`
  }

  function shouldWarnTopicEditLeave() {
    return Boolean(topicEditOpen.value && isTopicEditDirty.value)
  }

  function handleBeforeUnload(event: BeforeUnloadEvent) {
    if (!shouldWarnTopicEditLeave()) return
    event.preventDefault()
    event.returnValue = ''
  }

  function stopCountdown() {
    if (countdownTimer) {
      clearInterval(countdownTimer)
      countdownTimer = null
    }
  }

  function syncCountdownTimer() {
    if (!import.meta.client) return
    if (!shouldTrackCountdown.value) {
      stopCountdown()
      return
    }
    if (countdownTimer) return
    countdownTimer = setInterval(() => {
      currentTimeMs.value = Date.now()
      if (topicEditExpiresAtMs.value <= currentTimeMs.value) {
        stopCountdown()
      }
    }, 1000)
  }

  function activate() {
    isActive = true
    currentTimeMs.value = Date.now()
    if (import.meta.client) {
      window.addEventListener('beforeunload', handleBeforeUnload)
    }
    syncCountdownTimer()
  }

  function deactivate() {
    isActive = false
    stopCountdown()
    if (import.meta.client) {
      window.removeEventListener('beforeunload', handleBeforeUnload)
    }
  }

  watch(
    [() => options.topic.value?.id, () => options.topic.value?.createdAt, () => options.topic.value?.isLocked, isTopicAuthor],
    () => {
      currentTimeMs.value = Date.now()
      syncCountdownTimer()
    }
  )

  onMounted(activate)
  onActivated(activate)
  onDeactivated(deactivate)
  onBeforeUnmount(deactivate)

  onBeforeRouteLeave(() => {
    if (!shouldWarnTopicEditLeave()) return true
    return window.confirm(t('forum.detail.edit.leaveConfirm'))
  })

  function resolveEditNodeSelection() {
    const flatItems = editCategories.value.flatMap((category) => category.nodes.map((node) => ({ category, node })))
    const matched = flatItems.find((item) => item.node.id === Number(editForm.nodeId))
    if (matched) {
      editSelectedCategoryId.value = matched.category.id
      return
    }

    const firstCategory = editCategories.value[0]
    editSelectedCategoryId.value = firstCategory?.id || 0
    editForm.nodeId = String(firstCategory?.nodes[0]?.id || 0)
  }

  async function loadEditNodes() {
    editNodesPending.value = true
    editNodesError.value = ''
    try {
      const data = await forum.listNodes({ scope: 'create' })
      editCategories.value = (data.list || []).filter((category) => category.nodes.length > 0)
      resolveEditNodeSelection()
    } catch (error) {
      editCategories.value = []
      editSelectedCategoryId.value = 0
      editForm.nodeId = '0'
      editNodesError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
    } finally {
      editNodesPending.value = false
    }
  }

  async function openTopicEdit() {
    currentTimeMs.value = Date.now()
    if (!options.topic.value || !canEditTopic.value) return

    options.onBeforeOpen?.()
    const snapshot: TopicEditSnapshot = {
      nodeId: String(options.topic.value.nodeId),
      subject: options.topic.value.subject.trim(),
      content: options.topic.value.content.trim()
    }
    editForm.nodeId = snapshot.nodeId
    editForm.subject = snapshot.subject
    editForm.content = snapshot.content
    editInitialForm.value = snapshot
    topicEditEditorMode.value = 'write'
    topicEditOpen.value = true
    syncCountdownTimer()
    await loadEditNodes()
  }

  function closeTopicEdit() {
    topicEditOpen.value = false
    editNodesError.value = ''
    editInitialForm.value = null
    topicEditEditorMode.value = 'write'
  }

  async function handleUpdateTopic() {
    if (!options.topic.value || !canSubmitTopicEdit.value) return

    options.topicActionPending.value = 'update'
    try {
      await forum.updateTopic(options.topic.value.id, {
        nodeId: Number(editForm.nodeId),
        subject: editForm.subject.trim(),
        content: editForm.content.trim()
      })
      toast.add({ title: t('forum.detail.edit.success'), color: 'success', icon: 'i-lucide-check-circle' })
      closeTopicEdit()
      await options.onUpdated?.()
    } catch (error) {
      options.onError?.(error)
    } finally {
      options.topicActionPending.value = ''
    }
  }

  return {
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
    loadEditNodes,
    handleUpdateTopic
  }
}

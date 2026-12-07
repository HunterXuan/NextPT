import type { Ref } from 'vue'
import { ApiError } from '~/composables/useApi'
import type { AdminForumCategory, AdminForumNode } from '~/composables/useAdmin'
import type { ForumTopicDetail } from '~/composables/useForum'

interface UseForumTopicModerationOptions {
  topic: Ref<ForumTopicDetail | null>
  onUpdated?: () => Promise<void> | void
}

export function useForumTopicModeration(options: UseForumTopicModerationOptions) {
  const { t } = useI18n()
  const localePath = useLocalePath()
  const toast = useToast()
  const adminApi = useAdmin()
  const { hasPermission } = useAuth()

  const adminActionPending = ref('')
  const adminNodesPending = ref(false)
  const adminError = ref('')
  const adminNodes = ref<AdminForumNode[]>([])
  const adminCategories = ref<AdminForumCategory[]>([])
  const moveNodeId = ref(0)

  const canManageForumTopic = computed(() => hasPermission(Permission.AdminForumTopicManage))

  watch(
    () => options.topic.value?.nodeId,
    (nodeId) => {
      if (nodeId) moveNodeId.value = nodeId
    },
    { immediate: true }
  )

  async function loadAdminNodes() {
    if (!canManageForumTopic.value) return
    adminNodesPending.value = true
    try {
      const [nodesData, categoriesData] = await Promise.all([
        adminApi.listForumNodes(),
        adminApi.listForumCategories()
      ])
      adminNodes.value = nodesData.nodes || []
      adminCategories.value = categoriesData.categories || []
    } catch {
      adminNodes.value = []
      adminCategories.value = []
    } finally {
      adminNodesPending.value = false
    }
  }

  watch(canManageForumTopic, (canManage) => {
    if (canManage && adminNodes.value.length === 0 && !adminNodesPending.value) {
      void loadAdminNodes()
    }
  })

  onMounted(() => {
    if (canManageForumTopic.value) {
      void loadAdminNodes()
    }
  })

  async function handleAdminTopicAction(action: 'lock' | 'unlock' | 'pin' | 'unpin') {
    if (!canManageForumTopic.value || !options.topic.value) return
    adminActionPending.value = action === 'lock' || action === 'unlock' ? 'lock' : 'pin'
    adminError.value = ''
    try {
      if (action === 'lock') await adminApi.lockForumTopic(options.topic.value.id)
      if (action === 'unlock') await adminApi.unlockForumTopic(options.topic.value.id)
      if (action === 'pin') await adminApi.pinForumTopic(options.topic.value.id)
      if (action === 'unpin') await adminApi.unpinForumTopic(options.topic.value.id)
      toast.add({ title: t('forum.detail.admin.saved'), color: 'success', icon: 'i-lucide-check-circle' })
      await options.onUpdated?.()
    } catch (error) {
      adminError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
    } finally {
      adminActionPending.value = ''
    }
  }

  async function handleMoveTopic() {
    if (!canManageForumTopic.value || !options.topic.value || !moveNodeId.value || moveNodeId.value === options.topic.value.nodeId) return
    adminActionPending.value = 'move'
    adminError.value = ''
    try {
      await adminApi.moveForumTopic(options.topic.value.id, moveNodeId.value)
      toast.add({ title: t('forum.detail.admin.saved'), color: 'success', icon: 'i-lucide-check-circle' })
      await options.onUpdated?.()
    } catch (error) {
      adminError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
    } finally {
      adminActionPending.value = ''
    }
  }

  async function handleAdminDeleteTopic() {
    if (!canManageForumTopic.value || !options.topic.value) return
    adminActionPending.value = 'delete'
    adminError.value = ''
    try {
      await adminApi.deleteForumTopic(options.topic.value.id)
      toast.add({ title: t('forum.detail.admin.deleted'), color: 'success', icon: 'i-lucide-check-circle' })
      await navigateTo(localePath('/forum'))
    } catch (error) {
      adminError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
    } finally {
      adminActionPending.value = ''
    }
  }

  return {
    canManageForumTopic,
    adminNodes,
    adminCategories,
    adminNodesPending,
    adminActionPending,
    adminError,
    moveNodeId,
    loadAdminNodes,
    handleAdminTopicAction,
    handleMoveTopic,
    handleAdminDeleteTopic
  }
}

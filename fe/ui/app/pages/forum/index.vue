<template>
  <div class="min-h-[calc(100vh-4rem)] py-5">
    <div class="w-full px-3 sm:px-4 lg:px-6">
      <div v-if="nodesPending" class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_300px] lg:items-start">
        <div class="min-w-0 space-y-3">
          <div class="app-card h-24 animate-pulse" />
          <div class="app-card h-96 animate-pulse" />
        </div>
        <div class="space-y-3">
          <div class="app-card h-28 animate-pulse" />
          <div class="app-card h-36 animate-pulse" />
        </div>
      </div>

      <div v-else-if="nodesError" class="app-card flex flex-col items-center justify-center px-4 py-16 text-center">
        <UIcon name="i-lucide-circle-alert" class="size-9 text-red-500" />
        <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ nodesError }}</p>
        <UButton class="mt-4" color="neutral" variant="outline" size="sm" icon="i-lucide-refresh-cw" @click="() => { void loadForumHome() }">
          {{ $t('common.retry') }}
        </UButton>
      </div>

      <div v-else-if="categories.length === 0" class="app-card flex flex-col items-center justify-center px-4 py-16 text-center">
        <UIcon name="i-lucide-inbox" class="size-9 text-neutral-400" />
        <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ $t('forum.empty.title') }}</p>
        <p class="mt-1 max-w-md text-sm text-neutral-500 dark:text-neutral-400">{{ $t('forum.empty.description') }}</p>
      </div>

      <div v-else class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_300px] lg:items-start">
        <main class="min-w-0 space-y-3">
          <section class="app-card px-3.5 py-3">
            <div class="flex items-center justify-between gap-2">
              <div class="-mx-1 flex min-w-0 flex-1 items-center gap-1.5 overflow-x-auto px-1 py-0.5">
                <button
                  v-for="category in categories"
                  :key="category.id"
                  type="button"
                  class="inline-flex h-8 shrink-0 items-center rounded-lg px-3 text-sm font-medium transition-colors"
                  :class="selectedCategoryId === category.id
                    ? 'app-selected ring-1 ring-primary/20'
                    : 'text-neutral-500 hover:bg-neutral-100/70 hover:text-neutral-950 dark:text-neutral-400 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
                  @click="selectCategory(category)"
                >
                  {{ categoryDisplayName(category) }}
                </button>
              </div>
              <div class="flex shrink-0 items-center gap-1.5 lg:hidden">
                <AppPermissionButton
                  :permission="Permission.ForumTopicCreate"
                  color="primary"
                  size="xs"
                  icon="i-lucide-square-pen"
                  :to="createTopicPath"
                  :tooltip="$t('forum.actions.createTopic')"
                >
                  {{ $t('forum.actions.createTopic') }}
                </AppPermissionButton>
              </div>
            </div>

            <div v-if="selectedCategoryNodes.length > 0" class="mt-2.5 flex items-center gap-2 border-t border-neutral-100 pt-2.5 dark:border-neutral-800">
              <div class="-mx-1 flex min-w-0 flex-1 items-center gap-1.5 overflow-x-auto px-1 py-0.5">
                <button
                  v-for="node in selectedCategoryNodes"
                  :key="node.id"
                  type="button"
                  class="inline-flex h-7 shrink-0 items-center rounded-full px-3 text-xs font-medium transition-colors"
                  :class="selectedNodeSlug === node.slug
                    ? 'app-selected ring-1 ring-primary/20'
                    : 'text-neutral-500 hover:bg-neutral-100/70 hover:text-neutral-950 dark:text-neutral-400 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
                  @click="selectNode(node)"
                >
                  {{ nodeDisplayName(node) }}
                </button>
              </div>
            </div>
            <div v-else class="mt-2 flex items-center gap-2 border-t border-neutral-100 pt-3 text-sm text-neutral-500 dark:border-neutral-800 dark:text-neutral-400">
              <UIcon name="i-lucide-circle-slash" class="size-4" />
              <span>{{ $t('forum.empty.nodes') }}</span>
            </div>
          </section>

          <SiteAdvertisement placement="forum_list" />

          <ForumTopicList
            v-if="selectedNodeSlug"
            :topics="topics"
            :pending="topicsPending"
            :error-message="topicsError"
            show-retry
            :empty-title="$t('forum.topicList.empty.title')"
            :empty-description="$t('forum.topicList.empty.description')"
            :empty-action-label="$t('forum.actions.createTopic')"
            :empty-action-to="createTopicPath"
            :empty-action-disabled="!canCreateTopic"
            :empty-action-disabled-text="$t('common.noPermission')"
            @retry="loadTopics"
          >
            <template v-if="!topicsError && total > 0" #footer>
              <AppPager
                :page="page"
                :total="total"
                :page-size="Number(selectedSize)"
                :page-size-options="pageSizes"
                :disabled="topicsPending"
                @page-change="goToPage"
                @page-size-change="handlePageSizeChange"
              />
            </template>
          </ForumTopicList>
        </main>

        <aside class="app-sticky-offset space-y-3 lg:sticky">
          <section class="app-card space-y-2 p-3.5">
            <AppPermissionButton
              :permission="Permission.ForumTopicCreate"
              color="primary"
              size="sm"
              icon="i-lucide-square-pen"
              block
              :to="createTopicPath"
              :tooltip="$t('forum.actions.createTopic')"
            >
              {{ $t('forum.actions.createTopic') }}
            </AppPermissionButton>
            <UButton
              color="neutral"
              variant="outline"
              size="sm"
              icon="i-lucide-bookmark"
              block
              :to="localePath('/forum/bookmarks')"
            >
              {{ $t('forum.sidebar.bookmarks') }}
            </UButton>
          </section>

          <section v-if="selectedNode" class="app-card p-3.5">
            <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('forum.sidebar.currentNode') }}</h2>
            <p class="mt-1 truncate text-sm text-neutral-500 dark:text-neutral-400" :title="nodeDisplayName(selectedNode)">
              {{ nodeDisplayName(selectedNode) }}
            </p>
            <dl class="mt-3 grid grid-cols-2 gap-2">
              <div class="rounded-lg border border-neutral-200/80 bg-neutral-50/70 px-3 py-2 dark:border-neutral-800/80 dark:bg-neutral-950/50">
                <dt class="text-xs text-neutral-500 dark:text-neutral-400">{{ $t('forum.fields.topics') }}</dt>
                <dd class="mt-1 text-base font-semibold tabular-nums text-neutral-950 dark:text-white">{{ numberFormatter.format(selectedNode.topicCount) }}</dd>
              </div>
              <div class="rounded-lg border border-neutral-200/80 bg-neutral-50/70 px-3 py-2 dark:border-neutral-800/80 dark:bg-neutral-950/50">
                <dt class="text-xs text-neutral-500 dark:text-neutral-400">{{ $t('forum.fields.replies') }}</dt>
                <dd class="mt-1 text-base font-semibold tabular-nums text-neutral-950 dark:text-white">{{ numberFormatter.format(selectedNode.replyCount) }}</dd>
              </div>
            </dl>
          </section>

          <section class="app-card p-3.5">
            <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('forum.sidebar.siteStats') }}</h2>
            <dl class="mt-3 space-y-2 text-sm">
              <div class="flex items-center justify-between gap-3">
                <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('forum.summary.nodes') }}</dt>
                <dd class="font-medium tabular-nums text-neutral-950 dark:text-white">{{ numberFormatter.format(forumStats.nodes) }}</dd>
              </div>
              <div class="flex items-center justify-between gap-3">
                <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('forum.summary.topics') }}</dt>
                <dd class="font-medium tabular-nums text-neutral-950 dark:text-white">{{ numberFormatter.format(forumStats.topics) }}</dd>
              </div>
              <div class="flex items-center justify-between gap-3">
                <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('forum.fields.replies') }}</dt>
                <dd class="font-medium tabular-nums text-neutral-950 dark:text-white">{{ numberFormatter.format(forumStats.replies) }}</dd>
              </div>
            </dl>
          </section>

          <section v-if="quickNodes.length > 0" class="app-card p-3.5">
            <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('forum.sidebar.quickNodes') }}</h2>
            <div class="mt-3 flex flex-wrap gap-1.5">
              <button
                v-for="node in quickNodes"
                :key="node.id"
                type="button"
                class="rounded-full border px-2.5 py-1 text-xs font-medium transition-colors"
                :class="selectedNodeSlug === node.slug
                  ? 'app-selected border-primary/25'
                  : 'border-neutral-200/80 bg-neutral-50/70 text-neutral-600 hover:border-primary/25 hover:bg-primary/5 hover:text-primary dark:border-neutral-800 dark:bg-neutral-950/60 dark:text-neutral-300'"
                @click="selectNode(node)"
              >
                {{ nodeDisplayName(node) }}
              </button>
            </div>
          </section>
        </aside>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import { useForum, type ForumNode, type ForumNodeCategory, type ForumTopicListItem } from '~/composables/useForum'
import { localizeI18nName } from '~/utils/format'

definePageMeta({
  middleware: 'auth'
})

interface ForumHomeSelection {
  categoryId: number
  nodeSlug: string
}

interface ForumNodeWithCategory {
  category: ForumNodeCategory
  node: ForumNode
}

const forumHomeSelectionStorageKey = 'nextpt:forum:home-selection'

const { t, locale } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const router = useRouter()
const forum = useForum()
const { hasPermission } = useAuth()

const categories = ref<ForumNodeCategory[]>([])
const topics = ref<ForumTopicListItem[]>([])
const total = ref(0)
const nodesPending = ref(true)
const topicsPending = ref(false)
const nodesError = ref('')
const topicsError = ref('')
const selectedCategoryId = ref(0)
const selectedNodeSlug = ref('')
const pageSizes = [20, 50, 100]

const page = ref(readPositiveIntQuery('page', 1))
const selectedSize = ref(String(readPageSizeQuery()))

const selectedCategory = computed(() => {
  return categories.value.find((category) => category.id === selectedCategoryId.value) || categories.value[0] || null
})
const selectedCategoryNodes = computed(() => selectedCategory.value?.nodes || [])
const selectedNode = computed(() => {
  return selectedCategoryNodes.value.find((node) => node.slug === selectedNodeSlug.value) || selectedCategoryNodes.value[0] || null
})
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / Number(selectedSize.value || 20))))
const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const flatNodeItems = computed<ForumNodeWithCategory[]>(() => {
  return categories.value.flatMap((category) => category.nodes.map((node) => ({ category, node })))
})
const forumStats = computed(() => {
  return flatNodeItems.value.reduce((stats, item) => {
    stats.nodes += 1
    stats.topics += Number(item.node.topicCount || 0)
    stats.replies += Number(item.node.replyCount || 0)
    return stats
  }, { nodes: 0, topics: 0, replies: 0 })
})
const quickNodes = computed(() => {
  return [...selectedCategoryNodes.value]
    .sort((left, right) => {
      const rightScore = Number(right.topicCount || 0) * 3 + Number(right.replyCount || 0)
      const leftScore = Number(left.topicCount || 0) * 3 + Number(left.replyCount || 0)
      return rightScore - leftScore
    })
    .slice(0, 8)
})
const createTopicPath = computed(() => {
  if (!selectedNode.value?.id) return localePath('/forum/topics/create')
  return localePath(`/forum/topics/create?nodeId=${selectedNode.value.id}`)
})
const canCreateTopic = computed(() => hasPermission(Permission.ForumTopicCreate))

useHead(() => ({
  title: t('forum.metaTitle')
}))

onMounted(loadForumHome)

function readFirstQueryValue(key: string) {
  const value = route.query[key]
  return Array.isArray(value) ? value[0] : value
}

function readStringQuery(key: string) {
  return String(readFirstQueryValue(key) || '').trim()
}

function readPositiveIntQuery(key: string, fallback: number) {
  const parsed = Number(readFirstQueryValue(key))
  return Number.isInteger(parsed) && parsed > 0 ? parsed : fallback
}

function readPageSizeQuery() {
  const parsed = readPositiveIntQuery('size', 20)
  return [20, 50, 100].includes(parsed) ? parsed : 20
}

async function loadForumHome() {
  nodesPending.value = true
  nodesError.value = ''

  try {
    const data = await forum.listNodes()
    categories.value = data.list || []
    resolveSelectionFromQuery()
  } catch (error) {
    categories.value = []
    topics.value = []
    total.value = 0
    selectedCategoryId.value = 0
    selectedNodeSlug.value = ''
    nodesError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    nodesPending.value = false
  }

  if (selectedNodeSlug.value) {
    await loadTopics()
  }
}

function resolveSelectionFromQuery() {
  const queryNodeSlug = readStringQuery('node')
  const queryCategoryId = readPositiveIntQuery('category', 0)
  const hasQuerySelection = Boolean(queryNodeSlug || queryCategoryId)
  const rememberedSelection = hasQuerySelection ? null : readRememberedSelection()
  const flatNodes = categories.value.flatMap((category) => category.nodes.map((node) => ({ category, node })))
  const matchedNode = flatNodes.find((item) => item.node.slug === queryNodeSlug)

  if (matchedNode) {
    selectedCategoryId.value = matchedNode.category.id
    selectedNodeSlug.value = matchedNode.node.slug
    return
  }

  const matchedCategory = categories.value.find((category) => category.id === queryCategoryId && category.nodes.length > 0)
  const rememberedNode = rememberedSelection?.nodeSlug
    ? flatNodes.find((item) => item.node.slug === rememberedSelection.nodeSlug)
    : null
  if (rememberedNode) {
    selectedCategoryId.value = rememberedNode.category.id
    selectedNodeSlug.value = rememberedNode.node.slug
    return
  }

  const rememberedCategory = rememberedSelection?.categoryId
    ? categories.value.find((category) => category.id === rememberedSelection.categoryId && category.nodes.length > 0)
    : null
  const firstCategoryWithNodes = categories.value.find((category) => category.nodes.length > 0)
  const nextCategory = matchedCategory || rememberedCategory || firstCategoryWithNodes || categories.value[0]
  selectedCategoryId.value = nextCategory?.id || 0
  selectedNodeSlug.value = nextCategory?.nodes[0]?.slug || ''
}

function readRememberedSelection(): ForumHomeSelection | null {
  if (!import.meta.client) return null

  try {
    const rawValue = localStorage.getItem(forumHomeSelectionStorageKey)
    if (!rawValue) return null

    const parsed = JSON.parse(rawValue) as Partial<ForumHomeSelection>
    const categoryId = Number(parsed.categoryId || 0)
    const nodeSlug = typeof parsed.nodeSlug === 'string' ? parsed.nodeSlug : ''
    if (!categoryId && !nodeSlug) return null

    return { categoryId, nodeSlug }
  } catch {
    return null
  }
}

function rememberSelection() {
  if (!import.meta.client || !selectedCategoryId.value || !selectedNodeSlug.value) return

  try {
    localStorage.setItem(forumHomeSelectionStorageKey, JSON.stringify({
      categoryId: selectedCategoryId.value,
      nodeSlug: selectedNodeSlug.value
    }))
  } catch {
    // Ignore storage failures, browsing should continue normally.
  }
}

let topicsLoadSeq = 0

async function loadTopics() {
  if (!selectedNodeSlug.value) {
    topics.value = []
    total.value = 0
    return
  }

  const seq = ++topicsLoadSeq
  topicsPending.value = true
  topicsError.value = ''
  rememberSelection()
  syncQuery()

  try {
    const data = await forum.listTopics(selectedNodeSlug.value, {
      page: page.value,
      size: Number(selectedSize.value)
    })
    if (seq !== topicsLoadSeq) return
    topics.value = data.list || []
    total.value = data.total || 0

    if (page.value > totalPages.value) {
      page.value = totalPages.value
      await loadTopics()
    }
  } catch (error) {
    if (seq !== topicsLoadSeq) return
    topics.value = []
    total.value = 0
    topicsError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    if (seq === topicsLoadSeq) topicsPending.value = false
  }
}

function selectCategory(category: ForumNodeCategory) {
  if (selectedCategoryId.value === category.id) return

  selectedCategoryId.value = category.id
  selectedNodeSlug.value = category.nodes[0]?.slug || ''
  page.value = 1
  loadTopics()
}

function selectNode(node: ForumNode) {
  if (selectedNodeSlug.value === node.slug) return

  selectedNodeSlug.value = node.slug
  page.value = 1
  loadTopics()
}

function handlePageSizeChange(nextSize: number) {
  selectedSize.value = String(nextSize)
  page.value = 1
  void loadTopics()
  if (import.meta.client) window.scrollTo({ top: 0, behavior: 'smooth' })
}

function goToPage(nextPage: number) {
  page.value = Math.min(Math.max(1, nextPage), totalPages.value)
  void loadTopics()
  if (import.meta.client) window.scrollTo({ top: 0, behavior: 'smooth' })
}

function syncQuery() {
  router.replace({
    query: {
      category: selectedCategoryId.value > 0 ? String(selectedCategoryId.value) : undefined,
      node: selectedNodeSlug.value || undefined,
      page: page.value > 1 ? String(page.value) : undefined,
      size: selectedSize.value !== '20' ? selectedSize.value : undefined
    }
  })
}

function categoryDisplayName(category: ForumNodeCategory) {
  return localizeI18nName(category.nameI18n, locale.value, t('forum.fallback.category'))
}

function nodeDisplayName(node: ForumNode) {
  return localizeI18nName(node.nameI18n, locale.value, t('forum.fallback.node'))
}

</script>

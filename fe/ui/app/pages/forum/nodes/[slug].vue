<template>
  <div class="py-5">
    <div class="w-full space-y-4 px-3 sm:px-4 lg:px-6">
      <section class="app-banner flex flex-col gap-3 px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between sm:px-5">
        <div class="min-w-0">
          <NuxtLink :to="localePath('/forum')" class="inline-flex items-center gap-1 text-xs font-medium text-neutral-500 transition-colors hover:text-primary dark:text-neutral-400 dark:hover:text-primary">
            <UIcon name="i-lucide-arrow-left" class="size-3.5" />
            <span>{{ $t('forum.topicList.back') }}</span>
          </NuxtLink>
          <h1 class="mt-1 break-words text-lg font-semibold text-neutral-950 dark:text-white">
            {{ node ? nodeDisplayName(node) : $t('forum.fallback.node') }}
          </h1>
          <p v-if="node && nodeDisplayDesc(node)" class="mt-1 max-w-3xl break-words text-xs leading-5 text-neutral-500 dark:text-neutral-400">
            {{ nodeDisplayDesc(node) }}
          </p>
        </div>

        <div class="flex shrink-0 flex-wrap items-center gap-2 lg:hidden">
          <AppPermissionButton
            :permission="Permission.ForumTopicCreate"
            color="primary"
            size="sm"
            icon="i-lucide-square-pen"
            :to="createTopicPath"
            :tooltip="$t('forum.actions.createTopic')"
          >
            {{ $t('forum.actions.createTopic') }}
          </AppPermissionButton>
        </div>
      </section>

      <div class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_300px] lg:items-start">
        <main class="min-w-0 space-y-4">
          <ForumTopicList
            :topics="topics"
            :pending="pending"
            :error-message="errorMessage"
            show-retry
            :empty-title="$t('forum.topicList.empty.title')"
            :empty-description="$t('forum.topicList.empty.description')"
            :empty-action-label="$t('forum.actions.createTopic')"
            :empty-action-to="createTopicPath"
            :empty-action-disabled="!canCreateTopic"
            :empty-action-disabled-text="$t('common.noPermission')"
            @retry="loadTopics"
          >
            <template v-if="!errorMessage && total > 0" #footer>
              <AppPager
                :page="page"
                :total="total"
                :page-size="Number(selectedSize)"
                :page-size-options="pageSizes"
                :disabled="pending"
                @page-change="goToPage"
                @page-size-change="handlePageSizeChange"
              />
            </template>
          </ForumTopicList>
        </main>

        <aside class="app-sticky-offset space-y-3 lg:sticky">
          <section class="app-card p-3.5">
            <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('forum.sidebar.title') }}</h2>
            <div class="mt-3 grid gap-2">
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
              <UButton color="neutral" variant="outline" size="sm" icon="i-lucide-bookmark" block :to="localePath('/forum/bookmarks')">
                {{ $t('forum.sidebar.bookmarks') }}
              </UButton>
            </div>
          </section>

          <section v-if="node" class="app-card p-3.5">
            <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('forum.topicList.nodeStats') }}</h2>
            <dl class="mt-3 space-y-2.5 text-sm">
              <div class="flex items-center justify-between gap-3">
                <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('forum.fields.topics') }}</dt>
                <dd class="font-medium tabular-nums text-neutral-950 dark:text-white">{{ numberFormatter.format(node.topicCount) }}</dd>
              </div>
              <div class="flex items-center justify-between gap-3">
                <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('forum.fields.replies') }}</dt>
                <dd class="font-medium tabular-nums text-neutral-950 dark:text-white">{{ numberFormatter.format(node.replyCount) }}</dd>
              </div>
            </dl>
          </section>
        </aside>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import { useForum, type ForumNode, type ForumTopicListItem } from '~/composables/useForum'
import { localizeI18nName } from '~/utils/format'

definePageMeta({
  middleware: 'auth'
})

const { t, locale } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const router = useRouter()
const forum = useForum()
const { hasPermission } = useAuth()

const slug = computed(() => String(route.params.slug || ''))
const node = ref<ForumNode | null>(null)
const topics = ref<ForumTopicListItem[]>([])
const total = ref(0)
const pending = ref(true)
const errorMessage = ref('')
const pageSizes = [20, 50, 100]
let loadSeq = 0

const page = ref(readPositiveIntQuery('page', 1))
const selectedSize = ref(String(readPageSizeQuery()))

const canCreateTopic = computed(() => hasPermission(Permission.ForumTopicCreate))
const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / Number(selectedSize.value || 20))))
const createTopicPath = computed(() => {
  if (!node.value?.id) return localePath('/forum/topics/create')
  return localePath(`/forum/topics/create?nodeId=${node.value.id}`)
})

useHead(() => ({
  title: node.value ? nodeDisplayName(node.value) : t('forum.metaTitle')
}))

onMounted(() => {
  void loadTopics()
})

watch(slug, (nextSlug, prevSlug) => {
  if (!nextSlug || nextSlug === prevSlug) return
  page.value = 1
  void loadTopics()
})

function readFirstQueryValue(key: string) {
  const value = route.query[key]
  return Array.isArray(value) ? value[0] : value
}

function readPositiveIntQuery(key: string, fallback: number) {
  const parsed = Number(readFirstQueryValue(key))
  return Number.isInteger(parsed) && parsed > 0 ? parsed : fallback
}

function readPageSizeQuery() {
  const parsed = readPositiveIntQuery('size', 20)
  return [20, 50, 100].includes(parsed) ? parsed : 20
}

async function loadTopics() {
  if (!slug.value) return

  const seq = ++loadSeq
  pending.value = true
  errorMessage.value = ''
  syncQuery()

  try {
    const data = await forum.listTopics(slug.value, {
      page: page.value,
      size: Number(selectedSize.value)
    })
    if (seq !== loadSeq) return
    node.value = data.node
    topics.value = data.list || []
    total.value = data.total || 0

    if (page.value > totalPages.value) {
      page.value = totalPages.value
      await loadTopics()
    }
  } catch (error) {
    if (seq !== loadSeq) return
    topics.value = []
    total.value = 0
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    if (seq === loadSeq) pending.value = false
  }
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
      ...route.query,
      page: page.value > 1 ? String(page.value) : undefined,
      size: selectedSize.value !== '20' ? selectedSize.value : undefined
    }
  })
}

function nodeDisplayName(item: ForumNode) {
  return localizeI18nName(item.nameI18n, locale.value, item.slug || `#${item.id}`)
}

function nodeDisplayDesc(item: ForumNode) {
  return localizeI18nName(item.descI18n, locale.value, '')
}
</script>

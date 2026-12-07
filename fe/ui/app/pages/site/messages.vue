<template>
  <div class="py-5">
    <div class="w-full px-3 sm:px-4 lg:px-6">
      <section class="app-card overflow-hidden">
        <div class="flex flex-col gap-3 border-b border-neutral-200/80 px-4 py-3.5 lg:flex-row lg:items-center lg:justify-between dark:border-neutral-800/80">
          <div class="flex min-w-0 items-center gap-3">
            <span class="app-selected flex size-9 shrink-0 items-center justify-center rounded-lg border border-primary/20">
              <UIcon name="i-lucide-bell" class="size-4.5" />
            </span>
            <h1 class="truncate text-base font-semibold text-neutral-950 dark:text-white">{{ $t('site.messages.title') }}</h1>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <div class="inline-flex items-center gap-1 rounded-lg border border-neutral-200/80 bg-neutral-50/80 p-1 dark:border-neutral-800 dark:bg-neutral-950/60">
              <button
                v-for="option in filterOptions"
                :key="option.value"
                type="button"
                class="rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
                :class="filter === option.value
                  ? 'app-selected'
                  : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
                @click="setFilter(option.value)"
              >
                {{ option.label }}
              </button>
            </div>
            <UButton
              color="neutral"
              variant="outline"
              size="sm"
              icon="i-lucide-check-check"
              :loading="markingAllRead"
              :disabled="pending || markingAllRead || messages.length === 0"
              @click="markAllRead"
            >
              {{ $t('site.messages.markAllRead') }}
            </UButton>
          </div>
        </div>

        <div v-if="pending" class="grid min-h-[520px] gap-0 lg:grid-cols-[380px_minmax(0,1fr)]">
          <div class="space-y-2 p-3 lg:border-r lg:border-neutral-200/80 dark:lg:border-neutral-800/80">
            <div v-for="item in 8" :key="item" class="h-18 animate-pulse rounded-lg bg-neutral-100 dark:bg-neutral-800" />
          </div>
          <div class="hidden p-5 lg:block">
            <div class="h-5 w-1/3 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
            <div class="mt-5 space-y-2.5">
              <div class="h-4 w-full animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
              <div class="h-4 w-4/5 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
              <div class="h-4 w-2/3 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
            </div>
          </div>
        </div>

        <div v-else-if="errorMessage" class="flex flex-col items-center justify-center px-4 py-16 text-center">
          <UIcon name="i-lucide-circle-alert" class="size-9 text-red-500" />
          <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ errorMessage }}</p>
          <UButton class="mt-4" color="neutral" variant="outline" size="sm" icon="i-lucide-refresh-cw" @click="() => { void loadMessages() }">
            {{ $t('common.retry') }}
          </UButton>
        </div>

        <div v-else-if="messages.length === 0" class="flex flex-col items-center justify-center px-4 py-16 text-center">
          <UIcon name="i-lucide-bell-off" class="size-9 text-neutral-400" />
          <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ $t('site.messages.empty') }}</p>
        </div>

        <div v-else class="grid min-h-[520px] gap-0 lg:grid-cols-[380px_minmax(0,1fr)]">
          <!-- List Pane: Hidden on mobile when a message is selected -->
          <div
            class="lg:block lg:border-r lg:border-neutral-200/80 dark:lg:border-neutral-800/80"
            :class="selectedMessage ? 'hidden' : 'block'"
          >
            <div class="divide-y divide-neutral-100 dark:divide-neutral-800/80">
              <button
                v-for="item in messages"
                :key="item.id"
                type="button"
                class="flex w-full gap-3 px-4 py-3 text-left transition-colors"
                :class="selectedMessageId === item.id
                  ? 'app-selected'
                  : 'hover:bg-neutral-50/85 dark:hover:bg-neutral-800/45'"
                @click="selectMessage(item)"
              >
                <span
                  class="relative mt-1 flex size-9 shrink-0 items-center justify-center rounded-lg"
                  :class="item.isRead
                    ? 'bg-neutral-100 text-neutral-400 dark:bg-neutral-800 dark:text-neutral-500'
                    : 'app-selected border border-primary/20'"
                >
                  <UIcon :name="item.isRead ? 'i-lucide-mail-open' : 'i-lucide-mail'" class="size-4" />
                  <span v-if="!item.isRead" class="absolute -right-0.5 -top-0.5 size-2.5 rounded-full bg-primary ring-2 ring-white dark:ring-neutral-900" />
                </span>
                <span class="min-w-0 flex-1">
                  <span class="flex min-w-0 items-center justify-between gap-3">
                    <UTooltip class="min-w-0" :text="item.title" :content="{ side: 'top', sideOffset: 8 }" :delay-duration="600">
                      <span class="block truncate text-sm text-neutral-950 dark:text-white" :class="item.isRead ? 'font-medium' : 'font-semibold'">{{ item.title }}</span>
                    </UTooltip>
                    <span class="shrink-0 text-xs text-neutral-400 dark:text-neutral-500">{{ formatRelativeDateTime(item.createdAt, locale) }}</span>
                  </span>
                  <span class="mt-1 block truncate text-xs leading-5 text-neutral-500 dark:text-neutral-400">{{ messageExcerpt(item) }}</span>
                </span>
              </button>
            </div>
          </div>

          <!-- Detail Pane -->
          <article v-if="selectedMessage" class="min-w-0 p-5">
            <div class="mb-3 lg:hidden">
              <UButton
                color="neutral"
                variant="ghost"
                size="xs"
                icon="i-lucide-arrow-left"
                @click="() => { selectedMessageId = 0 }"
              >
                {{ $t('common.back') }}
              </UButton>
            </div>

            <div class="flex flex-col gap-3 border-b border-neutral-100 pb-4 sm:flex-row sm:items-start sm:justify-between dark:border-neutral-800/80">
              <div class="min-w-0">
                <div class="flex items-start gap-2.5">
                  <span class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-neutral-100 text-neutral-500 dark:bg-neutral-800 dark:text-neutral-300">
                    <UIcon name="i-lucide-mail-open" class="size-4" />
                  </span>
                  <div class="min-w-0">
                    <h2 class="break-words text-base font-semibold text-neutral-950 dark:text-white">{{ selectedMessage.title }}</h2>
                    <div class="mt-1 flex flex-wrap items-center gap-1.5 text-xs text-neutral-500 dark:text-neutral-400">
                      <IamUserPopover
                        v-if="selectedMessage.senderId"
                        :id="selectedMessage.senderId"
                        :user="selectedMessage.sender"
                        :fallback="messageSender(selectedMessage)"
                      />
                      <span v-else>{{ messageSender(selectedMessage) }}</span>
                      <span>&middot;</span>
                      <span class="tabular-nums">{{ formatDateTime(selectedMessage.createdAt, locale) }}</span>
                    </div>
                  </div>
                </div>
              </div>
              <UButton
                v-if="messageTargetPath(selectedMessage)"
                color="primary"
                variant="soft"
                size="xs"
                trailing-icon="i-lucide-arrow-up-right"
                class="shrink-0 self-start"
                :to="localePath(messageTargetPath(selectedMessage) || '/')"
              >
                {{ $t('site.messages.openTarget') }}
              </UButton>
            </div>
            <div class="mt-5">
              <div v-if="selectedMessageContent" class="rich-text" v-html="selectedMessageContent" />
              <p v-else class="text-sm text-neutral-500 dark:text-neutral-400">{{ $t('site.messages.noContent') }}</p>
            </div>
          </article>

          <div v-else class="hidden items-center justify-center p-8 text-center lg:flex">
            <div>
              <UIcon name="i-lucide-mail-open" class="mx-auto size-9 text-neutral-300 dark:text-neutral-600" />
              <p class="mt-3 text-sm text-neutral-500 dark:text-neutral-400">{{ $t('site.messages.selectHint') }}</p>
            </div>
          </div>
        </div>

        <AppPager
          v-if="!pending && !errorMessage && total > 0"
          class="border-t border-neutral-200/80 px-4 py-3 dark:border-neutral-800/80"
          :page="page"
          :total="total"
          :page-size="size"
          :page-size-options="pageSizes"
          :disabled="pending"
          @page-change="goToPage"
          @page-size-change="changeSize"
        />
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import type { SiteMessage } from '~/composables/useSite'
import { formatDateTime, formatRelativeDateTime } from '~/utils/format'
import { extractPlainTextExcerpt, renderUserMarkdown } from '~/utils/richText'

definePageMeta({ middleware: 'auth' })

type MessageFilter = 'all' | 'unread'

const { t, locale } = useI18n()
const localePath = useLocalePath()
const toast = useToast()
const siteApi = useSite()

const messages = ref<SiteMessage[]>([])
const total = ref(0)
const page = ref(1)
const size = ref(20)
const pageSizes = [20, 50, 100]
const filter = ref<MessageFilter>('all')
const pending = ref(true)
const markingAllRead = ref(false)
const errorMessage = ref('')
const selectedMessageId = ref(0)
let loadSeq = 0

const selectedMessage = computed(() => messages.value.find(item => item.id === selectedMessageId.value) || null)
const selectedMessageContent = computed(() => renderUserMarkdown(selectedMessage.value?.content || '').trim())
const filterOptions = computed(() => [
  { value: 'all' as const, label: t('site.messages.filters.all') },
  { value: 'unread' as const, label: t('site.messages.filters.unread') }
])

useHead(() => ({ title: t('site.messages.title') }))
onMounted(() => {
  void loadMessages()
})

async function loadMessages() {
  const seq = ++loadSeq
  pending.value = true
  errorMessage.value = ''
  try {
    const data = await siteApi.listMessages({
      page: page.value,
      size: size.value,
      isRead: filter.value === 'unread' ? false : undefined
    })
    if (seq !== loadSeq) return
    messages.value = data.list || []
    total.value = data.total || 0
    if (!messages.value.some(item => item.id === selectedMessageId.value)) {
      selectedMessageId.value = 0
    }
  } catch (error) {
    if (seq !== loadSeq) return
    messages.value = []
    total.value = 0
    selectedMessageId.value = 0
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    if (seq === loadSeq) pending.value = false
  }
}

function setFilter(nextFilter: MessageFilter) {
  if (filter.value === nextFilter) return
  filter.value = nextFilter
  page.value = 1
  selectedMessageId.value = 0
  void loadMessages()
}

async function selectMessage(item: SiteMessage) {
  selectedMessageId.value = item.id
  if (item.isRead) return

  try {
    await siteApi.markMessageRead(item.id)
    item.isRead = true
    notifyUnreadCountChanged()
  } catch (error) {
    toast.add({
      title: error instanceof ApiError ? error.message : t('common.requestFailed'),
      color: 'error',
      icon: 'i-lucide-circle-alert'
    })
  }
}

async function markAllRead() {
  if (markingAllRead.value) return
  markingAllRead.value = true
  try {
    await siteApi.markAllMessagesRead()
    notifyUnreadCountChanged()
    toast.add({ title: t('site.messages.markedAllRead'), color: 'success', icon: 'i-lucide-circle-check' })
    await loadMessages()
  } catch (error) {
    toast.add({
      title: error instanceof ApiError ? error.message : t('common.requestFailed'),
      color: 'error',
      icon: 'i-lucide-circle-alert'
    })
  } finally {
    markingAllRead.value = false
  }
}

function goToPage(nextPage: number) {
  page.value = nextPage
  void loadMessages()
}

function changeSize(nextSize: number) {
  size.value = nextSize
  page.value = 1
  void loadMessages()
}

function messageExcerpt(item: SiteMessage) {
  return extractPlainTextExcerpt(item.content || '') || t('site.messages.noContent')
}

function messageSender(item: SiteMessage) {
  if (!item.senderId) return t('site.messages.systemSender')
  return item.sender?.username || `#${item.senderId}`
}

function messageTargetPath(item: SiteMessage) {
  if (item.targetType === 'iam_session') return '/iam/users/me/settings?section=security'
  if (!item.targetType || !item.targetId) return ''
  switch (item.targetType) {
    case 'catalog_torrent':
      return `/catalog/torrents/${item.targetId}`
    case 'catalog_request':
      return `/catalog/requests/${item.targetId}`
    case 'forum_topic':
      return `/forum/topics/${item.targetId}`
    default:
      return ''
  }
}

function notifyUnreadCountChanged() {
  if (!import.meta.client) return
  window.dispatchEvent(new CustomEvent('nextpt:messages-read'))
}
</script>

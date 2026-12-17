<template>
  <section class="app-card flex flex-col overflow-hidden">
    <div class="flex items-center justify-between gap-2 border-b border-neutral-200/80 px-4 py-3 dark:border-neutral-800/80">
      <div class="flex min-w-0 items-center gap-2">
        <span class="size-2 shrink-0 rounded-full bg-emerald-500" />
        <h2 class="truncate text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('site.chat.title') }}</h2>
      </div>
      <span class="shrink-0 text-xs text-neutral-400 dark:text-neutral-500">{{ $t('site.chat.liveHint') }}</span>
    </div>

    <div class="relative h-72 min-h-0">
      <div ref="messageList" class="app-sticky-scroll h-full overflow-y-auto px-3.5 py-3" @scroll="handleScroll">
        <div v-if="loading && messages.length === 0" class="space-y-3">
          <div v-for="index in 4" :key="index" class="flex gap-2">
            <div class="size-6 shrink-0 animate-pulse rounded-md bg-neutral-200 dark:bg-neutral-800" />
            <div class="min-w-0 flex-1 space-y-1.5 pt-0.5">
              <div class="h-3 w-20 animate-pulse rounded bg-neutral-200 dark:bg-neutral-800" />
              <div class="h-3 w-4/5 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800/70" />
            </div>
          </div>
        </div>

        <p v-else-if="errorMessage && messages.length === 0" class="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700 dark:border-red-900 dark:bg-red-950/40 dark:text-red-200">
          {{ errorMessage }}
        </p>

        <p v-else-if="messages.length === 0" class="py-10 text-center text-xs text-neutral-500 dark:text-neutral-400">
          {{ $t('site.chat.empty') }}
        </p>

        <ol v-else class="space-y-2.5">
          <li v-for="message in displayMessages" :key="message.id" class="flex gap-2" :class="isOwnMessage(message) ? 'justify-end' : ''">
            <IamUserAvatar v-if="!isOwnMessage(message)" :user="message.user" size="xs" />
            <div class="inline-flex min-w-0 max-w-[84%] flex-col lg:max-w-[70%]" :class="isOwnMessage(message) ? 'items-end text-right' : 'items-start'">
              <div class="inline-flex min-w-0 items-baseline gap-1.5" :class="isOwnMessage(message) ? 'justify-end' : ''">
                <IamUserPopover :user="message.user" class="min-w-0 text-xs font-semibold text-neutral-800 dark:text-neutral-100" />
                <time class="shrink-0 text-[11px] text-neutral-400 dark:text-neutral-500" :title="formatDateTime(message.createdAt, locale)">
                  {{ formatRelativeDateTime(message.createdAt, locale) }}
                </time>
              </div>
              <UContextMenu
                :items="messageContextMenuItems(message)"
                :disabled="!canSend && !canDelete"
                :modal="false"
                class="mt-0.5 min-w-0 max-w-full"
              >
                <div
                  class="min-w-0 max-w-full break-words rounded-lg px-2.5 py-1.5 text-left text-xs leading-5 [overflow-wrap:anywhere]"
                  :class="isOwnMessage(message) ? 'bg-primary-50/90 text-neutral-800 dark:bg-primary-950/50 dark:text-neutral-100' : 'bg-neutral-100/80 text-neutral-700 dark:bg-neutral-800/70 dark:text-neutral-200'"
                >
                  <blockquote v-if="message.quote" class="mb-1 whitespace-pre-wrap border-l-2 border-primary/40 pl-2 text-[11px] leading-4 text-neutral-500 dark:text-neutral-400">
                    {{ message.quote }}
                  </blockquote>
                  <div v-if="message.body" class="inline-chat-content rich-text rich-text-compact text-xs leading-5" v-html="renderUserMarkdown(message.body)" />
                </div>
              </UContextMenu>
            </div>
            <IamUserAvatar v-if="isOwnMessage(message)" :user="message.user" size="xs" />
          </li>
        </ol>
      </div>

      <UTooltip v-if="hasNewMessages" :text="$t('site.chat.newMessages')">
        <UButton
          class="absolute bottom-2.5 end-2.5 size-7 justify-center p-0 shadow-sm"
          color="primary"
          size="xs"
          icon="i-lucide-arrow-down"
          :aria-label="$t('site.chat.newMessages')"
          @click="scrollToLatest"
        />
      </UTooltip>
    </div>

    <form class="border-t border-neutral-200/80 bg-neutral-50/60 p-2.5 dark:border-neutral-800/80 dark:bg-neutral-950/40" @submit.prevent="sendMessage">
      <div v-if="quotedText" class="mb-2 flex min-w-0 items-center gap-1.5 rounded border-l-2 border-primary/40 bg-white px-2 py-1 dark:bg-neutral-900">
        <p class="min-w-0 flex-1 line-clamp-1 break-words text-[11px] text-neutral-500 dark:text-neutral-400">{{ quotedText }}</p>
        <UButton color="neutral" variant="ghost" size="xs" icon="i-lucide-x" class="size-5 shrink-0 p-0" :aria-label="$t('site.chat.cancelQuote')" :disabled="sending" @click="clearQuote" />
      </div>

      <div class="flex items-end gap-1.5">
        <UTextarea
          ref="composer"
          v-model="draft"
          class="min-w-0 flex-1"
          :rows="1"
          :maxrows="3"
          autoresize
          size="sm"
          :placeholder="canSend ? $t('site.chat.placeholder') : $t('site.chat.readOnly')"
          :disabled="!canSend || sending"
          :maxlength="draftMaxLength"
          @keydown.enter.exact.prevent="sendMessage"
        />

        <UPopover v-if="canSend" v-model:open="imagePopoverOpen" :content="{ side: 'top', align: 'end' }" :ui="{ content: 'w-[min(18rem,calc(100vw-3rem))] p-3' }">
          <UTooltip :text="$t('site.chat.insertImage')" :disabled="imagePopoverOpen">
            <UButton type="button" color="neutral" variant="soft" icon="i-lucide-image" size="xs" class="size-7 shrink-0 justify-center p-0" :ui="{ leadingIcon: 'size-3.5' }" :aria-label="$t('site.chat.insertImage')" :disabled="sending" />
          </UTooltip>
          <template #content>
            <div class="space-y-2">
              <UFormField :label="$t('site.chat.imageUrl')" :error="imageError || undefined">
                <UInput v-model="imageUrl" class="w-full" type="url" placeholder="https://" @keydown.enter.prevent="insertImage" />
              </UFormField>
              <div class="flex justify-end gap-2">
                <UButton type="button" color="neutral" variant="soft" size="xs" @click="cancelImage">{{ $t('common.cancel') }}</UButton>
                <UButton type="button" size="xs" :disabled="!imageUrl.trim() || sending" @click="insertImage">{{ $t('common.confirm') }}</UButton>
              </div>
            </div>
          </template>
        </UPopover>

        <UTooltip :text="canSend ? $t('site.chat.send') : $t('common.noPermission')">
          <UButton
            type="submit"
            color="primary"
            size="xs"
            icon="i-lucide-send"
            class="size-7 shrink-0 justify-center p-0"
            :ui="{ leadingIcon: 'size-3.5' }"
            :aria-label="$t('site.chat.send')"
            :loading="sending"
            :disabled="!canSend || !draft.trim() || draftLength > 1000 || sending"
          />
        </UTooltip>
      </div>
      <p v-if="errorMessage && messages.length > 0" role="alert" class="mt-1.5 text-xs text-error">{{ errorMessage }}</p>
    </form>
  </section>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import type { SiteChatMessage } from '~/composables/useSite'
import { composeChatMessage, createChatImage, createChatQuote, splitChatMessage } from '~/utils/chat'
import { formatDateTime, formatRelativeDateTime } from '~/utils/format'
import { renderUserMarkdown } from '~/utils/richText'

const props = withDefaults(defineProps<{
  canSend?: boolean
}>(), {
  canSend: false
})

const { t, locale } = useI18n()
const toast = useToast()
const siteApi = useSite()
const { user, hasPermission } = useAuth()
const canDelete = computed(() => hasPermission(Permission.AdminSiteChatMessage))
const deletingId = ref<number | null>(null)

const messages = ref<SiteChatMessage[]>([])
const draft = ref('')
const quotedText = ref('')
const imagePopoverOpen = ref(false)
const imageUrl = ref('')
const imageError = ref('')
const composer = useTemplateRef('composer')
const hasNewMessages = ref(false)
const loading = ref(false)
const sending = ref(false)
const errorMessage = ref('')
const messageList = ref<HTMLElement | null>(null)
let lastMessageId = 0
let pollTimer: ReturnType<typeof setInterval> | undefined

const displayMessages = computed(() => messages.value.map(message => ({ ...message, ...splitChatMessage(message.content) })))
const draftLength = computed(() => Array.from(composeChatMessage(draft.value, quotedText.value)).length)

function messageContextMenuItems(message: SiteChatMessage & { body: string }) {
  const items: Array<{ label: string; icon: string; color?: 'error'; disabled?: boolean; onSelect: () => void }> = []
  if (props.canSend) {
    items.push({
      label: t('site.chat.reply'),
      icon: 'i-lucide-reply',
      disabled: sending.value || !message.body.trim(),
      onSelect: () => replyToMessage(message)
    })
  }
  if (canDelete.value) {
    items.push({
      label: t('site.chat.delete'),
      icon: 'i-lucide-trash-2',
      color: 'error',
      disabled: deletingId.value !== null,
      onSelect: () => { void deleteMessage(message.id) }
    })
  }
  return items
}

async function deleteMessage(id: number) {
  if (!canDelete.value || deletingId.value !== null) return
  deletingId.value = id
  try {
    await siteApi.deleteChatMessage(id)
    messages.value = messages.value.filter(item => item.id !== id)
    toast.add({ title: t('site.chat.deleted'), color: 'success' })
  } catch (error) {
    toast.add({
      title: error instanceof ApiError ? error.message : t('common.requestFailed'),
      color: 'error'
    })
  } finally {
    deletingId.value = null
  }
}
const draftMaxLength = computed(() => Math.max(0, 1000 - (quotedText.value ? Array.from(`> ${quotedText.value}\n\n`).length : 0)))

onMounted(() => {
  void loadInitialMessages()
  startPolling()
})

onBeforeUnmount(stopPolling)

async function loadInitialMessages() {
  if (loading.value) return
  loading.value = true
  errorMessage.value = ''
  try {
    const data = await siteApi.listChatMessages()
    messages.value = data.list || []
    lastMessageId = Math.max(lastMessageId, ...messages.value.map(message => message.id))
    await scrollToLatest()
  } catch (error) {
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    loading.value = false
  }
}

async function pollMessages() {
  if (loading.value || sending.value) return
  loading.value = true
  try {
    const data = await siteApi.listChatMessages(lastMessageId)
    const items = data.list || []
    lastMessageId = Math.max(lastMessageId, ...items.map(message => message.id))
    appendMessages(items)
  } catch {
    // Keep existing feed visible and retry on next interval.
  } finally {
    loading.value = false
  }
}

async function sendMessage() {
  if (!props.canSend || !draft.value.trim() || draftLength.value > 1000 || sending.value) return
  const content = composeChatMessage(draft.value, quotedText.value)
  sending.value = true
  errorMessage.value = ''
  try {
    const message = await siteApi.createChatMessage(content)
    draft.value = ''
    quotedText.value = ''
    appendMessages([message], true)
  } catch (error) {
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    sending.value = false
  }
}

async function replyToMessage(message: SiteChatMessage) {
  if (!props.canSend || sending.value) return
  quotedText.value = createChatQuote(message.user.username || `#${message.user.id}`, message.content, t('site.chat.imageSummary'))
  await nextTick()
  composer.value?.textareaRef?.focus()
}

async function clearQuote() {
  quotedText.value = ''
  await nextTick()
  composer.value?.textareaRef?.focus()
}

async function cancelImage() {
  imagePopoverOpen.value = false
  imageUrl.value = ''
  imageError.value = ''
  await nextTick()
  composer.value?.textareaRef?.focus()
}

async function insertImage() {
  if (!props.canSend || sending.value) return
  imageError.value = ''
  const image = createChatImage(imageUrl.value)
  if (!image) {
    imageError.value = t('site.chat.invalidImageUrl')
    return
  }
  const content = [draft.value.trimEnd(), image].filter(Boolean).join('\n')
  if (Array.from(composeChatMessage(content, quotedText.value)).length > 1000) {
    imageError.value = t('site.chat.messageTooLong')
    return
  }
  draft.value = content
  imageUrl.value = ''
  imagePopoverOpen.value = false
  await nextTick()
  composer.value?.textareaRef?.focus()
}

function appendMessages(items: SiteChatMessage[], forceScroll = false) {
  if (items.length === 0) return
  const ids = new Set(messages.value.map(item => item.id))
  const appended = items.filter(item => !ids.has(item.id))
  if (appended.length === 0) {
    if (forceScroll) void scrollToLatest()
    return
  }
  const followLatest = forceScroll || isAtBottom()
  messages.value = [...messages.value, ...appended].slice(-120)
  if (followLatest) void scrollToLatest()
  else hasNewMessages.value = true
}

function isAtBottom() {
  const element = messageList.value
  return !element || element.scrollHeight - element.scrollTop - element.clientHeight < 48
}

function handleScroll() {
  if (isAtBottom()) hasNewMessages.value = false
}

function isOwnMessage(message: SiteChatMessage) {
  return Number(message.user.id) === Number(user.value?.user.id || 0)
}

function startPolling() {
  stopPolling()
  pollTimer = setInterval(() => {
    void pollMessages()
  }, 15000)
}

function stopPolling() {
  if (!pollTimer) return
  clearInterval(pollTimer)
  pollTimer = undefined
}

async function scrollToLatest() {
  await nextTick()
  if (messageList.value) messageList.value.scrollTop = messageList.value.scrollHeight
  hasNewMessages.value = false
}
</script>

<style scoped>
.inline-chat-content :deep(img) {
  max-height: 9rem;
  max-width: 100%;
  object-fit: contain;
}
</style>

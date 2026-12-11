<template>
  <div class="py-5">
    <div class="w-full px-3 sm:px-4 lg:px-6">
      <section class="app-card overflow-hidden">
        <div class="flex flex-col gap-3 border-b border-neutral-200/80 px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between dark:border-neutral-800/80">
          <div class="flex min-w-0 items-center gap-3">
            <span class="app-selected flex size-9 shrink-0 items-center justify-center rounded-lg border border-primary/20">
              <UIcon name="i-lucide-mail-question" class="size-4.5" />
            </span>
            <div class="min-w-0">
              <h1 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('mod.staffMessages.title') }}</h1>
              <p class="mt-0.5 text-xs text-neutral-500 dark:text-neutral-400">{{ $t('mod.staffMessages.description') }}</p>
            </div>
          </div>
          <AppPermissionButton
            :permission="Permission.ModStaffMessageCreate"
            color="primary"
            size="sm"
            icon="i-lucide-pen-line"
            :tooltip="$t('mod.staffMessages.actions.create')"
            @click="openComposeModal"
          >
            {{ $t('mod.staffMessages.actions.create') }}
          </AppPermissionButton>
        </div>

        <div class="overflow-x-auto border-b border-neutral-200/80 px-3 py-2 dark:border-neutral-800/80">
          <div :class="SEGMENTED_TRACK_CLASS">
            <button
              v-for="option in filterOptions"
              :key="option.key"
              type="button"
              :class="segmentedItemClass(filter === option.key)"
              @click="changeFilter(option.key)"
            >
              {{ option.label }}
            </button>
          </div>
        </div>

        <div v-if="pending" class="grid min-h-[520px] gap-0 lg:grid-cols-[380px_minmax(0,1fr)]">
          <div class="space-y-2 p-3 lg:border-r lg:border-neutral-200/80 dark:lg:border-neutral-800/80">
            <div v-for="item in 7" :key="item" class="h-18 animate-pulse rounded-lg bg-neutral-100 dark:bg-neutral-800" />
          </div>
          <div class="hidden p-5 lg:block">
            <div class="h-5 w-1/3 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
            <div class="mt-5 space-y-2.5">
              <div class="h-4 w-full animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
              <div class="h-4 w-3/4 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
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
          <UIcon name="i-lucide-mail-open" class="size-9 text-neutral-400" />
          <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ $t('mod.staffMessages.empty') }}</p>
        </div>

        <div v-else class="grid min-h-[520px] gap-0 lg:h-[calc(100vh-16rem)] lg:max-h-[760px] lg:grid-cols-[380px_minmax(0,1fr)]">
          <div
            class="app-sticky-scroll lg:block lg:overflow-y-auto lg:border-r lg:border-neutral-200/80 dark:lg:border-neutral-800/80"
            :class="mobileDetailOpen && selectedMessage ? 'hidden' : 'block'"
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
                @click="selectStaffMessage(item.id)"
              >
                <span class="mt-0.5 flex size-9 shrink-0 items-center justify-center rounded-lg" :class="statusTone(item.status)">
                  <UIcon :name="statusIcon(item.status)" class="size-4" />
                </span>
                <span class="min-w-0 flex-1">
                  <span class="flex min-w-0 items-center justify-between gap-3">
                    <span class="truncate text-sm font-semibold text-neutral-950 dark:text-white">{{ item.subject }}</span>
                    <span class="shrink-0 text-xs text-neutral-400 dark:text-neutral-500">{{ formatRelativeDateTime(item.createdAt, locale) }}</span>
                  </span>
                  <span class="mt-1 flex items-center gap-1.5 text-xs text-neutral-500 dark:text-neutral-400">
                    <span class="shrink-0">{{ statusLabel(item.status) }}</span>
                    <span class="text-neutral-300 dark:text-neutral-700">&middot;</span>
                    <span class="truncate">{{ messageExcerpt(item.content) }}</span>
                  </span>
                </span>
              </button>
            </div>
          </div>

          <article
            v-if="selectedMessage"
            class="app-sticky-scroll min-w-0 p-5 lg:block lg:overflow-y-auto"
            :class="mobileDetailOpen ? 'block' : 'hidden'"
          >
            <div class="mb-3 lg:hidden">
              <UButton
                color="neutral"
                variant="ghost"
                size="xs"
                icon="i-lucide-arrow-left"
                @click="() => { mobileDetailOpen = false }"
              >
                {{ $t('common.back') }}
              </UButton>
            </div>

            <div class="flex flex-col gap-3 border-b border-neutral-100 pb-4 sm:flex-row sm:items-start sm:justify-between dark:border-neutral-800/80">
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <h2 class="break-words text-base font-semibold text-neutral-950 dark:text-white">{{ selectedMessage.subject }}</h2>
                  <UBadge :color="statusColor(selectedMessage.status)" variant="soft" class="shrink-0">{{ statusLabel(selectedMessage.status) }}</UBadge>
                </div>
                <p class="mt-1 text-xs tabular-nums text-neutral-500 dark:text-neutral-400">{{ formatDateTime(selectedMessage.createdAt, locale) }}</p>
              </div>
            </div>

            <div class="mt-5 space-y-5">
              <section>
                <p class="mb-2 text-xs font-medium text-neutral-500 dark:text-neutral-400">{{ $t('mod.staffMessages.detail.message') }}</p>
                <div class="rich-text rounded-lg border border-neutral-200/80 bg-neutral-50/75 px-4 py-3 dark:border-neutral-800/80 dark:bg-neutral-950/50" v-html="selectedMessageContentHtml" />
              </section>
              <section v-if="selectedMessageAnswerHtml" class="border-l-2 border-emerald-400 pl-4 dark:border-emerald-500">
                <div class="flex flex-wrap items-center justify-between gap-3">
                  <div class="flex items-center gap-2 text-xs">
                    <span class="font-medium text-emerald-700 dark:text-emerald-300">{{ $t('mod.staffMessages.detail.reply') }}</span>
                    <template v-if="selectedMessage.answeredByUser">
                      <span class="text-neutral-300 dark:text-neutral-700">&middot;</span>
                      <IamUserPopover :user="selectedMessage.answeredByUser" />
                    </template>
                  </div>
                  <span class="text-xs tabular-nums text-neutral-500 dark:text-neutral-400">{{ formatDateTime(selectedMessage.answeredAt, locale) }}</span>
                </div>
                <div class="rich-text mt-2 text-sm" v-html="selectedMessageAnswerHtml" />
              </section>
              <p v-else class="text-sm text-neutral-500 dark:text-neutral-400">{{ selectedMessage.status === ModStaffMessageStatus.Processed ? $t('mod.staffMessages.detail.processedNoReply') : $t('mod.staffMessages.detail.waiting') }}</p>
            </div>
          </article>
        </div>

        <AppPager
          v-if="!pending && !errorMessage && total > 0"
          class="border-t border-neutral-200/80 px-4 py-3 dark:border-neutral-800/80"
          :page="page"
          :total="total"
          :page-size="size"
          :page-size-options="pageSizes"
          :disabled="pending"
          @page-change="changePage"
          @page-size-change="changeSize"
        />
      </section>
    </div>

    <UModal
      :open="composeOpen"
      :dismissible="!submitting"
      :title="$t('mod.staffMessages.compose.title')"
      :description="$t('mod.staffMessages.compose.description')"
      :ui="{ content: 'sm:max-w-2xl overflow-hidden', header: 'px-5 py-4', body: 'p-0 sm:p-0' }"
      @update:open="handleComposeOpenChange"
    >
      <template #body>
        <form class="space-y-4 p-5" @submit.prevent="submitMessage">
          <UFormField :label="$t('mod.staffMessages.compose.subject')" required>
            <UInput v-model="form.subject" class="w-full" :disabled="submitting" />
          </UFormField>
          <UFormField :label="$t('mod.staffMessages.compose.content')" required>
            <UTextarea v-model="form.content" class="w-full" :rows="8" :disabled="submitting" />
          </UFormField>
          <UAlert
            v-if="formError"
            color="error"
            variant="soft"
            icon="i-lucide-circle-alert"
            :title="formError"
          />
          <div class="flex justify-end">
            <UButton type="submit" color="primary" icon="i-lucide-send" :loading="submitting" :disabled="submitting">
              {{ $t('mod.staffMessages.compose.submit') }}
            </UButton>
          </div>
        </form>
      </template>
    </UModal>
  </div>
</template>

<script setup lang="ts">
import { SEGMENTED_TRACK_CLASS, segmentedItemClass } from '~/utils/segmented'
import { ApiError } from '~/composables/useApi'
import { ModStaffMessageStatus, type StaffMessage } from '~/composables/useMod'
import { formatDateTime, formatRelativeDateTime } from '~/utils/format'
import { extractPlainTextExcerpt, renderUserMarkdown } from '~/utils/richText'

definePageMeta({ middleware: 'auth' })

type MessageFilter = 'all' | 'pending' | 'processed'

const { t, locale } = useI18n()
const toast = useToast()
const modApi = useMod()

const messages = ref<StaffMessage[]>([])
const selectedMessageId = ref(0)
const mobileDetailOpen = ref(false)
const total = ref(0)
const page = ref(1)
const size = ref(20)
const pageSizes = [20, 50, 100]
const filter = ref<MessageFilter>('all')
const pending = ref(true)
const errorMessage = ref('')
const composeOpen = ref(false)
const submitting = ref(false)
const formError = ref('')
const form = reactive({ subject: '', content: '' })
let loadSeq = 0

const selectedMessage = computed(() => messages.value.find(item => item.id === selectedMessageId.value) || null)
const selectedMessageContentHtml = computed(() => renderUserMarkdown(selectedMessage.value?.content || ''))
const selectedMessageAnswerHtml = computed(() => selectedMessage.value?.answer ? renderUserMarkdown(selectedMessage.value.answer) : '')
const filterOptions = computed(() => [
  { key: 'all' as const, label: t('mod.staffMessages.filters.all') },
  { key: 'pending' as const, label: t('mod.staffMessages.status.pending') },
  { key: 'processed' as const, label: t('mod.staffMessages.status.processed') }
])

useHead(() => ({ title: t('mod.staffMessages.title') }))
onMounted(() => {
  void loadMessages()
})

async function loadMessages() {
  const seq = ++loadSeq
  pending.value = true
  errorMessage.value = ''
  try {
    const status = filter.value === 'all' ? undefined : statusForFilter(filter.value)
    const data = await modApi.listStaffMessages({ page: page.value, size: size.value, status })
    if (seq !== loadSeq) return
    messages.value = data.list || []
    total.value = data.total || 0
    if (!messages.value.some(item => item.id === selectedMessageId.value)) {
      selectedMessageId.value = messages.value[0]?.id || 0
      mobileDetailOpen.value = false
    }
  } catch (error) {
    if (seq !== loadSeq) return
    messages.value = []
    total.value = 0
    selectedMessageId.value = 0
    mobileDetailOpen.value = false
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    if (seq === loadSeq) pending.value = false
  }
}

function selectStaffMessage(id: number) {
  selectedMessageId.value = id
  mobileDetailOpen.value = true
}

function openComposeModal() {
  formError.value = ''
  composeOpen.value = true
}

function handleComposeOpenChange(open: boolean) {
  if (submitting.value && !open) return
  composeOpen.value = open
  if (!open) formError.value = ''
}

function statusForFilter(value: Exclude<MessageFilter, 'all'>) {
  return value === 'pending' ? ModStaffMessageStatus.Pending : ModStaffMessageStatus.Processed
}

function changeFilter(value: MessageFilter) {
  if (filter.value === value) return
  filter.value = value
  page.value = 1
  mobileDetailOpen.value = false
  void loadMessages()
}

function changePage(value: number) {
  page.value = value
  mobileDetailOpen.value = false
  void loadMessages()
}

function changeSize(value: number) {
  size.value = value
  page.value = 1
  mobileDetailOpen.value = false
  void loadMessages()
}

async function submitMessage() {
  if (submitting.value) return
  formError.value = ''
  if (!form.subject.trim() || !form.content.trim()) {
    formError.value = t('mod.staffMessages.compose.required')
    return
  }
  submitting.value = true
  try {
    await modApi.createStaffMessage({ subject: form.subject.trim(), content: form.content.trim() })
    toast.add({ title: t('mod.staffMessages.compose.sent'), color: 'success', icon: 'i-lucide-circle-check' })
    form.subject = ''
    form.content = ''
    composeOpen.value = false
    filter.value = 'all'
    page.value = 1
    await loadMessages()
  } catch (error) {
    formError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    submitting.value = false
  }
}

function statusLabel(status: number) {
  if (status === ModStaffMessageStatus.Processed) return t('mod.staffMessages.status.processed')
  return t('mod.staffMessages.status.pending')
}

function statusColor(status: number) {
  if (status === ModStaffMessageStatus.Processed) return 'success' as const
  return 'warning' as const
}

function statusTone(status: number) {
  if (status === ModStaffMessageStatus.Processed) return 'bg-emerald-50 text-emerald-600 dark:bg-emerald-500/15 dark:text-emerald-300'
  return 'bg-amber-50 text-amber-600 dark:bg-amber-500/15 dark:text-amber-300'
}

function statusIcon(status: number) {
  return status === ModStaffMessageStatus.Processed ? 'i-lucide-mail-check' : 'i-lucide-mail'
}

function messageExcerpt(value: string) {
  return extractPlainTextExcerpt(value || '')
}
</script>

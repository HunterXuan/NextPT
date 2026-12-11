<template>
  <div class="py-5">
    <div class="w-full space-y-4 px-3 sm:px-4 lg:px-6">
      <section class="app-banner flex flex-col gap-3 px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between sm:px-5">
        <div class="flex items-center gap-3">
          <span class="app-selected flex size-9 shrink-0 items-center justify-center rounded-lg border border-primary/20">
            <UIcon name="i-lucide-square-pen" class="size-4.5" />
          </span>
          <h1 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('forum.create.title') }}</h1>
        </div>
        <div class="flex shrink-0 items-center gap-2">
          <UButton color="neutral" variant="outline" size="sm" icon="i-lucide-arrow-left" :to="localePath('/forum')">
            {{ $t('forum.create.back') }}
          </UButton>
        </div>
      </section>

      <form class="grid grid-cols-1 gap-4 lg:grid-cols-[minmax(0,1fr)_300px] lg:items-start" @submit.prevent="handleSubmit">
        <main class="min-w-0 space-y-3">
          <section class="app-card p-4">
            <div v-if="nodesPending" class="grid gap-3 md:grid-cols-[minmax(0,240px)_minmax(0,1fr)]">
              <div class="h-8 animate-pulse rounded-md bg-neutral-100 dark:bg-neutral-800" />
              <div class="h-8 animate-pulse rounded-md bg-neutral-100 dark:bg-neutral-800" />
            </div>
            <div v-else-if="nodesError" class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-red-200/80 bg-red-50/75 px-3.5 py-2.5 text-sm text-red-700 dark:border-red-900/60 dark:bg-red-950/40 dark:text-red-200">
              <span>{{ nodesError }}</span>
              <UButton type="button" color="neutral" variant="outline" size="xs" icon="i-lucide-refresh-cw" @click="() => { void loadNodes() }">
                {{ $t('common.retry') }}
              </UButton>
            </div>
            <template v-else>
              <div class="grid gap-3 md:grid-cols-[minmax(0,240px)_minmax(0,1fr)]">
                <UFormField :label="$t('forum.create.fields.category')">
                  <USelect
                    :model-value="selectedCategoryId"
                    class="w-full"
                    :items="categoryOptions"
                    value-key="value"
                    :disabled="pending || categories.length === 0"
                    @update:model-value="changeCategory"
                  />
                </UFormField>

                <UFormField :label="$t('forum.create.fields.node')" required>
                  <USelect
                    v-model="form.nodeId"
                    class="w-full"
                    :items="nodeOptions"
                    value-key="value"
                    :disabled="pending || selectedCategoryNodes.length === 0"
                  />
                </UFormField>
              </div>

              <div v-if="selectedCategoryNodes.length === 0" class="mt-3 flex items-center gap-2 text-sm text-neutral-500 dark:text-neutral-400">
                <UIcon name="i-lucide-circle-slash" class="size-4" />
                <span>{{ $t('forum.empty.nodes') }}</span>
              </div>
            </template>
          </section>

          <section class="app-card p-4">
            <div class="grid grid-cols-1 gap-4">
              <UFormField :label="$t('forum.create.fields.subject')" required>
                <UInput v-model="form.subject" class="w-full" :disabled="pending" :placeholder="$t('forum.create.placeholders.subject')" />
              </UFormField>

              <UFormField :label="$t('forum.create.fields.content')" required>
                <RichTextComposer
                  v-model="form.content"
                  v-model:mode="editorMode"
                  :as-form="false"
                  :show-actions="false"
                  :rows="14"
                  :disabled="pending"
                  :placeholder="$t('forum.create.placeholders.content')"
                  :submit-label="$t('forum.create.submit')"
                  :write-label="$t('common.editor.edit')"
                  :preview-label="$t('common.editor.preview')"
                  :preview-empty="$t('common.editor.previewEmpty')"
                />
              </UFormField>

              <div class="flex flex-wrap items-center justify-between gap-3 border-t border-neutral-100 pt-3.5 dark:border-neutral-800/80">
                <p v-if="submitDisabledReason" class="text-xs text-neutral-400 dark:text-neutral-500">
                  {{ submitDisabledReason }}
                </p>
                <span v-else class="text-xs tabular-nums text-neutral-400 dark:text-neutral-500">
                  {{ $t('forum.create.summary.contentLength', { count: numberFormatter.format(form.content.trim().length) }) }}
                </span>

                <div class="flex items-center gap-2">
                  <UButton color="neutral" variant="ghost" size="sm" :to="localePath('/forum')" :disabled="pending">
                    {{ $t('common.cancel') }}
                  </UButton>
                  <AppPermissionButton
                    :permission="Permission.ForumTopicCreate"
                    type="submit"
                    color="primary"
                    size="sm"
                    icon="i-lucide-square-pen"
                    :tooltip="submitDisabledReason || $t('forum.create.submit')"
                    :loading="pending"
                    :disabled="!canSubmit"
                  >
                    {{ $t('forum.create.submit') }}
                  </AppPermissionButton>
                </div>
              </div>
            </div>
          </section>
        </main>

        <aside class="app-sticky-offset space-y-3 lg:sticky">
          <section class="app-card p-3.5">
            <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('forum.create.guide.title') }}</h2>
            <ul class="mt-3 space-y-2 text-sm leading-6 text-neutral-600 dark:text-neutral-300">
              <li class="flex gap-2">
                <span class="mt-2 size-1.5 shrink-0 rounded-full bg-neutral-300 dark:bg-neutral-600" />
                <span>{{ $t('forum.create.guide.search') }}</span>
              </li>
              <li class="flex gap-2">
                <span class="mt-2 size-1.5 shrink-0 rounded-full bg-neutral-300 dark:bg-neutral-600" />
                <span>{{ $t('forum.create.guide.titleTip') }}</span>
              </li>
              <li class="flex gap-2">
                <span class="mt-2 size-1.5 shrink-0 rounded-full bg-neutral-300 dark:bg-neutral-600" />
                <span>{{ $t('forum.create.guide.kindness') }}</span>
              </li>
              <li class="flex gap-2 rounded-lg bg-amber-50/80 px-2.5 py-2 text-amber-800 dark:bg-amber-950/40 dark:text-amber-200">
                <UIcon name="i-lucide-triangle-alert" class="mt-1 size-4 shrink-0" />
                <span>{{ $t('forum.create.guide.finality') }}</span>
              </li>
            </ul>
          </section>

          <section class="app-card p-3.5">
            <dl class="space-y-2 text-sm">
              <div class="flex items-center justify-between gap-3">
                <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('forum.create.summary.subjectLength') }}</dt>
                <dd class="font-medium tabular-nums text-neutral-950 dark:text-white">{{ numberFormatter.format(form.subject.trim().length) }}</dd>
              </div>
              <div class="flex items-center justify-between gap-3">
                <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('forum.create.summary.content') }}</dt>
                <dd class="font-medium tabular-nums text-neutral-950 dark:text-white">{{ numberFormatter.format(form.content.trim().length) }}</dd>
              </div>
            </dl>
          </section>
        </aside>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import { useForum, type ForumNode, type ForumNodeCategory } from '~/composables/useForum'
import { localizeI18nName } from '~/utils/format'

type EditorMode = 'write' | 'preview'

interface ForumNodeWithCategory {
  category: ForumNodeCategory
  node: ForumNode
}

definePageMeta({
  middleware: 'auth'
})

const { t, locale } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const toast = useToast()
const forum = useForum()
const { hasPermission } = useAuth()

const categories = ref<ForumNodeCategory[]>([])
const nodesPending = ref(true)
const nodesError = ref('')
const pending = ref(false)
const submittedSuccessfully = ref(false)
const selectedCategoryId = ref(0)
const editorMode = ref<EditorMode>('write')
const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))

const form = reactive({
  nodeId: String(readNodeIdQuery()),
  subject: '',
  content: ''
})

const isDirty = computed(() => !submittedSuccessfully.value && (form.subject.trim().length > 0 || form.content.trim().length > 0))
const flatNodeItems = computed<ForumNodeWithCategory[]>(() => {
  return categories.value.flatMap((category) => category.nodes.map((node) => ({ category, node })))
})
const selectedNodeItem = computed(() => {
  return flatNodeItems.value.find((item) => item.node.id === Number(form.nodeId)) || null
})
const selectedCategory = computed(() => {
  return categories.value.find((category) => category.id === selectedCategoryId.value)
    || selectedNodeItem.value?.category
    || categories.value[0]
    || null
})
const selectedCategoryNodes = computed(() => selectedCategory.value?.nodes || [])
const categoryOptions = computed(() => categories.value.map(category => ({ value: category.id, label: categoryDisplayName(category) })))
const nodeOptions = computed(() => {
  if (selectedCategoryNodes.value.length === 0) {
    return [{ value: '0', label: t('forum.create.fields.nodePlaceholder') }]
  }
  return selectedCategoryNodes.value.map(node => ({ value: String(node.id), label: nodeDisplayName(node) }))
})
const canCreateTopic = computed(() => hasPermission(Permission.ForumTopicCreate))
const canSubmit = computed(() => {
  return canCreateTopic.value && Number(form.nodeId) > 0 && form.subject.trim().length >= 2 && form.content.trim().length >= 2 && !pending.value
})
const submitDisabledReason = computed(() => {
  if (pending.value || !canCreateTopic.value) return ''
  if (Number(form.nodeId) <= 0) return t('forum.detail.edit.errors.nodeRequired')
  if (form.subject.trim().length < 2) return t('forum.detail.edit.errors.subjectTooShort')
  if (form.content.trim().length < 2) return t('forum.detail.edit.errors.contentTooShort')
  return ''
})

useHead(() => ({
  title: t('forum.create.metaTitle')
}))

onMounted(() => {
  void loadNodes()
  if (import.meta.client) window.addEventListener('beforeunload', handleBeforeUnload)
})

onBeforeUnmount(() => {
  if (import.meta.client) window.removeEventListener('beforeunload', handleBeforeUnload)
})

onBeforeRouteLeave(() => {
  if (!isDirty.value) return true
  return window.confirm(t('forum.detail.edit.leaveConfirm'))
})

function handleBeforeUnload(event: BeforeUnloadEvent) {
  if (!isDirty.value) return
  event.preventDefault()
  event.returnValue = ''
}

function readNodeIdQuery() {
  const raw = Array.isArray(route.query.nodeId) ? route.query.nodeId[0] : route.query.nodeId
  const parsed = Number(raw)
  return Number.isInteger(parsed) && parsed > 0 ? parsed : 0
}

async function loadNodes() {
  nodesPending.value = true
  nodesError.value = ''
  try {
    const data = await forum.listNodes({ scope: 'create' })
    categories.value = (data.list || []).filter((category) => category.nodes.length > 0)
    resolveSelectedNode()
  } catch (error) {
    categories.value = []
    selectedCategoryId.value = 0
    form.nodeId = '0'
    nodesError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    nodesPending.value = false
  }
}

function resolveSelectedNode() {
  const matched = selectedNodeItem.value
  if (matched) {
    selectedCategoryId.value = matched.category.id
    return
  }

  const firstCategory = categories.value[0]
  selectedCategoryId.value = firstCategory?.id || 0
  form.nodeId = String(firstCategory?.nodes[0]?.id || 0)
}

function handleCategoryChange() {
  if (pending.value) return

  const category = categories.value.find((item) => item.id === selectedCategoryId.value)
  if (!category) {
    form.nodeId = '0'
    return
  }

  const currentNodeInCategory = category.nodes.some((node) => node.id === Number(form.nodeId))
  if (!currentNodeInCategory) {
    form.nodeId = String(category.nodes[0]?.id || 0)
  }
}

function changeCategory(value: unknown) {
  selectedCategoryId.value = Number(value || 0)
  handleCategoryChange()
}

async function handleSubmit() {
  if (!canSubmit.value) {
    if (!canCreateTopic.value) {
      toast.add({
        title: t('common.noPermission'),
        color: 'error',
        icon: 'i-lucide-circle-alert'
      })
    }
    return
  }

  pending.value = true
  try {
    const out = await forum.createTopic({
      nodeId: Number(form.nodeId),
      subject: form.subject.trim(),
      content: form.content.trim()
    })
    submittedSuccessfully.value = true
    toast.add({
      title: t('forum.create.success', { id: out.id }),
      color: 'success',
      icon: 'i-lucide-circle-check'
    })
    await navigateTo(localePath(`/forum/topics/${out.id}`))
  } catch (error) {
    toast.add({
      title: error instanceof ApiError ? error.message : t('common.requestFailed'),
      color: 'error',
      icon: 'i-lucide-circle-alert'
    })
  } finally {
    pending.value = false
  }
}

function categoryDisplayName(category: ForumNodeCategory) {
  return localizeI18nName(category.nameI18n, locale.value, t('forum.fallback.category'))
}

function nodeDisplayName(node: ForumNode) {
  return localizeI18nName(node.nameI18n, locale.value, node.slug || `#${node.id}`)
}
</script>

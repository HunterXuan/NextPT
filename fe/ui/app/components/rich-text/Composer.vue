<template>
  <component :is="asForm ? 'form' : 'div'" class="space-y-2.5" @submit.prevent="handleSubmit">
    <div v-if="modeValue === 'write'" class="space-y-1.5">
      <div class="flex flex-wrap items-center gap-0.5">
        <UTooltip
          v-for="action in toolbarActions"
          :key="action.key"
          :text="action.label"
          :content="{ side: 'top', sideOffset: 6 }"
          :delay-duration="300"
        >
          <UButton
            type="button"
            color="neutral"
            variant="ghost"
            size="xs"
            :icon="action.icon"
            class="size-7 justify-center p-0 text-neutral-500 hover:text-neutral-900 dark:text-neutral-400 dark:hover:text-white"
            :aria-label="action.label"
            :disabled="disabled"
            @click="applyFormat(action)"
          />
        </UTooltip>
      </div>
      <UTextarea
        ref="textareaComponent"
        v-model="contentValue"
        class="w-full"
        :rows="rows"
        :placeholder="placeholder"
        :disabled="disabled"
        @keydown.meta.enter.prevent="handleShortcutSubmit"
        @keydown.ctrl.enter.prevent="handleShortcutSubmit"
      />
    </div>
    <div v-else class="min-h-28 rounded-md border border-neutral-200 bg-neutral-50 px-3 py-2.5 dark:border-neutral-800 dark:bg-neutral-950">
      <div v-if="renderedPreview" class="rich-text rich-text-compact" v-html="renderedPreview" />
      <p v-else class="text-sm text-neutral-500 dark:text-neutral-400">{{ previewEmpty }}</p>
    </div>

    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div class="inline-flex w-fit items-center rounded-lg border border-neutral-200/80 bg-neutral-100/75 p-0.5 dark:border-neutral-800 dark:bg-neutral-900/75">
        <button
          type="button"
          class="inline-flex h-7 items-center rounded-md px-2.5 text-xs font-medium transition-colors"
          :class="modeValue === 'write'
            ? 'bg-white text-neutral-950 shadow-xs dark:bg-neutral-800 dark:text-white'
            : 'text-neutral-500 hover:text-neutral-900 dark:text-neutral-400 dark:hover:text-white'"
          @click="modeValue = 'write'"
        >
          {{ writeLabel }}
        </button>
        <button
          type="button"
          class="inline-flex h-7 items-center rounded-md px-2.5 text-xs font-medium transition-colors"
          :class="modeValue === 'preview'
            ? 'bg-white text-neutral-950 shadow-xs dark:bg-neutral-800 dark:text-white'
            : 'text-neutral-500 hover:text-neutral-900 dark:text-neutral-400 dark:hover:text-white'"
          @click="modeValue = 'preview'"
        >
          {{ previewLabel }}
        </button>
      </div>
      <div v-if="showActions" class="flex items-center justify-end gap-3">
        <span v-if="lockedText" class="text-xs text-neutral-500 dark:text-neutral-400">
          {{ lockedText }}
        </span>
        <slot name="actions">
          <UTooltip
            v-if="submitDisabledText"
            :text="submitDisabledText"
            :content="{ side: 'top', sideOffset: 8 }"
            :delay-duration="120"
          >
            <span class="inline-flex">
              <UButton type="submit" color="primary" size="sm" :icon="submitIcon" :loading="pending" :disabled="submitDisabled">
                {{ submitLabel }}
              </UButton>
            </span>
          </UTooltip>
          <UButton v-else type="submit" color="primary" size="sm" :icon="submitIcon" :loading="pending" :disabled="submitDisabled">
            {{ submitLabel }}
          </UButton>
        </slot>
      </div>
    </div>
  </component>
</template>

<script setup lang="ts">
import { renderUserMarkdown } from '~/utils/richText'

type EditorMode = 'write' | 'preview'

const props = withDefaults(defineProps<{
  modelValue: string
  mode: EditorMode
  rows?: number
  placeholder?: string
  disabled?: boolean
  pending?: boolean
  submitDisabled?: boolean
  asForm?: boolean
  showActions?: boolean
  submitLabel: string
  submitIcon?: string
  writeLabel: string
  previewLabel: string
  previewEmpty: string
  lockedText?: string
  submitDisabledText?: string
}>(), {
  rows: 4,
  placeholder: '',
  disabled: false,
  pending: false,
  submitDisabled: false,
  asForm: true,
  showActions: true,
  submitIcon: 'i-lucide-send',
  lockedText: '',
  submitDisabledText: ''
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'update:mode': [value: EditorMode]
  submit: []
}>()

const { t } = useI18n()
const textareaComponent = useTemplateRef<{ textareaRef?: HTMLTextAreaElement | null }>('textareaComponent')

interface ToolbarAction {
  key: string
  icon: string
  label: string
  prefix: string
  suffix?: string
  placeholder: string
  block?: boolean
}

const toolbarActions = computed<ToolbarAction[]>(() => [
  { key: 'bold', icon: 'i-lucide-bold', label: t('common.editor.toolbar.bold'), prefix: '**', suffix: '**', placeholder: t('common.editor.toolbar.bold') },
  { key: 'italic', icon: 'i-lucide-italic', label: t('common.editor.toolbar.italic'), prefix: '*', suffix: '*', placeholder: t('common.editor.toolbar.italic') },
  { key: 'quote', icon: 'i-lucide-quote', label: t('common.editor.toolbar.quote'), prefix: '> ', placeholder: t('common.editor.toolbar.quote'), block: true },
  { key: 'code', icon: 'i-lucide-code', label: t('common.editor.toolbar.code'), prefix: '`', suffix: '`', placeholder: 'code' },
  { key: 'codeblock', icon: 'i-lucide-square-code', label: t('common.editor.toolbar.codeBlock'), prefix: '```\n', suffix: '\n```', placeholder: 'code', block: true },
  { key: 'link', icon: 'i-lucide-link', label: t('common.editor.toolbar.link'), prefix: '[', suffix: '](https://)', placeholder: t('common.editor.toolbar.link') },
  { key: 'image', icon: 'i-lucide-image', label: t('common.editor.toolbar.image'), prefix: '![](', suffix: ')', placeholder: 'https://' }
])

const contentValue = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
})

const modeValue = computed({
  get: () => props.mode,
  set: (value) => emit('update:mode', value)
})

const renderedPreview = computed(() => renderUserMarkdown(contentValue.value || '').trim())

function applyFormat(action: ToolbarAction) {
  if (props.disabled) return
  const el = textareaComponent.value?.textareaRef
  const current = contentValue.value || ''
  const start = el ? el.selectionStart : current.length
  const end = el ? el.selectionEnd : current.length
  const selected = current.slice(start, end)
  const inner = selected || action.placeholder
  const needsLeadingNewline = action.block && start > 0 && current[start - 1] !== '\n'
  const leading = needsLeadingNewline ? '\n' : ''
  const suffix = action.suffix || ''
  const inserted = `${leading}${action.prefix}${inner}${suffix}`
  contentValue.value = `${current.slice(0, start)}${inserted}${current.slice(end)}`

  const selectionStart = start + leading.length + action.prefix.length
  const selectionEnd = selectionStart + inner.length
  void nextTick(() => {
    const target = textareaComponent.value?.textareaRef
    if (!target) return
    target.focus()
    target.setSelectionRange(selectionStart, selectionEnd)
  })
}

function handleSubmit() {
  if (props.asForm) {
    emit('submit')
  }
}

function handleShortcutSubmit() {
  if (props.disabled || props.pending || props.submitDisabled) return
  if (props.asForm) {
    emit('submit')
    return
  }
  const form = textareaComponent.value?.textareaRef?.closest('form')
  form?.requestSubmit()
}

function focus(options?: FocusOptions) {
  textareaComponent.value?.textareaRef?.focus(options)
}

defineExpose({ focus })
</script>

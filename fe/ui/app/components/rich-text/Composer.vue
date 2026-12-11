<template>
  <component :is="asForm ? 'form' : 'div'" class="space-y-3" @submit.prevent="handleSubmit">
    <UTextarea
      v-if="modeValue === 'write'"
      v-model="contentValue"
      class="w-full"
      :rows="rows"
      :placeholder="placeholder"
      :disabled="disabled"
    />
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

const contentValue = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
})

const modeValue = computed({
  get: () => props.mode,
  set: (value) => emit('update:mode', value)
})

const renderedPreview = computed(() => renderUserMarkdown(contentValue.value || '').trim())

function handleSubmit() {
  if (props.asForm) {
    emit('submit')
  }
}
</script>

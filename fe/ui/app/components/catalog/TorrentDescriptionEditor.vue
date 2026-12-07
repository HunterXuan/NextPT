<template>
  <UFormField :label="t('catalog.torrents.upload.fields.description')">
    <UTextarea
      v-if="descriptionMode === 'write'"
      :model-value="modelValue"
      class="w-full"
      :rows="rows"
      :disabled="disabled"
      @update:model-value="emit('update:modelValue', String($event || ''))"
    />
    <div v-else class="min-h-72 rounded-md border border-neutral-200 bg-neutral-50 px-3 py-2.5 dark:border-neutral-800 dark:bg-neutral-950">
      <div v-if="renderedDescriptionPreview" class="rich-text" v-html="renderedDescriptionPreview" />
      <p v-else class="text-sm text-neutral-500 dark:text-neutral-400">{{ t('catalog.torrents.upload.preview.empty') }}</p>
    </div>

    <div class="mt-3 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div :class="SEGMENTED_TRACK_CLASS">
        <button
          type="button"
          :class="segmentedItemClass(descriptionMode === 'write')"
          @click="descriptionMode = 'write'"
        >
          {{ t('catalog.torrents.upload.preview.write') }}
        </button>
        <button
          type="button"
          :class="segmentedItemClass(descriptionMode === 'preview')"
          @click="descriptionMode = 'preview'"
        >
          {{ t('catalog.torrents.upload.preview.preview') }}
        </button>
      </div>
      <span class="text-xs text-neutral-500 dark:text-neutral-400">
        {{ t('catalog.torrents.upload.summary.descriptionLength', { count: numberFormatter.format(modelValue.trim().length) }) }}
      </span>
    </div>
  </UFormField>
</template>

<script setup lang="ts">
import { SEGMENTED_TRACK_CLASS, segmentedItemClass } from '~/utils/segmented'
import { renderUserMarkdown } from '~/utils/richText'

type DescriptionMode = 'write' | 'preview'

const props = withDefaults(defineProps<{
  modelValue: string
  disabled?: boolean
  rows?: number
}>(), {
  disabled: false,
  rows: 12
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const { t, locale } = useI18n()
const descriptionMode = ref<DescriptionMode>('write')
const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const renderedDescriptionPreview = computed(() => renderUserMarkdown(props.modelValue).trim())
</script>

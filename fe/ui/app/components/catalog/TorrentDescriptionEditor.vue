<template>
  <UFormField :label="t('catalog.torrents.upload.fields.description')">
    <RichTextComposer
      :model-value="modelValue"
      v-model:mode="descriptionMode"
      :as-form="false"
      :rows="rows"
      :disabled="disabled"
      :submit-label="t('common.save')"
      :write-label="t('catalog.torrents.upload.preview.write')"
      :preview-label="t('catalog.torrents.upload.preview.preview')"
      :preview-empty="t('catalog.torrents.upload.preview.empty')"
      @update:model-value="emit('update:modelValue', $event)"
    >
      <template #actions>
        <span class="text-xs tabular-nums text-neutral-500 dark:text-neutral-400">
          {{ t('catalog.torrents.upload.summary.descriptionLength', { count: numberFormatter.format(modelValue.trim().length) }) }}
        </span>
      </template>
    </RichTextComposer>
  </UFormField>
</template>

<script setup lang="ts">
type DescriptionMode = 'write' | 'preview'

withDefaults(defineProps<{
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
</script>

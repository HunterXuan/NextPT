<template>
  <div class="space-y-3">
    <p class="text-xs leading-5 text-neutral-500 dark:text-neutral-400">
      {{ $t('admin.site.configs.background.hint') }}
    </p>

    <section class="overflow-hidden rounded-md border border-neutral-200 dark:border-neutral-800">
      <header class="flex flex-col gap-2 border-b border-neutral-200 bg-neutral-50 px-3 py-2.5 sm:flex-row sm:items-center sm:justify-between dark:border-neutral-800 dark:bg-neutral-950/60">
        <div class="min-w-0">
          <h3 class="text-sm font-semibold text-neutral-950 dark:text-white">
            {{ $t('admin.site.configs.background.enabled') }}
          </h3>
          <p class="mt-0.5 text-xs text-neutral-500 dark:text-neutral-400">
            {{ $t('admin.site.configs.background.enabledHint') }}
          </p>
        </div>
        <USwitch v-model="state.enabled" class="shrink-0" :disabled="disabled" />
      </header>

      <div class="space-y-4 p-3">
        <UFormField
          :label="$t('admin.site.configs.background.image')"
          :description="$t('admin.site.configs.background.imageHint')"
        >
          <UInput
            v-model="state.image"
            class="w-full"
            size="lg"
            type="url"
            placeholder="https://example.com/background.jpg"
            :disabled="disabled"
            @update:model-value="imageError = false"
          />
        </UFormField>

        <UFormField
          :label="$t('admin.site.configs.background.darkImage')"
          :description="$t('admin.site.configs.background.darkImageHint')"
        >
          <UInput
            v-model="state.darkImage"
            class="w-full"
            size="lg"
            type="url"
            placeholder="https://example.com/background-dark.jpg"
            :disabled="disabled"
            @update:model-value="darkImageError = false"
          />
        </UFormField>

        <UFormField
          :label="$t('admin.site.configs.background.defaultSurface')"
          :description="$t('admin.site.configs.background.defaultSurfaceHint')"
        >
          <div class="mt-1 grid grid-cols-2 gap-2 sm:grid-cols-4" role="radiogroup">
            <button
              v-for="option in surfaceOptions"
              :key="option.value"
              type="button"
              role="radio"
              :aria-checked="state.defaultSurface === option.value"
              :disabled="disabled"
              class="flex items-center justify-center gap-1.5 rounded-md border px-3 py-2 text-sm font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-60"
              :class="state.defaultSurface === option.value
                ? 'border-indigo-500 bg-indigo-50 text-indigo-700 dark:border-indigo-400 dark:bg-indigo-950/40 dark:text-indigo-200'
                : 'border-neutral-200 bg-white text-neutral-700 hover:bg-neutral-50 dark:border-neutral-700 dark:bg-neutral-950 dark:text-neutral-200 dark:hover:bg-neutral-900'"
              @click="state.defaultSurface = option.value"
            >
              <UIcon :name="option.icon" class="size-3.5 shrink-0" />
              <span>{{ $t(`appearance.background.surfaces.${option.value}`) }}</span>
            </button>
          </div>
        </UFormField>

        <div class="grid gap-3 sm:grid-cols-2">
          <div>
            <p class="mb-1.5 text-xs font-medium text-neutral-500 dark:text-neutral-400">
              {{ $t('admin.site.configs.background.previewLight') }}
            </p>
            <div class="relative aspect-[16/9] overflow-hidden rounded-md border border-neutral-200 bg-neutral-100 dark:border-neutral-800 dark:bg-neutral-950">
              <img
                v-if="trimmedImage && !imageError"
                :src="trimmedImage"
                alt=""
                referrerpolicy="no-referrer"
                class="h-full w-full object-cover object-center"
                @error="imageError = true"
              >
              <div v-else class="flex h-full items-center justify-center gap-2 px-3 text-center text-xs text-neutral-400 dark:text-neutral-500">
                <UIcon name="i-lucide-image" class="size-4 shrink-0" />
                <span>{{ $t('admin.site.configs.background.imagePlaceholder') }}</span>
              </div>
            </div>
          </div>

          <div>
            <p class="mb-1.5 text-xs font-medium text-neutral-500 dark:text-neutral-400">
              {{ $t('admin.site.configs.background.previewDark') }}
            </p>
            <div class="relative aspect-[16/9] overflow-hidden rounded-md border border-neutral-200 bg-neutral-900 dark:border-neutral-800 dark:bg-neutral-950">
              <img
                v-if="effectiveDarkPreviewUrl && !effectiveDarkPreviewError"
                :src="effectiveDarkPreviewUrl"
                alt=""
                referrerpolicy="no-referrer"
                class="h-full w-full object-cover object-center"
                :class="trimmedDarkImage ? '' : 'brightness-[0.72]'"
                @error="onDarkPreviewError"
              >
              <div v-else class="flex h-full items-center justify-center gap-2 px-3 text-center text-xs text-neutral-400 dark:text-neutral-500">
                <UIcon name="i-lucide-moon" class="size-4 shrink-0" />
                <span>{{ $t('admin.site.configs.background.darkImagePlaceholder') }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import type { SiteBackgroundSurface } from '~/composables/useSiteBackground'

interface BackgroundFormState {
  enabled: boolean
  image: string
  darkImage: string
  defaultSurface: SiteBackgroundSurface
}

interface ValidationResult {
  valid: boolean
  value?: unknown
  message?: string
}

const surfaceOptions: Array<{ value: SiteBackgroundSurface; icon: string }> = [
  { value: 'solid', icon: 'i-lucide-square' },
  { value: 'soft', icon: 'i-lucide-cloud' },
  { value: 'balanced', icon: 'i-lucide-layers' },
  { value: 'glass', icon: 'i-lucide-sparkles' }
]

const props = withDefaults(defineProps<{
  modelValue: unknown
  disabled?: boolean
}>(), {
  disabled: false
})

const emit = defineEmits<{
  'update:modelValue': [value: unknown]
}>()

const { t } = useI18n()
const state = reactive<BackgroundFormState>({
  enabled: false,
  image: '',
  darkImage: '',
  defaultSurface: 'solid'
})
const imageError = ref(false)
const darkImageError = ref(false)
let resetting = false
let lastEmittedSnapshot = ''

const trimmedImage = computed(() => state.image.trim())
const trimmedDarkImage = computed(() => state.darkImage.trim())
const effectiveDarkPreviewUrl = computed(() => trimmedDarkImage.value || trimmedImage.value)
const effectiveDarkPreviewError = computed(() => trimmedDarkImage.value ? darkImageError.value : imageError.value)

watch(() => props.modelValue, resetFromModelValue, { deep: true, immediate: true })
watch(state, emitValue, { deep: true })

function isSurface(value: unknown): value is SiteBackgroundSurface {
  return value === 'solid' || value === 'soft' || value === 'balanced' || value === 'glass'
}

function resetFromModelValue() {
  const snapshot = JSON.stringify(props.modelValue)
  if (snapshot === lastEmittedSnapshot) return

  const value = props.modelValue && typeof props.modelValue === 'object' && !Array.isArray(props.modelValue)
    ? props.modelValue as Record<string, unknown>
    : {}
  resetting = true
  state.enabled = Boolean(value.enabled)
  state.image = String(value.image || '').trim()
  state.darkImage = String(value.darkImage || '').trim()
  state.defaultSurface = isSurface(value.defaultSurface) ? value.defaultSurface : 'solid'
  imageError.value = false
  darkImageError.value = false
  nextTick(() => { resetting = false })
}

function emitValue() {
  if (resetting) return
  const value = buildValue()
  lastEmittedSnapshot = JSON.stringify(value)
  emit('update:modelValue', value)
}

function buildValue(): BackgroundFormState {
  return {
    enabled: state.enabled,
    image: state.image.trim(),
    darkImage: state.darkImage.trim(),
    defaultSurface: isSurface(state.defaultSurface) ? state.defaultSurface : 'solid'
  }
}

function isAllowedUrl(value: string) {
  if (value.startsWith('/') && !value.startsWith('//')) return true
  try {
    const parsed = new URL(value)
    return parsed.protocol === 'http:' || parsed.protocol === 'https:'
  } catch {
    return false
  }
}

function onDarkPreviewError() {
  if (trimmedDarkImage.value) {
    darkImageError.value = true
  } else {
    imageError.value = true
  }
}

function validate(): ValidationResult {
  const value = buildValue()
  if (!isSurface(value.defaultSurface)) {
    return { valid: false, message: t('admin.site.configs.background.errors.defaultSurface') }
  }
  if (value.enabled && !value.image) {
    return { valid: false, message: t('admin.site.configs.background.errors.imageRequired') }
  }
  if (value.image && !isAllowedUrl(value.image)) {
    return { valid: false, message: t('admin.site.configs.background.errors.image') }
  }
  if (value.darkImage && !isAllowedUrl(value.darkImage)) {
    return { valid: false, message: t('admin.site.configs.background.errors.darkImage') }
  }
  return { valid: true, value }
}

defineExpose({ validate })
</script>

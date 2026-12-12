<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition duration-150 ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition duration-120 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="open && currentImage"
        class="fixed inset-0 z-[100] flex flex-col bg-neutral-950/90 backdrop-blur-xs"
        role="dialog"
        aria-modal="true"
        :aria-label="currentImage.alt || $t('common.imagePreview')"
        @click.self="close"
      >
        <div class="flex shrink-0 items-center justify-between gap-3 px-4 py-3 text-white/90">
          <div class="flex min-w-0 items-center gap-2.5 text-xs">
            <span v-if="images.length > 1" class="rounded-full bg-white/10 px-2.5 py-0.5 font-medium tabular-nums">
              {{ currentIndex + 1 }} / {{ images.length }}
            </span>
            <span v-if="currentImage.alt" class="truncate text-white/70">{{ currentImage.alt }}</span>
          </div>
          <div class="flex shrink-0 items-center gap-1.5">
            <a
              :href="currentImage.src"
              target="_blank"
              rel="noopener noreferrer"
              class="inline-flex size-8 items-center justify-center rounded-lg bg-white/10 text-white/90 transition hover:bg-white/20"
              :title="$t('common.openOriginal')"
              :aria-label="$t('common.openOriginal')"
            >
              <UIcon name="i-lucide-external-link" class="size-4" />
            </a>
            <button
              type="button"
              class="inline-flex size-8 items-center justify-center rounded-lg bg-white/10 text-white/90 transition hover:bg-white/20"
              :aria-label="$t('common.close')"
              @click="close"
            >
              <UIcon name="i-lucide-x" class="size-4" />
            </button>
          </div>
        </div>

        <div class="relative flex min-h-0 flex-1 items-center justify-center px-4 pb-6 pt-1" @click.self="close">
          <button
            v-if="images.length > 1"
            type="button"
            class="absolute left-3 z-10 inline-flex size-10 items-center justify-center rounded-full bg-white/12 text-white transition hover:bg-white/25 sm:left-5"
            :aria-label="$t('common.previous')"
            @click.stop="prev"
          >
            <UIcon name="i-lucide-chevron-left" class="size-5" />
          </button>

          <img
            :key="currentImage.src"
            :src="currentImage.src"
            :alt="currentImage.alt"
            class="max-h-[84vh] max-w-[90vw] select-none rounded-lg object-contain shadow-2xl"
            referrerpolicy="no-referrer"
            @click.stop
          >

          <button
            v-if="images.length > 1"
            type="button"
            class="absolute right-3 z-10 inline-flex size-10 items-center justify-center rounded-full bg-white/12 text-white transition hover:bg-white/25 sm:right-5"
            :aria-label="$t('common.next')"
            @click.stop="next"
          >
            <UIcon name="i-lucide-chevron-right" class="size-5" />
          </button>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
interface LightboxImage {
  src: string
  alt: string
}

const open = ref(false)
const images = ref<LightboxImage[]>([])
const currentIndex = ref(0)

const currentImage = computed(() => images.value[currentIndex.value] || null)

function handleDocumentClick(event: MouseEvent) {
  if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
    return
  }

  const target = event.target as HTMLElement | null
  if (!target || target.tagName !== 'IMG') return

  const img = target as HTMLImageElement
  const container = img.closest('.rich-text')
  if (!container || img.closest('a')) return

  const src = img.currentSrc || img.getAttribute('src') || ''
  if (!src) return

  const group: LightboxImage[] = []
  let matchedIndex = 0
  const nodeList = container.querySelectorAll<HTMLImageElement>('img')
  for (const el of nodeList) {
    if (el.closest('a')) continue
    const elSrc = el.currentSrc || el.getAttribute('src') || ''
    if (!elSrc) continue
    if (el === img) matchedIndex = group.length
    group.push({ src: elSrc, alt: el.getAttribute('alt') || '' })
  }

  if (group.length === 0) return

  event.preventDefault()
  images.value = group
  currentIndex.value = matchedIndex
  open.value = true
}

function handleKeydown(event: KeyboardEvent) {
  if (!open.value) return
  if (event.key === 'Escape') {
    event.preventDefault()
    close()
  } else if (event.key === 'ArrowLeft' && images.value.length > 1) {
    event.preventDefault()
    prev()
  } else if (event.key === 'ArrowRight' && images.value.length > 1) {
    event.preventDefault()
    next()
  }
}

function prev() {
  if (images.value.length <= 1) return
  currentIndex.value = (currentIndex.value - 1 + images.value.length) % images.value.length
}

function next() {
  if (images.value.length <= 1) return
  currentIndex.value = (currentIndex.value + 1) % images.value.length
}

function close() {
  open.value = false
}

watch(open, (visible) => {
  if (!import.meta.client) return
  document.body.style.overflow = visible ? 'hidden' : ''
})

onMounted(() => {
  document.addEventListener('click', handleDocumentClick)
  window.addEventListener('keydown', handleKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleDocumentClick)
  window.removeEventListener('keydown', handleKeydown)
  if (import.meta.client) {
    document.body.style.overflow = ''
  }
})
</script>

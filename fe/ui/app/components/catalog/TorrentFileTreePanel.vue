<template>
  <div class="border-t border-neutral-200 bg-white dark:border-neutral-800 dark:bg-neutral-900">
    <div v-if="filesError" class="flex flex-col items-center justify-center px-4 py-10 text-center">
      <UIcon name="i-lucide-circle-alert" class="size-8 text-red-500" />
      <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ filesError }}</p>
      <UButton class="mt-3" color="neutral" variant="outline" size="xs" icon="i-lucide-refresh-cw" @click="() => { void loadFiles(true) }">
        {{ $t('common.retry') }}
      </UButton>
    </div>

    <div v-else-if="fileTree.length === 0" class="px-4 py-10 text-center text-sm text-neutral-500 dark:text-neutral-400">
      {{ $t('catalog.torrents.detail.files.empty') }}
    </div>

    <div v-else class="max-h-[520px] overflow-auto">
      <div
        v-for="row in visibleFileTreeRows"
        :key="row.node.id"
        class="grid min-h-11 gap-2 border-b border-neutral-100 px-3 py-2 text-sm last:border-b-0 sm:grid-cols-[minmax(0,1fr)_120px] sm:items-center sm:px-4 dark:border-neutral-800"
        :class="row.node.id === FILE_TREE_ROOT_ID ? 'bg-neutral-50/70 dark:bg-neutral-950/40' : ''"
      >
        <button
          v-if="row.node.type === 'directory'"
          type="button"
          class="flex min-w-0 items-center gap-2 rounded-md py-1 pr-2 text-left text-neutral-700 transition-colors hover:bg-white dark:text-neutral-200 dark:hover:bg-neutral-950"
          :style="fileTreeIndent(row.depth)"
          :aria-expanded="expandedFileNodeIds.has(row.node.id)"
          :disabled="filesPending"
          @click="toggleFileTreeNode(row.node)"
        >
          <UIcon
            v-if="filesPending && !filesLoaded && row.node.id === FILE_TREE_ROOT_ID"
            name="i-lucide-loader-circle"
            class="size-4 shrink-0 animate-spin text-neutral-400"
          />
          <UIcon
            v-else
            :name="expandedFileNodeIds.has(row.node.id) ? 'i-lucide-chevron-down' : 'i-lucide-chevron-right'"
            class="size-4 shrink-0 text-neutral-400"
          />
          <UIcon
            :name="expandedFileNodeIds.has(row.node.id) ? 'i-lucide-folder-open' : 'i-lucide-folder'"
            class="size-4 shrink-0 text-amber-500"
          />
          <span class="min-w-0 truncate font-medium">{{ row.node.name }}</span>
          <span v-if="row.node.id !== FILE_TREE_ROOT_ID" class="shrink-0 text-xs text-neutral-500 dark:text-neutral-400">
            {{ $t('catalog.torrents.fileCount', { count: numberFormatter.format(row.node.fileCount) }) }}
          </span>
        </button>
        <div
          v-else
          class="flex min-w-0 items-center gap-2 py-1 pr-2 text-neutral-700 dark:text-neutral-200"
          :style="fileTreeIndent(row.depth)"
        >
          <span class="size-4 shrink-0" />
          <UIcon name="i-lucide-file" class="size-4 shrink-0 text-neutral-400" />
          <span class="min-w-0 truncate font-mono text-xs">{{ row.node.name }}</span>
        </div>

        <div v-if="row.node.id === FILE_TREE_ROOT_ID" class="flex items-center justify-end gap-1">
          <UTooltip
            :text="$t('catalog.torrents.detail.files.expandAll')"
            :content="{ side: 'top', sideOffset: 8 }"
            :delay-duration="120"
          >
            <UButton
              color="neutral"
              variant="ghost"
              size="xs"
              icon="i-lucide-folder-open"
              :loading="filesPending"
              :disabled="filesPending || (filesLoaded && allFileTreeExpanded)"
              :aria-label="$t('catalog.torrents.detail.files.expandAll')"
              @click.stop="expandAllFileTree"
            />
          </UTooltip>
          <UTooltip
            :text="$t('catalog.torrents.detail.files.collapseAll')"
            :content="{ side: 'top', sideOffset: 8 }"
            :delay-duration="120"
          >
            <UButton
              color="neutral"
              variant="ghost"
              size="xs"
              icon="i-lucide-folder"
              :disabled="filesPending || expandedFileNodeIds.size === 0"
              :aria-label="$t('catalog.torrents.detail.files.collapseAll')"
              @click.stop="collapseAllFileTree"
            />
          </UTooltip>
        </div>
        <span v-else class="tabular-nums text-neutral-500 sm:text-right dark:text-neutral-400">{{ formatBytes(row.node.size) }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import type { TorrentDetail, TorrentFileItem } from '~/composables/useCatalogTorrents'
import {
  FILE_TREE_ROOT_ID,
  buildFileTree,
  buildFileTreePlaceholder,
  collectFileTreeDirectoryIds,
  flattenFileTree,
  type FileTreeNode
} from '~/utils/fileTree'
import { formatBytes } from '~/utils/format'

const props = defineProps<{
  torrent: TorrentDetail
}>()

const { t, locale } = useI18n()
const catalogTorrents = useCatalogTorrents()

const files = ref<TorrentFileItem[]>([])
const filesLoaded = ref(false)
const filesPending = ref(false)
const filesError = ref('')
const expandedFileNodeIds = ref(new Set<string>())

const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const fileTree = computed(() => (
  filesLoaded.value
    ? buildFileTree(files.value, t('catalog.torrents.detail.files.root'), locale.value)
    : buildFileTreePlaceholder(props.torrent, t('catalog.torrents.detail.files.root'))
))
const fileTreeDirectoryIds = computed(() => collectFileTreeDirectoryIds(fileTree.value))
const hasFileTreeDirectories = computed(() => fileTreeDirectoryIds.value.length > 0)
const allFileTreeExpanded = computed(() => (
  hasFileTreeDirectories.value && fileTreeDirectoryIds.value.every((id) => expandedFileNodeIds.value.has(id))
))
const visibleFileTreeRows = computed(() => flattenFileTree(fileTree.value, expandedFileNodeIds.value))

watch(
  () => props.torrent.id,
  () => {
    files.value = []
    filesLoaded.value = false
    filesError.value = ''
    expandedFileNodeIds.value = new Set()
    void loadFiles(true)
  },
  { immediate: true }
)

async function loadFiles(expandRoot = false) {
  const id = props.torrent.id
  if (id <= 0 || filesPending.value) return false
  if (filesLoaded.value) {
    if (expandRoot) {
      const next = new Set(expandedFileNodeIds.value)
      next.add(FILE_TREE_ROOT_ID)
      expandedFileNodeIds.value = next
    }
    return true
  }

  filesPending.value = true
  filesError.value = ''
  try {
    const data = await catalogTorrents.listFiles(id)
    if (id !== props.torrent.id) return false
    files.value = data.list || []
    filesLoaded.value = true

    if (expandRoot) {
      const next = new Set(expandedFileNodeIds.value)
      next.add(FILE_TREE_ROOT_ID)
      expandedFileNodeIds.value = next
    }
    return true
  } catch (error) {
    if (id !== props.torrent.id) return false
    filesError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
    return false
  } finally {
    filesPending.value = false
  }
}

async function toggleFileTreeNode(node: FileTreeNode) {
  if (node.type !== 'directory') return
  if (!filesLoaded.value) {
    await loadFiles(true)
    return
  }

  const next = new Set(expandedFileNodeIds.value)
  if (next.has(node.id)) {
    next.delete(node.id)
  } else {
    next.add(node.id)
  }
  expandedFileNodeIds.value = next
}

async function expandAllFileTree() {
  if (!filesLoaded.value) {
    const loaded = await loadFiles()
    if (!loaded) return
  }
  expandedFileNodeIds.value = new Set(fileTreeDirectoryIds.value)
}

function collapseAllFileTree() {
  expandedFileNodeIds.value = new Set()
}

function fileTreeIndent(depth: number) {
  return {
    paddingLeft: `${8 + Math.min(depth, 8) * 16}px`
  }
}
</script>

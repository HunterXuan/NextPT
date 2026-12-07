<template>
  <div class="border-t border-neutral-200 bg-white dark:border-neutral-800 dark:bg-neutral-900">
    <div v-if="view === 'completed'" class="px-4 py-3">
      <div v-if="completionsError" class="flex flex-col items-center justify-center py-6 text-center">
        <UIcon name="i-lucide-circle-alert" class="size-7 text-red-500" />
        <p class="mt-2 text-sm font-medium text-neutral-950 dark:text-white">{{ completionsError }}</p>
        <UButton class="mt-3" color="neutral" variant="outline" size="xs" icon="i-lucide-refresh-cw" @click="loadCompletionsPage(completionPage)">
          {{ $t('common.retry') }}
        </UButton>
      </div>
      <div v-else-if="completionsPending && !completionsLoaded" class="space-y-2 py-2">
        <div v-for="item in 3" :key="item" class="h-12 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
      </div>
      <p v-else-if="completions.length === 0" class="py-5 text-center text-sm text-neutral-500 dark:text-neutral-400">
        {{ $t('catalog.torrents.detail.peers.noCompletions') }}
      </p>
      <div v-else class="max-h-80 divide-y divide-neutral-100 overflow-auto dark:divide-neutral-800">
        <div v-for="item in completions" :key="`${item.user?.id || 0}-${item.completedAt}`" class="grid gap-3 py-3 text-sm sm:grid-cols-[minmax(0,1fr)_180px] sm:items-center">
          <div class="min-w-0">
            <IamUserPopover :user="item.user" :fallback="item.user?.username || '-'" class="truncate font-medium text-neutral-950 dark:text-white" />
            <div class="mt-1 flex flex-wrap gap-x-3 gap-y-0.5 text-xs text-neutral-500 dark:text-neutral-400">
              <span v-if="item.startedAt">{{ $t('catalog.torrents.detail.peers.startedAt') }} {{ formatDateTime(item.startedAt, locale) }}</span>
              <span>{{ $t('catalog.torrents.detail.peers.completedAt') }} {{ formatDateTime(item.completedAt, locale) }}</span>
            </div>
          </div>
          <div class="grid grid-cols-2 gap-2 text-xs tabular-nums sm:text-right">
            <div>
              <p class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.detail.peers.uploaded') }}</p>
              <p class="mt-1 font-medium text-neutral-950 dark:text-white">{{ formatBytes(item.uploaded) }}</p>
            </div>
            <div>
              <p class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.detail.peers.downloaded') }}</p>
              <p class="mt-1 font-medium text-neutral-950 dark:text-white">{{ formatBytes(item.downloaded) }}</p>
            </div>
          </div>
        </div>
      </div>
      <AppPager
        v-if="!completionsError && completionsTotal > completionSize"
        class="mt-3 border-t border-neutral-200 pt-3 dark:border-neutral-800"
        size="xs"
        :page="completionPage"
        :total="completionsTotal"
        :page-size="completionSize"
        :disabled="completionsPending"
        @page-change="loadCompletionsPage"
      />
    </div>

    <div v-else-if="peersError" class="flex flex-col items-center justify-center px-4 py-8 text-center">
      <UIcon name="i-lucide-circle-alert" class="size-7 text-red-500" />
      <p class="mt-2 text-sm font-medium text-neutral-950 dark:text-white">{{ peersError }}</p>
      <UButton class="mt-3" color="neutral" variant="outline" size="xs" icon="i-lucide-refresh-cw" @click="loadPeers(true)">
        {{ $t('common.retry') }}
      </UButton>
    </div>

    <div v-else-if="peersPending && !peersLoaded" class="space-y-2 px-4 py-4">
      <div v-for="item in 3" :key="item" class="h-16 animate-pulse rounded-md bg-neutral-100 dark:bg-neutral-800" />
    </div>

    <div v-else-if="visiblePeers.length === 0" class="px-4 py-8 text-center text-sm text-neutral-500 dark:text-neutral-400">
      {{ $t('catalog.torrents.detail.peers.empty') }}
    </div>

    <div v-else class="max-h-80 divide-y divide-neutral-100 overflow-auto dark:divide-neutral-800">
      <div v-for="peer in visiblePeers" :key="`${peer.user?.id || 0}-${peer.startedAt}-${peer.isSeeder}`" class="grid gap-3 px-4 py-3 text-sm sm:grid-cols-[minmax(0,1fr)_180px] sm:items-center">
        <div class="min-w-0">
          <div class="flex min-w-0 items-center gap-2">
            <IamUserPopover :user="peer.user" :fallback="peerUserName(peer)" class="truncate font-medium text-neutral-950 dark:text-white" />
            <UBadge :color="peer.isSeeder ? 'success' : 'primary'" variant="soft" size="sm">
              {{ peer.isSeeder ? $t('catalog.torrents.detail.peers.seeder') : $t('catalog.torrents.detail.peers.leecher') }}
            </UBadge>
          </div>
          <p class="mt-1 text-xs text-neutral-500 dark:text-neutral-400">{{ formatDateTime(peer.startedAt, locale) }}</p>
        </div>
        <div class="grid grid-cols-2 gap-2 text-xs tabular-nums sm:text-right">
          <div>
            <p class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.detail.peers.uploaded') }}</p>
            <p class="mt-1 font-medium text-neutral-950 dark:text-white">{{ formatBytes(peer.uploaded) }}</p>
          </div>
          <div>
            <p class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.detail.peers.downloaded') }}</p>
            <p class="mt-1 font-medium text-neutral-950 dark:text-white">{{ formatBytes(peer.downloaded) }}</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import type { TorrentCompletionItem, TorrentPeerItem } from '~/composables/useCatalogTorrents'
import { formatBytes, formatDateTime } from '~/utils/format'

export type TorrentPeerView = 'seeders' | 'leechers' | 'completed'

const props = defineProps<{
  torrentId: number
  view: TorrentPeerView
}>()

const { t, locale } = useI18n()
const catalogTorrents = useCatalogTorrents()

const peers = ref<TorrentPeerItem[]>([])
const peersPending = ref(false)
const peersLoaded = ref(false)
const peersError = ref('')

const completions = ref<TorrentCompletionItem[]>([])
const completionPage = ref(1)
const completionSize = 20
const completionsTotal = ref(0)
const completionsPending = ref(false)
const completionsLoaded = ref(false)
const completionsError = ref('')

const visiblePeers = computed(() => {
  if (props.view === 'seeders') return peers.value.filter(item => item.isSeeder)
  if (props.view === 'leechers') return peers.value.filter(item => !item.isSeeder)
  return []
})

watch(
  () => props.torrentId,
  () => {
    peers.value = []
    peersLoaded.value = false
    peersError.value = ''
    completions.value = []
    completionPage.value = 1
    completionsTotal.value = 0
    completionsLoaded.value = false
    completionsError.value = ''
    void loadCurrentView()
  }
)

watch(
  () => props.view,
  () => {
    void loadCurrentView()
  },
  { immediate: true }
)

async function loadCurrentView() {
  if (props.view === 'completed') {
    await loadCompletionsPage(1)
  } else {
    await loadPeers()
  }
}

async function loadPeers(force = false) {
  const id = props.torrentId
  if (id <= 0 || peersPending.value) return
  if (peersLoaded.value && !force) return

  peersPending.value = true
  peersError.value = ''
  try {
    const data = await catalogTorrents.listPeers(id)
    if (id !== props.torrentId) return
    peers.value = data.list || []
    peersLoaded.value = true
  } catch (error) {
    if (id !== props.torrentId) return
    peers.value = []
    peersLoaded.value = false
    peersError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    peersPending.value = false
  }
}

async function loadCompletionsPage(page: number) {
  const id = props.torrentId
  if (id <= 0 || completionsPending.value) return
  completionsPending.value = true
  completionsError.value = ''
  try {
    const data = await catalogTorrents.listCompletions(id, page, completionSize)
    if (id !== props.torrentId) return
    completions.value = data.list || []
    completionsTotal.value = data.total
    completionPage.value = page
    completionsLoaded.value = true
  } catch (error) {
    if (id !== props.torrentId) return
    completionsError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    completionsPending.value = false
  }
}

function peerUserName(peer: TorrentPeerItem) {
  return peer.user?.username || (peer.user?.id > 0 ? `#${peer.user.id}` : '-')
}
</script>

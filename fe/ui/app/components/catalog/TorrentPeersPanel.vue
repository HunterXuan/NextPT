<template>
  <div class="border-t border-neutral-200 bg-white dark:border-neutral-800 dark:bg-neutral-900">
    <!-- Completed List View -->
    <div v-if="view === 'completed'">
      <div v-if="completionsError" class="flex flex-col items-center justify-center px-4 py-6 text-center">
        <UIcon name="i-lucide-circle-alert" class="size-7 text-red-500" />
        <p class="mt-2 text-sm font-medium text-neutral-950 dark:text-white">{{ completionsError }}</p>
        <UButton class="mt-3" color="neutral" variant="outline" size="xs" icon="i-lucide-refresh-cw" @click="loadCompletionsPage(completionPage)">
          {{ $t('common.retry') }}
        </UButton>
      </div>
      <div v-else-if="completionsPending && !completionsLoaded" class="space-y-2 p-4">
        <div v-for="item in 3" :key="item" class="h-10 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
      </div>
      <p v-else-if="completions.length === 0" class="px-4 py-6 text-center text-xs text-neutral-500 dark:text-neutral-400">
        {{ $t('catalog.torrents.detail.peers.noCompletions') }}
      </p>
      <template v-else>
        <div class="hidden grid-cols-[minmax(120px,1.2fr)_88px_88px_72px_96px_96px] items-center gap-2 border-b border-neutral-200/80 bg-neutral-50/80 px-4 py-2 text-[11px] font-semibold text-neutral-500 md:grid dark:border-neutral-800 dark:bg-neutral-950/50 dark:text-neutral-400">
          <span>{{ $t('catalog.torrents.detail.peers.columns.user') }}</span>
          <span class="text-right">{{ $t('catalog.torrents.detail.peers.uploaded') }}</span>
          <span class="text-right">{{ $t('catalog.torrents.detail.peers.downloaded') }}</span>
          <span class="text-right">{{ $t('catalog.torrents.detail.peers.columns.ratio') }}</span>
          <span class="text-right">{{ $t('catalog.torrents.detail.peers.columns.seedTime') }}</span>
          <span class="text-right">{{ $t('catalog.torrents.detail.peers.completedAt') }}</span>
        </div>

        <div class="app-sticky-scroll max-h-80 divide-y divide-neutral-200/70 overflow-y-auto dark:divide-neutral-800/80">
          <div
            v-for="(item, index) in completions"
            :key="`${item.user?.id || 'anon'}-${item.completedAt}-${index}`"
            class="grid gap-2 px-4 py-2.5 text-xs transition-colors even:bg-neutral-50/75 hover:bg-primary/[0.04] md:grid-cols-[minmax(120px,1.2fr)_88px_88px_72px_96px_96px] md:items-center dark:even:bg-neutral-800/25 dark:hover:bg-primary/[0.08]"
            :class="item.isSelf ? 'bg-primary/[0.05] dark:bg-primary/[0.10]' : ''"
          >
            <div class="flex min-w-0 items-center gap-1.5">
              <template v-if="!item.anonymous && item.user?.id">
                <IamUserPopover :user="item.user" :fallback="item.user.username || `#${item.user.id}`" class="truncate font-medium text-neutral-950 dark:text-white" />
                <span v-if="item.isSelf" class="inline-flex h-4.5 shrink-0 items-center rounded-full bg-primary/12 px-1.5 text-[10px] font-semibold text-primary">
                  {{ $t('catalog.torrents.detail.peers.me') }}
                </span>
              </template>
              <span v-else class="inline-flex items-center gap-1.5 text-neutral-500 dark:text-neutral-400">
                <UIcon name="i-lucide-shield" class="size-3.5 shrink-0 opacity-70" />
                <span>{{ $t('catalog.torrents.detail.peers.anonymousUser') }}</span>
              </span>
            </div>

            <div class="grid grid-cols-2 gap-x-4 gap-y-1.5 tabular-nums md:contents">
              <div class="flex items-center justify-between md:justify-end">
                <span class="text-neutral-400 md:hidden">{{ $t('catalog.torrents.detail.peers.uploaded') }}</span>
                <span class="font-medium text-emerald-600 dark:text-emerald-400">{{ formatBytes(item.uploaded) }}</span>
              </div>
              <div class="flex items-center justify-between md:justify-end">
                <span class="text-neutral-400 md:hidden">{{ $t('catalog.torrents.detail.peers.downloaded') }}</span>
                <span class="font-medium text-sky-600 dark:text-sky-400">{{ formatBytes(item.downloaded) }}</span>
              </div>
              <div class="flex items-center justify-between md:justify-end">
                <span class="text-neutral-400 md:hidden">{{ $t('catalog.torrents.detail.peers.columns.ratio') }}</span>
                <span class="font-medium text-neutral-700 dark:text-neutral-200">{{ formatRatio(item.uploaded, item.downloaded) }}</span>
              </div>
              <div class="flex items-center justify-between md:justify-end">
                <span class="text-neutral-400 md:hidden">{{ $t('catalog.torrents.detail.peers.columns.seedTime') }}</span>
                <span class="text-neutral-600 dark:text-neutral-300">{{ formatDuration(item.seedTime) }}</span>
              </div>
              <div class="col-span-2 flex items-center justify-between md:col-span-1 md:justify-end">
                <span class="text-neutral-400 md:hidden">{{ $t('catalog.torrents.detail.peers.completedAt') }}</span>
                <UTooltip :text="formatDateTime(item.completedAt, locale)" :delay-duration="300">
                  <span class="text-neutral-500 dark:text-neutral-400">{{ formatRelativeDateTime(item.completedAt, locale) }}</span>
                </UTooltip>
              </div>
            </div>
          </div>
        </div>

        <AppPager
          v-if="!completionsError && completionsTotal > completionSize"
          class="border-t border-neutral-200/80 px-4 py-2.5 dark:border-neutral-800/80"
          size="xs"
          :page="completionPage"
          :total="completionsTotal"
          :page-size="completionSize"
          :disabled="completionsPending"
          @page-change="loadCompletionsPage"
        />
      </template>
    </div>

    <!-- Active Peers (Seeders / Leechers) View -->
    <div v-else-if="peersError" class="flex flex-col items-center justify-center px-4 py-6 text-center">
      <UIcon name="i-lucide-circle-alert" class="size-7 text-red-500" />
      <p class="mt-2 text-sm font-medium text-neutral-950 dark:text-white">{{ peersError }}</p>
      <UButton class="mt-3" color="neutral" variant="outline" size="xs" icon="i-lucide-refresh-cw" @click="loadPeers(true)">
        {{ $t('common.retry') }}
      </UButton>
    </div>

    <div v-else-if="peersPending && !peersLoaded" class="space-y-2 p-4">
      <div v-for="item in 3" :key="item" class="h-10 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
    </div>

    <div v-else-if="visiblePeers.length === 0" class="px-4 py-6 text-center text-xs text-neutral-500 dark:text-neutral-400">
      {{ $t('catalog.torrents.detail.peers.empty') }}
    </div>

    <template v-else>
      <div class="hidden grid-cols-[minmax(110px,1.1fr)_minmax(100px,1fr)_96px_92px_132px_84px] items-center gap-2 border-b border-neutral-200/80 bg-neutral-50/80 px-4 py-2 text-[11px] font-semibold text-neutral-500 md:grid dark:border-neutral-800 dark:bg-neutral-950/50 dark:text-neutral-400">
        <span>{{ $t('catalog.torrents.detail.peers.columns.user') }}</span>
        <span>{{ $t('catalog.torrents.detail.peers.columns.client') }}</span>
        <span class="text-center">{{ $t('catalog.torrents.detail.peers.columns.network') }}</span>
        <span class="text-center">{{ $t('catalog.torrents.detail.peers.columns.progress') }}</span>
        <span class="text-right">{{ $t('catalog.torrents.detail.peers.columns.transfer') }}</span>
        <span class="text-right">{{ $t('catalog.torrents.detail.peers.columns.lastActive') }}</span>
      </div>

      <div class="app-sticky-scroll max-h-80 divide-y divide-neutral-200/70 overflow-y-auto dark:divide-neutral-800/80">
        <div
          v-for="(peer, index) in visiblePeers"
          :key="`${peer.user?.id || 'anon'}-${peer.startedAt}-${peer.isSeeder}-${index}`"
          class="grid gap-2 px-4 py-2.5 text-xs transition-colors even:bg-neutral-50/75 hover:bg-primary/[0.04] md:grid-cols-[minmax(110px,1.1fr)_minmax(100px,1fr)_96px_92px_132px_84px] md:items-center dark:even:bg-neutral-800/25 dark:hover:bg-primary/[0.08]"
          :class="peer.isSelf ? 'bg-primary/[0.05] dark:bg-primary/[0.10]' : ''"
        >
          <div class="flex min-w-0 items-center gap-1.5">
            <template v-if="!peer.anonymous && peer.user?.id">
              <IamUserPopover :user="peer.user" :fallback="peer.user.username || `#${peer.user.id}`" class="truncate font-medium text-neutral-950 dark:text-white" />
              <span v-if="peer.isSelf" class="inline-flex h-4.5 shrink-0 items-center rounded-full bg-primary/12 px-1.5 text-[10px] font-semibold text-primary">
                {{ $t('catalog.torrents.detail.peers.me') }}
              </span>
            </template>
            <span v-else class="inline-flex items-center gap-1.5 text-neutral-500 dark:text-neutral-400">
              <UIcon name="i-lucide-shield" class="size-3.5 shrink-0 opacity-70" />
              <span>{{ peer.isSeeder ? $t('catalog.torrents.detail.peers.anonymousSeeder') : $t('catalog.torrents.detail.peers.anonymousLeecher') }}</span>
            </span>
          </div>

          <div class="min-w-0 truncate font-mono text-[11px] text-neutral-600 dark:text-neutral-300" :title="peer.agent || '-'">
            {{ peer.agent || '-' }}
          </div>

          <div class="flex items-center gap-1.5 md:justify-center">
            <UTooltip
              :text="peer.isConnectable ? $t('catalog.torrents.detail.peers.connectable') : $t('catalog.torrents.detail.peers.unconnectable')"
              :delay-duration="200"
            >
              <span
                class="inline-block size-2 shrink-0 rounded-full"
                :class="peer.isConnectable ? 'bg-emerald-500' : 'bg-neutral-300 dark:bg-neutral-600'"
              />
            </UTooltip>
            <span class="inline-flex h-4.5 items-center rounded bg-neutral-100 px-1.5 text-[10px] font-medium text-neutral-600 dark:bg-neutral-800 dark:text-neutral-300">
              {{ networkStackLabel(peer) }}
            </span>
          </div>

          <div class="flex items-center gap-2 md:flex-col md:items-stretch md:gap-1">
            <div class="flex items-center justify-between text-[11px] font-semibold tabular-nums">
              <span class="text-neutral-400 md:hidden">{{ $t('catalog.torrents.detail.peers.columns.progress') }}</span>
              <span class="md:mx-auto" :class="peer.isSeeder ? 'text-emerald-600 dark:text-emerald-400' : 'text-sky-600 dark:text-sky-400'">
                {{ formatProgress(peer) }}%
              </span>
            </div>
            <div class="h-1 flex-1 overflow-hidden rounded-full bg-neutral-100 md:flex-none dark:bg-neutral-800">
              <div
                class="h-full rounded-full transition-[width]"
                :class="peer.isSeeder ? 'bg-emerald-500' : 'bg-sky-500'"
                :style="{ width: `${Math.min(100, Math.max(0, Number(peer.progress ?? (peer.isSeeder ? 100 : 0))))}%` }"
              />
            </div>
          </div>

          <div class="flex items-center justify-between gap-2 tabular-nums md:flex-col md:items-end md:gap-0.5">
            <span class="font-medium text-emerald-600 dark:text-emerald-400" :title="$t('catalog.torrents.detail.peers.uploaded')">
              ↑ {{ formatBytes(peer.uploaded) }}
            </span>
            <span class="font-medium text-sky-600 dark:text-sky-400" :title="$t('catalog.torrents.detail.peers.downloaded')">
              ↓ {{ formatBytes(peer.downloaded) }}
            </span>
          </div>

          <div class="flex items-center justify-between md:justify-end">
            <span class="text-neutral-400 md:hidden">{{ $t('catalog.torrents.detail.peers.columns.lastActive') }}</span>
            <UTooltip :text="peerActivityTooltip(peer)" :delay-duration="300">
              <span class="text-neutral-500 dark:text-neutral-400">
                {{ formatRelativeDateTime(peer.lastAction || peer.startedAt, locale) }}
              </span>
            </UTooltip>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import type { TorrentCompletionItem, TorrentPeerItem } from '~/composables/useCatalogTorrents'
import { formatBytes, formatDateTime, formatRelativeDateTime } from '~/utils/format'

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

function networkStackLabel(peer: TorrentPeerItem) {
  if (peer.hasIpv4 && peer.hasIpv6) return t('catalog.torrents.detail.peers.dualStack')
  if (peer.hasIpv6) return 'IPv6'
  if (peer.hasIpv4) return 'IPv4'
  return '-'
}

function formatProgress(peer: TorrentPeerItem) {
  const value = Number(peer.progress ?? (peer.isSeeder ? 100 : 0))
  return Number.isInteger(value) ? String(value) : value.toFixed(1)
}

function formatRatio(uploaded: number, downloaded: number) {
  if (!downloaded || downloaded <= 0) return uploaded > 0 ? '∞' : '-'
  const ratio = uploaded / downloaded
  return Number.isFinite(ratio) ? ratio.toFixed(2) : '-'
}

function formatDuration(seconds?: number) {
  const total = Number(seconds || 0)
  if (!Number.isFinite(total) || total <= 0) return '-'
  const days = Math.floor(total / 86400)
  const hours = Math.floor((total % 86400) / 3600)
  const minutes = Math.floor((total % 3600) / 60)
  if (days > 0) return t('catalog.torrents.detail.peers.durationDaysHours', { days, hours })
  if (hours > 0) return t('catalog.torrents.detail.peers.durationHoursMinutes', { hours, minutes })
  return t('catalog.torrents.detail.peers.durationMinutes', { minutes: Math.max(1, minutes) })
}

function peerActivityTooltip(peer: TorrentPeerItem) {
  const parts: string[] = []
  if (peer.startedAt) parts.push(`${t('catalog.torrents.detail.peers.startedAt')} ${formatDateTime(peer.startedAt, locale.value)}`)
  if (peer.lastAction) parts.push(`${t('catalog.torrents.detail.peers.columns.lastActive')} ${formatDateTime(peer.lastAction, locale.value)}`)
  return parts.join(' · ')
}
</script>

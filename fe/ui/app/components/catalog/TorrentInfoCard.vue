<template>
  <section class="app-card overflow-hidden">
    <div class="flex items-center justify-between gap-3 border-b border-neutral-200/80 px-4 py-3 dark:border-neutral-800/80">
      <div class="flex min-w-0 items-center gap-2">
        <UIcon name="i-lucide-info" class="size-4 shrink-0 text-primary" />
        <h2 class="truncate text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('catalog.torrents.detail.info.title') }}</h2>
      </div>
      <span class="rounded border border-neutral-200 px-2 py-0.5 text-xs font-medium tabular-nums text-neutral-500 dark:border-neutral-700 dark:text-neutral-400">
        #{{ torrent.id }}
      </span>
    </div>

    <div class="px-4 pb-4 pt-1">
      <dl class="divide-y divide-neutral-100 text-sm dark:divide-neutral-800">
      <div class="grid grid-cols-[88px_minmax(0,1fr)] gap-3 py-2.5">
        <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.detail.info.category') }}</dt>
        <dd class="min-w-0 truncate text-right font-medium text-neutral-950 dark:text-white">{{ categoryName }}</dd>
      </div>
      <div class="grid grid-cols-[88px_minmax(0,1fr)] gap-3 py-2.5">
        <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.detail.info.publisher') }}</dt>
        <dd class="min-w-0 truncate text-right font-medium">
          <IamUserPopover
            v-if="publisherUser"
            :user="publisherUser"
            :fallback="ownerInfo.full"
            class="text-neutral-950 dark:text-white"
          />
          <span v-else-if="torrent.anonymous && torrent.owner?.id" class="inline-flex max-w-full items-center justify-end gap-1.5">
            <UBadge color="neutral" variant="soft" size="xs" class="shrink-0">{{ $t('catalog.torrents.anonymous') }}</UBadge>
            <IamUserPopover
              :user="torrent.owner"
              :fallback="torrent.owner.username || `#${torrent.owner.id}`"
              class="truncate text-neutral-950 dark:text-white"
            />
          </span>
          <span v-else class="text-neutral-950 dark:text-white">{{ ownerInfo.full }}</span>
        </dd>
      </div>
      <div class="grid grid-cols-[88px_minmax(0,1fr)] gap-3 py-2.5">
        <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.detail.info.publishedAt') }}</dt>
        <dd class="text-right font-medium tabular-nums text-neutral-950 dark:text-white">{{ formatDateTime(torrent.createdAt, locale) }}</dd>
      </div>
    </dl>

    <div class="grid grid-cols-2 gap-2 border-t border-neutral-100 pt-3 dark:border-neutral-800">
      <UButton
        v-if="canOwnerEdit"
        class="col-span-2"
        color="neutral"
        variant="outline"
        size="sm"
        icon="i-lucide-pen-line"
        block
        :to="localePath(`/catalog/torrents/${torrent.id}/edit`)"
      >
        {{ $t('catalog.torrents.detail.actions.edit') }}
      </UButton>
      <AppPermissionButton
        :permission="Permission.CatalogRequestCreate"
        color="warning"
        variant="soft"
        size="sm"
        icon="i-lucide-refresh-cw"
        class="w-full"
        block
        :disabled="torrent.seeders > 0"
        :to="localePath(`/catalog/requests/create?type=reseed&torrentId=${torrent.id}`)"
        :tooltip="torrent.seeders > 0 ? $t('catalog.torrents.detail.actions.reseedDisabledHint') : $t('catalog.torrents.detail.actions.requestReseed')"
      >
        {{ $t('catalog.torrents.detail.actions.requestReseed') }}
      </AppPermissionButton>
      <UButton
        :color="showReport ? 'error' : 'neutral'"
        :variant="showReport ? 'soft' : 'outline'"
        size="sm"
        icon="i-lucide-flag"
        block
        @click="() => { showReport = !showReport }"
      >
        {{ $t('catalog.torrents.detail.actions.report') }}
      </UButton>
    </div>

    <form v-if="showReport" class="mt-3 grid gap-2 rounded-md border border-neutral-200 bg-neutral-50 p-3 dark:border-neutral-800 dark:bg-neutral-950" @submit.prevent="handleReport">
      <UTextarea v-model="reportReason" :rows="3" :placeholder="$t('catalog.torrents.detail.report.reason')" :disabled="reportPending" />
      <div class="flex flex-wrap items-center justify-between gap-2">
        <p v-if="reportReason.trim().length > 0 && reportReason.trim().length < 5" class="text-xs text-neutral-500 dark:text-neutral-400">
          {{ $t('catalog.subtitles.report.minLengthHint') }}
        </p>
        <span v-else />
        <div class="flex items-center gap-2">
          <UButton color="neutral" variant="ghost" size="xs" type="button" @click="() => { showReport = false }">{{ $t('common.cancel') }}</UButton>
          <UButton color="error" variant="soft" size="xs" type="submit" :loading="reportPending" :disabled="reportReason.trim().length < 5">
            {{ $t('catalog.torrents.detail.report.submit') }}
          </UButton>
        </div>
      </div>
    </form>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import type { TorrentDetail } from '~/composables/useCatalogTorrents'
import { formatTorrentOwner } from '~/utils/catalogPresentation'
import { formatDateTime } from '~/utils/format'

const props = defineProps<{
  torrent: TorrentDetail
  categoryName: string
  canOwnerEdit: boolean
}>()

const { t, locale } = useI18n()
const localePath = useLocalePath()
const toast = useToast()
const catalogTorrents = useCatalogTorrents()

const showReport = ref(false)
const reportReason = ref('')
const reportPending = ref(false)

const ownerInfo = computed(() => formatTorrentOwner(props.torrent, t))
const publisherUser = computed(() => (props.torrent.anonymous ? null : props.torrent.owner || null))

watch(
  () => props.torrent.id,
  () => {
    showReport.value = false
    reportReason.value = ''
  }
)

async function handleReport() {
  if (reportPending.value) return
  const reason = reportReason.value.trim()
  if (reason.length < 5) return

  reportPending.value = true
  try {
    await catalogTorrents.reportTorrent(props.torrent.id, reason)
    showReport.value = false
    reportReason.value = ''
    toast.add({
      title: t('catalog.torrents.detail.report.success'),
      color: 'success',
      icon: 'i-lucide-check-circle'
    })
  } catch (error) {
    toast.add({
      title: error instanceof ApiError ? error.message : t('common.requestFailed'),
      color: 'error',
      icon: 'i-lucide-circle-alert'
    })
  } finally {
    reportPending.value = false
  }
}
</script>

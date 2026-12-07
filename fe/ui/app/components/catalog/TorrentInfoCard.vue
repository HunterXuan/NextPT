<template>
  <section class="app-card p-4">
    <div class="flex items-center justify-between gap-3">
      <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('catalog.torrents.detail.info.title') }}</h2>
      <span class="rounded border border-neutral-200 px-2 py-0.5 text-xs font-medium tabular-nums text-neutral-500 dark:border-neutral-700 dark:text-neutral-400">
        #{{ torrent.id }}
      </span>
    </div>

    <dl class="mt-3 divide-y divide-neutral-100 text-sm dark:divide-neutral-800">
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
          <span v-else class="text-neutral-950 dark:text-white">{{ ownerInfo.full }}</span>
        </dd>
      </div>
      <div class="grid grid-cols-[88px_minmax(0,1fr)] gap-3 py-2.5">
        <dt class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.detail.info.publishedAt') }}</dt>
        <dd class="text-right font-medium tabular-nums text-neutral-950 dark:text-white">{{ formatDateTime(torrent.createdAt, locale) }}</dd>
      </div>
    </dl>

    <div
      class="mt-3 grid gap-2 border-t border-neutral-100 pt-3 dark:border-neutral-800"
      :class="canOwnerEdit ? 'grid-cols-3' : 'grid-cols-2'"
    >
      <UButton
        v-if="canOwnerEdit"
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

<template>
  <details class="app-card group overflow-hidden">
    <summary class="flex cursor-pointer list-none items-center justify-between gap-3 px-4 py-3.5 transition hover:bg-neutral-50 [&::-webkit-details-marker]:hidden dark:hover:bg-neutral-800/60">
      <span class="flex min-w-0 items-center gap-2 text-sm font-semibold text-neutral-950 dark:text-white">
        <UIcon name="i-lucide-settings-2" class="size-4 shrink-0 text-neutral-500 dark:text-neutral-400" />
        {{ $t('catalog.torrents.detail.actions.managementTitle') }}
      </span>
      <UIcon name="i-lucide-chevron-down" class="size-4 shrink-0 text-neutral-400 transition-transform group-open:rotate-180" />
    </summary>

    <div class="border-t border-neutral-100 p-4 dark:border-neutral-800">
      <div class="grid grid-cols-2 gap-2">
        <UButton
          color="neutral"
          variant="outline"
          size="sm"
          icon="i-lucide-pen-line"
          block
          :to="localePath(`/catalog/torrents/${torrent.id}/edit`)"
        >
          {{ $t('catalog.torrents.detail.actions.edit') }}
        </UButton>

        <UPopover
          :open="deleteConfirmOpen"
          :content="{ side: 'top', align: 'end', sideOffset: 8 }"
          :ui="{ content: 'w-64 p-3' }"
          @update:open="setDeleteConfirmOpen"
        >
          <UButton
            color="error"
            variant="soft"
            size="sm"
            icon="i-lucide-trash-2"
            block
            :loading="adminActionPending === 'delete'"
            :disabled="Boolean(adminActionPending)"
          >
            {{ $t('catalog.torrents.detail.actions.adminDelete') }}
          </UButton>

          <template #content="{ close }">
            <div class="space-y-3">
              <div>
                <p class="text-sm font-medium text-neutral-950 dark:text-white">
                  {{ $t('catalog.torrents.detail.actions.confirmAdminDelete') }}
                </p>
                <p class="mt-1 text-xs leading-5 text-neutral-500 dark:text-neutral-400">
                  {{ $t('catalog.torrents.detail.actions.deleteWarning') }}
                </p>
              </div>
              <div class="flex justify-end gap-2">
                <UButton color="neutral" variant="ghost" size="xs" type="button" :disabled="adminActionPending === 'delete'" @click="closeDeleteConfirm(close)">
                  {{ $t('common.cancel') }}
                </UButton>
                <UButton color="error" size="xs" type="button" :loading="adminActionPending === 'delete'" :disabled="adminActionPending === 'delete'" @click="confirmAdminDeleteTorrent(close)">
                  {{ $t('common.confirm') }}
                </UButton>
              </div>
            </div>
          </template>
        </UPopover>
      </div>

      <div class="mt-3 overflow-hidden rounded-md border border-neutral-200 dark:border-neutral-800">
        <div class="space-y-3 border-b border-neutral-200 bg-neutral-50/70 p-3 dark:border-neutral-800 dark:bg-neutral-950/50">
          <div class="flex items-center justify-between gap-3">
            <div class="flex min-w-0 items-center gap-2">
              <UIcon name="i-lucide-pin" class="size-4 shrink-0 text-neutral-500 dark:text-neutral-400" />
              <span class="text-sm font-medium text-neutral-950 dark:text-white">{{ $t('catalog.torrents.detail.admin.pin') }}</span>
              <UBadge :color="torrent.isPinned ? 'primary' : 'neutral'" variant="soft" size="sm">
                {{ torrent.isPinned ? $t('catalog.torrents.status.pinned') : $t('catalog.torrents.detail.admin.inactive') }}
              </UBadge>
            </div>
            <UButton
              v-if="torrent.isPinned"
              color="neutral"
              variant="ghost"
              size="xs"
              icon="i-lucide-pin-off"
              :loading="adminActionPending === 'unpin'"
              :disabled="Boolean(adminActionPending)"
              @click="handleAdminUnpin"
            >
              {{ $t('catalog.torrents.detail.admin.unpin') }}
            </UButton>
          </div>
          <div class="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-2">
            <div
              class="grid h-7 w-full grid-cols-3 items-center gap-0.5 rounded-md border border-neutral-200/90 bg-white p-0.5 dark:border-neutral-700/80 dark:bg-neutral-900"
              role="radiogroup"
              :aria-label="$t('catalog.torrents.detail.admin.pinWeight')"
            >
              <button
                v-for="weight in adminPinWeightOptions"
                :key="weight"
                type="button"
                role="radio"
                :aria-checked="adminPinWeight === weight"
                class="flex h-full items-center justify-center rounded text-xs font-medium tabular-nums transition-colors disabled:cursor-not-allowed disabled:opacity-50"
                :class="adminPinWeight === weight
                  ? 'app-selected'
                  : 'text-neutral-500 hover:text-neutral-900 dark:text-neutral-400 dark:hover:text-white'"
                :disabled="Boolean(adminActionPending)"
                @click="adminPinWeight = weight"
              >
                {{ weight }}
              </button>
            </div>
            <UButton
              color="neutral"
              variant="outline"
              size="sm"
              :icon="torrent.isPinned ? 'i-lucide-save' : 'i-lucide-pin'"
              :loading="adminActionPending === 'pin'"
              :disabled="Boolean(adminActionPending)"
              @click="handleAdminPin"
            >
              {{ torrent.isPinned ? $t('common.save') : $t('catalog.torrents.detail.admin.pin') }}
            </UButton>
          </div>
        </div>

        <div class="flex items-center justify-between gap-3 border-b border-neutral-200 bg-white p-3 dark:border-neutral-800 dark:bg-neutral-900">
          <div class="flex min-w-0 items-center gap-2">
            <UIcon name="i-lucide-star" class="size-4 shrink-0 text-neutral-500 dark:text-neutral-400" />
            <span class="text-sm font-medium text-neutral-950 dark:text-white">{{ $t('catalog.torrents.detail.admin.feature') }}</span>
            <UBadge :color="torrent.isFeatured ? 'warning' : 'neutral'" variant="soft" size="sm">
              {{ torrent.isFeatured ? $t('catalog.torrents.status.featured') : $t('catalog.torrents.detail.admin.inactive') }}
            </UBadge>
          </div>
          <UButton
            color="neutral"
            :variant="torrent.isFeatured ? 'soft' : 'outline'"
            size="sm"
            :icon="torrent.isFeatured ? 'i-lucide-star-off' : 'i-lucide-star'"
            :loading="adminActionPending === 'feature'"
            :disabled="Boolean(adminActionPending)"
            @click="handleAdminFeatureToggle"
          >
            {{ torrent.isFeatured ? $t('catalog.torrents.detail.admin.unfeature') : $t('catalog.torrents.detail.admin.feature') }}
          </UButton>
        </div>

        <div class="space-y-3 bg-neutral-50/70 p-3 dark:bg-neutral-950/50">
          <div class="flex items-center justify-between gap-3">
            <div class="flex min-w-0 items-center gap-2">
              <UIcon name="i-lucide-badge-percent" class="size-4 shrink-0 text-neutral-500 dark:text-neutral-400" />
              <span class="text-sm font-medium text-neutral-950 dark:text-white">{{ $t('catalog.torrents.detail.admin.promotion') }}</span>
              <UBadge :color="promotionActive ? 'success' : 'neutral'" variant="soft" size="sm">
                {{ promotionActive ? promotionLabel : $t('catalog.torrents.detail.admin.inactive') }}
              </UBadge>
            </div>
            <UButton
              color="neutral"
              variant="ghost"
              size="xs"
              icon="i-lucide-circle-off"
              :loading="adminActionPending === 'clearPromotion'"
              :disabled="Boolean(adminActionPending) || !torrent.spState"
              @click="handleAdminClearPromotion"
            >
              {{ $t('catalog.torrents.detail.admin.clearPromotion') }}
            </UButton>
          </div>
          <div class="grid grid-cols-1 gap-2">
            <USelect
              v-model.number="adminPromotionState"
              class="w-full"
              size="sm"
              :ui="{ base: 'h-9 w-full' }"
              :items="adminPromotionOptions"
              value-key="value"
              :aria-label="$t('catalog.torrents.detail.admin.promotion')"
              :disabled="Boolean(adminActionPending)"
            />
            <UInput
              v-model="adminPromotionExpireAt"
              class="w-full"
              type="datetime-local"
              size="sm"
              :ui="{ base: 'h-9' }"
              :aria-label="$t('catalog.torrents.detail.admin.promotionExpireAt')"
              :placeholder="$t('catalog.torrents.detail.admin.promotionExpireAt')"
              :disabled="Boolean(adminActionPending)"
            />
          </div>
          <div class="flex justify-end">
            <UButton
              color="neutral"
              variant="outline"
              size="sm"
              icon="i-lucide-save"
              :loading="adminActionPending === 'promotion'"
              :disabled="Boolean(adminActionPending)"
              @click="handleAdminPromotion"
            >
              {{ $t('catalog.torrents.detail.admin.setPromotion') }}
            </UButton>
          </div>
        </div>
      </div>
    </div>
  </details>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import type { TorrentDetail } from '~/composables/useCatalogTorrents'
import { isPromotionActive, torrentPromotionLabel } from '~/utils/catalogPresentation'
import { parseDateTime } from '~/utils/format'

const props = defineProps<{
  torrent: TorrentDetail
}>()

const emit = defineEmits<{
  patch: [value: Partial<TorrentDetail>]
}>()

const { t } = useI18n()
const localePath = useLocalePath()
const toast = useToast()
const adminApi = useAdmin()

const adminActionPending = ref('')
const deleteConfirmOpen = ref(false)
const defaultAdminPinWeight = 5
const adminPinWeightOptions = [defaultAdminPinWeight, 10, 15]
const adminPinWeight = ref(defaultAdminPinWeight)
const adminPromotionState = ref(1)
const adminPromotionExpireAt = ref('')

const promotionActive = computed(() => isPromotionActive(props.torrent))
const promotionLabel = computed(() => torrentPromotionLabel(props.torrent.spState, t))
const adminPromotionOptions = computed(() => [1, 2, 3, 4, 5, 6].map((value) => ({
  value,
  label: t(`catalog.torrents.status.promotion.${value}`)
})))

watch(
  () => [props.torrent.id, props.torrent.isPinned, props.torrent.pinWeight, props.torrent.spState, props.torrent.spExpireAt],
  syncAdminForms,
  { immediate: true }
)

function syncAdminForms() {
  adminPinWeight.value = props.torrent.isPinned ? normalizeAdminPinWeight(props.torrent.pinWeight) : defaultAdminPinWeight
  adminPromotionState.value = Number(props.torrent.spState || 1)
  if (adminPromotionState.value < 1 || adminPromotionState.value > 6) {
    adminPromotionState.value = 1
  }
  adminPromotionExpireAt.value = formatDateTimeLocalInput(props.torrent.spExpireAt)
}

function normalizeAdminPinWeight(value?: number | null) {
  const weight = Number(value || 0)
  if (!Number.isFinite(weight) || weight <= 0) return defaultAdminPinWeight
  return adminPinWeightOptions.reduce((closest, option) => (
    Math.abs(option - weight) < Math.abs(closest - weight) ? option : closest
  ), defaultAdminPinWeight)
}

function formatDateTimeLocalInput(value?: string | null) {
  const date = parseDateTime(value)
  if (!date) return ''
  const pad = (input: number) => String(input).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function formatPromotionExpireAtInput(value: string) {
  if (!value) return null
  return `${value.replace('T', ' ')}:00`
}

function showErrorToast(error: unknown) {
  toast.add({
    title: error instanceof ApiError ? error.message : t('common.requestFailed'),
    color: 'error',
    icon: 'i-lucide-circle-alert'
  })
}

async function handleAdminPin() {
  if (adminActionPending.value) return
  adminActionPending.value = 'pin'
  try {
    const pinWeight = normalizeAdminPinWeight(adminPinWeight.value)
    if (pinWeight <= 0) return
    await adminApi.pinCatalogTorrent(props.torrent.id, { pinWeight })
    emit('patch', { isPinned: true, pinWeight })
    adminPinWeight.value = pinWeight
    toast.add({ title: t('catalog.torrents.detail.admin.pinSaved'), color: 'success', icon: 'i-lucide-check-circle' })
  } catch (error) {
    showErrorToast(error)
  } finally {
    adminActionPending.value = ''
  }
}

async function handleAdminUnpin() {
  if (adminActionPending.value) return
  adminActionPending.value = 'unpin'
  try {
    await adminApi.unpinCatalogTorrent(props.torrent.id)
    emit('patch', { isPinned: false, pinWeight: 0 })
    adminPinWeight.value = defaultAdminPinWeight
    toast.add({ title: t('catalog.torrents.detail.admin.unpinned'), color: 'success', icon: 'i-lucide-check-circle' })
  } catch (error) {
    showErrorToast(error)
  } finally {
    adminActionPending.value = ''
  }
}

async function handleAdminFeatureToggle() {
  if (adminActionPending.value) return
  adminActionPending.value = 'feature'
  try {
    if (props.torrent.isFeatured) {
      await adminApi.unfeatureCatalogTorrent(props.torrent.id)
      emit('patch', { isFeatured: false })
      toast.add({ title: t('catalog.torrents.detail.admin.unfeatured'), color: 'success', icon: 'i-lucide-check-circle' })
    } else {
      await adminApi.featureCatalogTorrent(props.torrent.id)
      emit('patch', { isFeatured: true })
      toast.add({ title: t('catalog.torrents.detail.admin.featured'), color: 'success', icon: 'i-lucide-check-circle' })
    }
  } catch (error) {
    showErrorToast(error)
  } finally {
    adminActionPending.value = ''
  }
}

async function handleAdminPromotion() {
  if (adminActionPending.value) return
  adminActionPending.value = 'promotion'
  try {
    const spState = Math.max(1, Math.min(6, Number(adminPromotionState.value || 1)))
    const spExpireAt = formatPromotionExpireAtInput(adminPromotionExpireAt.value)
    await adminApi.setCatalogTorrentPromotion(props.torrent.id, { spState, spExpireAt })
    emit('patch', { spState, spExpireAt: spExpireAt || '' })
    adminPromotionState.value = spState
    toast.add({ title: t('catalog.torrents.detail.admin.promotionSaved'), color: 'success', icon: 'i-lucide-check-circle' })
  } catch (error) {
    showErrorToast(error)
  } finally {
    adminActionPending.value = ''
  }
}

async function handleAdminClearPromotion() {
  if (adminActionPending.value) return
  adminActionPending.value = 'clearPromotion'
  try {
    await adminApi.clearCatalogTorrentPromotion(props.torrent.id)
    emit('patch', { spState: 0, spExpireAt: '' })
    adminPromotionState.value = 1
    adminPromotionExpireAt.value = ''
    toast.add({ title: t('catalog.torrents.detail.admin.promotionCleared'), color: 'success', icon: 'i-lucide-check-circle' })
  } catch (error) {
    showErrorToast(error)
  } finally {
    adminActionPending.value = ''
  }
}

function setDeleteConfirmOpen(open: boolean) {
  if (adminActionPending.value === 'delete') return
  deleteConfirmOpen.value = open
}

function closeDeleteConfirm(close?: () => void) {
  deleteConfirmOpen.value = false
  close?.()
}

async function confirmAdminDeleteTorrent(close?: () => void) {
  if (adminActionPending.value) return
  adminActionPending.value = 'delete'
  try {
    await adminApi.deleteCatalogTorrent(props.torrent.id)
    toast.add({ title: t('catalog.torrents.detail.actions.adminDeleted'), color: 'success', icon: 'i-lucide-check-circle' })
    closeDeleteConfirm(close)
    await navigateTo(localePath('/catalog/torrents'))
  } catch (error) {
    showErrorToast(error)
  } finally {
    adminActionPending.value = ''
  }
}
</script>

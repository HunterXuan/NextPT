<template>
  <section class="app-card overflow-hidden">
    <div class="border-b border-neutral-200/80 px-5 py-4 dark:border-neutral-800/80">
      <h2 class="text-base font-semibold text-neutral-950 dark:text-white">{{ $t('user.invites.title') }}</h2>
      <p class="mt-1 text-sm text-neutral-500 dark:text-neutral-400">
        {{ $t('user.invites.summary', { total: numberFormatter.format(inviteTotal) }) }}
      </p>
    </div>

    <div class="p-5">
      <section class="rounded-lg border border-neutral-200/80 bg-neutral-50/70 p-4 dark:border-neutral-800/80 dark:bg-neutral-950/50">
      <div class="mb-4 flex flex-col gap-1">
        <h3 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('user.invites.sendTitle') }}</h3>
        <p class="text-sm text-neutral-500 dark:text-neutral-400">
          {{ inviteSendDescription }}
        </p>
      </div>

      <form class="grid gap-3 md:grid-cols-[minmax(0,1fr)_260px_auto] md:items-start" @submit.prevent="handleInviteSend">
        <UFormField :label="$t('user.invites.email')" required>
          <UInput
            v-model="inviteEmail"
            class="w-full"
            type="email"
            size="lg"
            icon="i-lucide-mail"
            :disabled="!canCreateInvite || inviteSendPending || availableInvitesPending || availableInvites.length === 0"
          />
        </UFormField>
        <UFormField :label="$t('user.invites.code')" required>
          <div>
            <USelect
              v-model="selectedInviteId"
              class="w-full"
              size="lg"
              :items="inviteOptions"
              value-key="value"
              :placeholder="$t('user.invites.selectCode')"
              :disabled="!canCreateInvite || inviteSendPending || availableInvitesPending || availableInvites.length === 0"
            />
            <p v-if="selectedInviteValidityLabel" class="mt-1 text-xs text-neutral-500 dark:text-neutral-400">
              {{ selectedInviteValidityLabel }}
            </p>
          </div>
        </UFormField>
        <AppPermissionButton
          :permission="Permission.IamInviteCreate"
          class="md:mt-6"
          type="submit"
          color="primary"
          size="lg"
          icon="i-lucide-send"
          :tooltip="$t('user.invites.send')"
          :loading="inviteSendPending"
          :disabled="!canSendInvite"
        >
          {{ $t('user.invites.send') }}
        </AppPermissionButton>
      </form>
    </section>

    <div v-if="invitesError" class="mt-4 flex flex-col items-center justify-center rounded-lg border border-red-200/80 bg-red-50/75 px-4 py-8 text-center dark:border-red-900/60 dark:bg-red-950/35">
      <UIcon name="i-lucide-circle-alert" class="size-7 text-red-500" />
      <p class="mt-2 text-sm text-red-700 dark:text-red-200">{{ invitesError }}</p>
      <UButton class="mt-3" color="neutral" variant="outline" size="xs" icon="i-lucide-refresh-cw" @click="() => { void loadInvites() }">
        {{ $t('common.retry') }}
      </UButton>
    </div>
    <div v-else-if="invitesPending && invites.length === 0" class="mt-4 space-y-2">
      <div v-for="item in 6" :key="item" class="h-12 animate-pulse rounded-md bg-neutral-100 dark:bg-neutral-800" />
    </div>
    <div v-else-if="invites.length === 0" class="mt-4 rounded-md border border-dashed border-neutral-200 px-3 py-12 text-center text-sm text-neutral-500 dark:border-neutral-800 dark:text-neutral-400">
      {{ $t('user.invites.empty') }}
    </div>
    <div v-else class="mt-4 overflow-hidden rounded-lg border border-neutral-200 dark:border-neutral-800">
      <div class="hidden grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)_136px_112px_132px] gap-4 border-b border-neutral-200 bg-neutral-50 px-4 py-2.5 text-xs font-medium text-neutral-500 md:grid dark:border-neutral-800 dark:bg-neutral-950/60 dark:text-neutral-400">
        <span>{{ $t('user.invites.code') }}</span>
        <span>{{ $t('user.invites.invitee') }}</span>
        <span>{{ $t('user.invites.validUntil') }}</span>
        <span class="text-center">{{ $t('user.invites.statusLabel') }}</span>
        <span class="text-right">{{ $t('user.invites.updatedAt') }}</span>
      </div>

      <div class="divide-y divide-neutral-100 dark:divide-neutral-800">
        <div v-for="invite in invites" :key="invite.id" class="grid gap-3 px-4 py-3 text-sm md:grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)_136px_112px_132px] md:items-center md:gap-4">
          <div class="min-w-0">
            <div class="flex min-w-0 items-center gap-1">
              <UTooltip
                :text="invite.hash || '-'"
                :content="{ side: 'top', sideOffset: 8 }"
                :delay-duration="120"
              >
                <span class="min-w-0 truncate font-mono text-xs text-neutral-700 dark:text-neutral-300">
                  {{ formatInviteHash(invite.hash) }}
                </span>
              </UTooltip>
              <UTooltip
                :text="$t('common.copy')"
                :content="{ side: 'top', sideOffset: 8 }"
                :delay-duration="120"
              >
                <UButton
                  color="neutral"
                  variant="ghost"
                  size="xs"
                  icon="i-lucide-copy"
                  :aria-label="$t('common.copy')"
                  :disabled="!canCopyInviteHash(invite)"
                  @click="copyInviteHash(invite)"
                />
              </UTooltip>
            </div>
            <p class="mt-1 text-xs text-neutral-500 md:hidden dark:text-neutral-400">{{ $t('user.invites.validUntil') }} {{ inviteValidUntilText(invite) }}</p>
            <p class="mt-1 text-xs text-neutral-500 md:hidden dark:text-neutral-400">{{ $t('user.invites.createdAt') }} {{ formatDateTime(invite.createdAt, locale) }}</p>
          </div>
          <p class="min-w-0 truncate text-sm text-neutral-600 dark:text-neutral-300">
            {{ invite.inviteeEmail || invite.inviteeName || '-' }}
          </p>
          <p class="hidden text-xs text-neutral-500 md:block dark:text-neutral-400">
            {{ inviteValidUntilText(invite) }}
          </p>
          <UBadge class="w-fit md:justify-self-center" :color="inviteStatusColor(invite.status)" variant="soft">
            {{ inviteStatusLabel(invite.status) }}
          </UBadge>
          <p class="hidden text-right text-xs text-neutral-500 md:block dark:text-neutral-400">
            {{ inviteTimeLabel(invite) }}
          </p>
        </div>
      </div>
    </div>

    <AppPager
      v-if="!invitesError && inviteTotal > 0"
      class="mt-4"
      size="sm"
      :page="invitePage"
      :total="inviteTotal"
      :page-size="inviteSize"
      :disabled="invitesPending"
      @page-change="goToInvitePage"
    />
    </div>
  </section>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import {
  IamInviteStatusExpired,
  IamInviteStatusSent,
  IamInviteStatusUnused,
  IamInviteStatusUsed,
  useInvites,
  type InviteItem
} from '~/composables/useInvites'
import { formatDateTime } from '~/utils/format'

const { t, locale } = useI18n()
const toast = useToast()
const { hasPermission } = useAuth()
const inviteService = useInvites()

const invites = ref<InviteItem[]>([])
const availableInvites = ref<InviteItem[]>([])
const inviteTotal = ref(0)
const invitePage = ref(1)
const inviteSize = 10
const invitesPending = ref(true)
const availableInvitesPending = ref(false)
const invitesError = ref('')
const inviteSendPending = ref(false)
const inviteEmail = ref('')
const selectedInviteId = ref<number>()

const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const canCreateInvite = computed(() => hasPermission(Permission.IamInviteCreate))
const inviteSendDescription = computed(() => {
  if (!canCreateInvite.value) return t('common.noPermission')
  if (availableInvitesPending.value) return t('user.invites.loadingAvailable')
  return availableInvites.value.length > 0 ? t('user.invites.sendDescription') : t('user.invites.noAvailable')
})
const inviteOptions = computed(() => availableInvites.value.map((invite) => ({
  label: formatInviteHash(invite.hash),
  value: invite.id
})))
const selectedInvite = computed(() => availableInvites.value.find((invite) => invite.id === selectedInviteId.value))
const selectedInviteValidityLabel = computed(() => {
  if (!selectedInvite.value) return ''
  if (!selectedInvite.value.expireAt) return t('user.invites.permanent')
  return t('user.invites.expiresAt', { time: formatDateTime(selectedInvite.value.expireAt, locale.value) })
})
const inviteTotalPages = computed(() => Math.max(1, Math.ceil(inviteTotal.value / inviteSize)))
const canSendInvite = computed(() => {
  return Boolean(canCreateInvite.value && selectedInviteId.value && inviteEmail.value.trim() && !inviteSendPending.value && !availableInvitesPending.value && availableInvites.value.length > 0)
})

onMounted(() => {
  void loadInvites()
  if (canCreateInvite.value) void loadAvailableInvites()
})

watch(canCreateInvite, (canCreate) => {
  if (canCreate && availableInvites.value.length === 0 && !availableInvitesPending.value) {
    loadAvailableInvites()
  }
})

async function loadInvites() {
  if (invitesPending.value && invites.value.length > 0) return

  invitesPending.value = true
  invitesError.value = ''

  try {
    let data = await inviteService.listInvites({
      page: invitePage.value,
      size: inviteSize
    })

    const nextTotal = data.total || 0
    const nextTotalPages = Math.max(1, Math.ceil(nextTotal / inviteSize))
    if (invitePage.value > nextTotalPages) {
      invitePage.value = nextTotalPages
      data = await inviteService.listInvites({
        page: invitePage.value,
        size: inviteSize
      })
    }

    invites.value = data.list || []
    inviteTotal.value = data.total || 0

  } catch (error) {
    invites.value = []
    inviteTotal.value = 0
    invitesError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    invitesPending.value = false
  }
}

async function loadAvailableInvites() {
  if (!canCreateInvite.value) return
  availableInvitesPending.value = true

  try {
    const data = await inviteService.listInvites({
      page: 1,
      size: 100,
      status: IamInviteStatusUnused
    })
    availableInvites.value = data.list || []
    if (!selectedInviteId.value || !availableInvites.value.some((invite) => invite.id === selectedInviteId.value)) {
      selectedInviteId.value = availableInvites.value[0]?.id
    }
  } catch {
    availableInvites.value = []
    selectedInviteId.value = undefined
  } finally {
    availableInvitesPending.value = false
  }
}

function goToInvitePage(page: number) {
  invitePage.value = Math.min(Math.max(1, page), inviteTotalPages.value)
  loadInvites()
}

async function handleInviteSend() {
  if (!canSendInvite.value) return

  inviteSendPending.value = true
  try {
    await inviteService.sendInvite(Number(selectedInviteId.value), inviteEmail.value.trim())
    toast.add({
      title: t('user.invites.sent'),
      color: 'success',
      icon: 'i-lucide-check-circle'
    })
    inviteEmail.value = ''
    await Promise.all([loadInvites(), loadAvailableInvites()])
  } catch (error) {
    toast.add({
      title: error instanceof ApiError ? error.message : t('common.requestFailed'),
      color: 'error',
      icon: 'i-lucide-circle-alert'
    })
  } finally {
    inviteSendPending.value = false
  }
}

async function copyInviteHash(invite: InviteItem) {
  if (!canCopyInviteHash(invite) || typeof navigator === 'undefined' || !navigator.clipboard) return

  await navigator.clipboard.writeText(invite.hash)
  toast.add({
    title: t('user.invites.copied'),
    color: 'success',
    icon: 'i-lucide-check-circle'
  })
}

function canCopyInviteHash(invite: InviteItem) {
  return Boolean(invite.hash && invite.status !== IamInviteStatusUnused)
}

function formatInviteHash(hash: string) {
  if (!hash) return '-'
  if (hash.length <= 12) return hash
  return `${hash.slice(0, 6)}...${hash.slice(-6)}`
}

function inviteTimeLabel(invite: InviteItem) {
  if (invite.usedAt) return formatDateTime(invite.usedAt, locale.value)
  return formatDateTime(invite.createdAt, locale.value)
}

function inviteValidUntilText(invite: InviteItem) {
  return invite.expireAt ? formatDateTime(invite.expireAt, locale.value) : t('user.invites.permanent')
}

function inviteStatusLabel(status: number) {
  const key = `user.invites.status.${status}`
  const translated = t(key)
  return translated === key ? String(status) : translated
}

function inviteStatusColor(status: number) {
  if (status === IamInviteStatusUnused) return 'success'
  if (status === IamInviteStatusSent) return 'primary'
  if (status === IamInviteStatusUsed) return 'neutral'
  if (status === IamInviteStatusExpired) return 'error'
  return 'warning'
}
</script>

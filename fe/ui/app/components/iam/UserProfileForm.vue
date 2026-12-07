<template>
  <div class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_320px] xl:items-start">
    <section class="app-card min-w-0 overflow-hidden">
      <div class="border-b border-neutral-200/80 px-5 py-4 dark:border-neutral-800/80">
        <h2 class="text-base font-semibold text-neutral-950 dark:text-white">{{ $t('user.profile.title') }}</h2>
        <p class="mt-1 text-sm text-neutral-500 dark:text-neutral-400">{{ $t('user.profile.subtitle') }}</p>
      </div>

      <form class="grid grid-cols-1 gap-4 p-5" @submit.prevent="handleProfileSave">
        <UFormField :label="$t('user.profile.avatar')">
          <UInput
            v-model="profileForm.avatar"
            class="w-full"
            icon="i-lucide-image"
            :disabled="profilePending || loading"
          />
          <p v-if="avatarLoadFailed && normalizedProfile.avatar" class="mt-1 text-xs text-amber-600 dark:text-amber-300">
            {{ $t('user.profile.avatarLoadFailed') }}
          </p>
        </UFormField>

        <UFormField :label="$t('user.profile.signature')">
          <UInput
            v-model="profileForm.signature"
            class="w-full"
            icon="i-lucide-pen-line"
            :disabled="profilePending || loading"
          />
        </UFormField>

        <UFormField :label="$t('user.profile.info')">
          <UTextarea
            v-model="profileForm.info"
            class="w-full"
            :rows="6"
            :disabled="profilePending || loading"
          />
        </UFormField>

        <div class="flex justify-end border-t border-neutral-100 pt-4 dark:border-neutral-800/80">
          <UButton type="submit" color="primary" icon="i-lucide-save" :loading="profilePending" :disabled="loading || !profileChanged">
            {{ $t('common.save') }}
          </UButton>
        </div>
      </form>
    </section>

    <aside class="app-sticky-offset xl:sticky">
      <section class="app-card overflow-hidden">
        <div class="h-14 border-b border-neutral-200/60 bg-gradient-to-r from-primary-50/90 via-primary-50/40 to-transparent dark:border-neutral-800/80 dark:from-primary-950/40 dark:via-primary-950/15 dark:to-transparent" />
        <div class="px-5 pb-5">
          <div class="-mt-7 flex items-end justify-between gap-3">
            <IamUserAvatar
              :id="user?.user.id"
              :username="user?.user.username"
              :avatar="profileForm.avatar"
              :alt="displayName"
              size="xl"
              class="ring-4 ring-white dark:ring-neutral-900"
              @load-error="avatarLoadFailed = true"
              @load-success="avatarLoadFailed = false"
            />
            <UBadge color="neutral" variant="soft" size="xs">{{ $t('common.editor.preview') }}</UBadge>
          </div>

          <div class="mt-3">
            <div class="flex flex-wrap items-center gap-1.5">
              <p class="truncate text-base font-semibold" :class="roleNameTextClass(user?.role, vipActive)">
                {{ displayName }}
              </p>
              <UBadge v-if="user?.role.name" :color="roleBadgeColor(user.role)" variant="soft" size="xs">
                {{ user.role.name }}
              </UBadge>
              <UBadge v-if="vipActive" color="warning" variant="soft" size="xs">VIP</UBadge>
            </div>
            <p class="mt-0.5 truncate text-xs text-neutral-500 dark:text-neutral-400">
              {{ user?.user.email || '-' }}
            </p>
          </div>

          <div class="mt-4 space-y-3 border-t border-neutral-100 pt-3.5 dark:border-neutral-800/80">
            <div>
              <p class="text-[11px] font-medium text-neutral-400 dark:text-neutral-500">{{ $t('user.profile.signature') }}</p>
              <p class="mt-1 break-words text-xs leading-5 text-neutral-700 dark:text-neutral-200">
                {{ normalizedProfile.signature || '-' }}
              </p>
            </div>
            <div>
              <p class="text-[11px] font-medium text-neutral-400 dark:text-neutral-500">{{ $t('user.profile.info') }}</p>
              <p class="mt-1 line-clamp-5 whitespace-pre-line break-words text-xs leading-5 text-neutral-600 dark:text-neutral-300">
                {{ normalizedProfile.info || '-' }}
              </p>
            </div>
          </div>
        </div>
      </section>
    </aside>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import { isVipActive, roleBadgeColor, roleNameTextClass } from '~/utils/ptVisual'

const { t } = useI18n()
const toast = useToast()
const { user, fetchUser, updateProfile } = useAuth()

const loading = ref(!user.value)
const profilePending = ref(false)
const avatarLoadFailed = ref(false)

const profileForm = reactive({
  avatar: '',
  signature: '',
  info: ''
})
const originalProfile = reactive({
  avatar: '',
  signature: '',
  info: ''
})

const displayName = computed(() => user.value?.user.username || t('user.fallbackName'))
const vipActive = computed(() => isVipActive(user.value?.user.vipUntil))

const normalizedProfile = computed(() => ({
  avatar: profileForm.avatar.trim(),
  signature: profileForm.signature.trim(),
  info: profileForm.info.trim()
}))

const profileChanged = computed(() => {
  return normalizedProfile.value.avatar !== originalProfile.avatar
    || normalizedProfile.value.signature !== originalProfile.signature
    || normalizedProfile.value.info !== originalProfile.info
})

watch(() => normalizedProfile.value.avatar, () => {
  avatarLoadFailed.value = false
})

watch(
  user,
  (value) => {
    const nextProfile = {
      avatar: value?.profile.avatar || '',
      signature: value?.profile.signature || '',
      info: value?.profile.info || ''
    }

    if (!profileChanged.value) {
      profileForm.avatar = nextProfile.avatar
      profileForm.signature = nextProfile.signature
      profileForm.info = nextProfile.info
    }
    originalProfile.avatar = nextProfile.avatar.trim()
    originalProfile.signature = nextProfile.signature.trim()
    originalProfile.info = nextProfile.info.trim()
  },
  { immediate: true }
)

onMounted(async () => {
  if (!user.value) loading.value = true
  try {
    await fetchUser()
  } catch {
    // keep cached profile if already hydrated
  } finally {
    loading.value = false
  }
})

async function handleProfileSave() {
  if (!profileChanged.value) return

  profilePending.value = true

  try {
    await updateProfile(normalizedProfile.value)
    toast.add({
      title: t('user.profile.saved'),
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
    profilePending.value = false
  }
}
</script>

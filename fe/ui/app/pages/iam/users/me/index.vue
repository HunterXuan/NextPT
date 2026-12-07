<template>
  <div class="py-5">
    <div class="w-full space-y-4 px-3 sm:px-4 lg:px-6">
      <IamUserCenterHeader />

      <div v-if="loading" class="space-y-4">
        <div class="app-card h-32 animate-pulse" />
        <div class="app-card h-28 animate-pulse" />
        <div class="app-card h-44 animate-pulse" />
      </div>

      <div v-else-if="loadError" class="app-card flex flex-col items-center justify-center px-4 py-12 text-center">
        <UIcon name="i-lucide-circle-alert" class="size-9 text-red-500" />
        <p class="mt-3 text-sm font-medium text-red-700 dark:text-red-200">{{ loadError }}</p>
        <UButton class="mt-4" color="neutral" variant="outline" size="sm" icon="i-lucide-refresh-cw" @click="() => { void loadOverview() }">
          {{ $t('common.retry') }}
        </UButton>
      </div>

      <div v-else class="space-y-4">
        <IamUserIdentityCard :user="user" />
        <IamUserStatCards :user="user" :traffic="traffic" />
        <IamUserRoleStandards :user="user" :roles="roles" :pending="rolesPending" :error="rolesError" />
        <IamUserQuickLinks />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAccounting, type TrafficSummary } from '~/composables/useAccounting'
import { ApiError } from '~/composables/useApi'
import type { AuthRoleItem } from '~/composables/useAuth'

definePageMeta({
  middleware: 'auth'
})

const { t } = useI18n()
const localePath = useLocalePath()
const { user, fetchUser, listRoles } = useAuth()
const accounting = useAccounting()

const loading = ref(true)
const loadError = ref('')
const traffic = ref<TrafficSummary | null>(null)
const roles = ref<AuthRoleItem[]>([])
const rolesPending = ref(false)
const rolesError = ref('')

onMounted(() => {
  void loadOverview()
})

async function loadOverview() {
  loading.value = true
  loadError.value = ''

  try {
    await fetchUser()
    await Promise.all([loadTraffic(), loadRoles()])
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      await navigateTo(localePath('/login'))
      return
    }
    loadError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    loading.value = false
  }
}

async function loadTraffic() {
  try {
    traffic.value = await accounting.getTraffic()
  } catch {
    traffic.value = null
  }
}

async function loadRoles() {
  rolesPending.value = true
  rolesError.value = ''
  try {
    const data = await listRoles()
    roles.value = data.roles || []
  } catch (error) {
    roles.value = []
    rolesError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    rolesPending.value = false
  }
}

useSeoMeta({
  title: () => t('user.metaTitle'),
  robots: 'noindex, nofollow'
})
</script>

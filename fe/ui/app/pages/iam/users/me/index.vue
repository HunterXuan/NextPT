<template>
  <div class="min-h-[calc(100vh-4rem)] py-5">
    <div class="w-full px-3 sm:px-4 lg:px-6">
      <div v-if="loading" class="space-y-4">
        <div class="app-card h-32 animate-pulse" />
        <div class="grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-4">
          <div v-for="item in 4" :key="item" class="app-card h-28 animate-pulse" />
        </div>
        <div class="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
          <div v-for="item in 6" :key="item" class="app-card h-28 animate-pulse" />
        </div>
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
const traffic = ref<TrafficSummary | null>(null)
const roles = ref<AuthRoleItem[]>([])
const rolesPending = ref(false)
const rolesError = ref('')

onMounted(async () => {
  loading.value = true

  try {
    await fetchUser()
    await Promise.all([loadTraffic(), loadRoles()])
  } catch {
    await navigateTo(localePath('/login'))
  } finally {
    loading.value = false
  }
})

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
  title: t('user.metaTitle'),
  robots: 'noindex, nofollow'
})
</script>

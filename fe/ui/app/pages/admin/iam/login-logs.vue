<template>
  <div class="min-h-[calc(100vh-4rem)] bg-neutral-50 py-6 dark:bg-neutral-950">
    <div class="w-full px-3 sm:px-4 lg:px-5">
      <div class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_320px] xl:items-start">
        <IamLoginLogs
          :key="loginLogKey"
          admin
          :user-id="appliedUserId"
          :title="$t('admin.iam.loginLogs.title')"
        />

        <aside class="rounded-lg border border-neutral-200 bg-white dark:border-neutral-800 dark:bg-neutral-900">
          <div class="border-b border-neutral-200 px-4 py-3 dark:border-neutral-800">
            <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('admin.iam.loginLogs.filters.title') }}</h2>
          </div>

          <form class="space-y-3 p-4" @submit.prevent="applyFilters">
            <label class="block">
              <span class="sr-only">{{ $t('admin.iam.loginLogs.filters.userId') }}</span>
              <UInput
                v-model.trim="userIdInput"
                inputmode="numeric"
                class="w-full"
                :placeholder="$t('admin.iam.loginLogs.filters.userIdPlaceholder')"
              >
                <template v-if="userIdInput" #trailing>
                  <UButton color="neutral" variant="link" size="xs" icon="i-lucide-x" :aria-label="$t('common.clear')" @click="clearFilters" />
                </template>
              </UInput>
            </label>
            <div class="grid grid-cols-2 gap-2">
              <UButton type="submit" color="primary" icon="i-lucide-search" class="justify-center">
                {{ $t('admin.iam.loginLogs.filters.apply') }}
              </UButton>
              <UButton type="button" color="neutral" variant="outline" icon="i-lucide-rotate-ccw" class="justify-center" :disabled="!hasUserFilter" @click="clearFilters">
                {{ $t('admin.iam.loginLogs.filters.clear') }}
              </UButton>
            </div>
          </form>
        </aside>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'admin', middleware: 'admin' })

const { t } = useI18n()

const userIdInput = ref('')
const appliedUserId = ref<number | null>(null)
const hasUserFilter = computed(() => appliedUserId.value !== null || userIdInput.value.trim() !== '')
const loginLogKey = computed(() => appliedUserId.value ? `user-${appliedUserId.value}` : 'all')

useHead({ title: t('admin.iam.loginLogs.title') })

function applyFilters() {
  appliedUserId.value = normalizeUserId(userIdInput.value)
  userIdInput.value = appliedUserId.value ? String(appliedUserId.value) : ''
}

function clearFilters() {
  userIdInput.value = ''
  appliedUserId.value = null
}

function normalizeUserId(value: string) {
  const id = Number.parseInt(value, 10)
  return Number.isFinite(id) && id > 0 ? id : null
}
</script>

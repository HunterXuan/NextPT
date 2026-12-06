<template>
  <div class="app-card mx-auto w-full max-w-md overflow-hidden">
    <div class="border-b border-neutral-200/75 bg-gradient-to-br from-primary-50/80 via-white/80 to-neutral-50/70 px-6 py-5 sm:px-7 dark:border-neutral-800/80 dark:from-primary-950/35 dark:via-neutral-900/85 dark:to-neutral-900/95">
      <div class="flex items-start gap-3.5">
        <span
          class="flex size-10 shrink-0 items-center justify-center rounded-xl border"
          :class="completed
            ? 'border-emerald-200/80 bg-emerald-50 text-emerald-600 dark:border-emerald-500/25 dark:bg-emerald-500/15 dark:text-emerald-300'
            : (!token
              ? 'border-red-200/80 bg-red-50 text-red-600 dark:border-red-500/25 dark:bg-red-500/15 dark:text-red-300'
              : 'app-selected border-primary/20')"
        >
          <UIcon
            :name="completed ? 'i-lucide-shield-check' : (!token ? 'i-lucide-link-2-off' : 'i-lucide-shield-keyhole')"
            class="size-5"
          />
        </span>
        <div class="min-w-0">
          <p class="text-xs font-semibold tracking-wide text-primary">{{ $t('auth.resetPassword.eyebrow') }}</p>
          <h1 class="mt-0.5 text-xl font-semibold text-neutral-950 dark:text-white">
            {{ completed
              ? $t('auth.resetPassword.successTitle')
              : (!token ? $t('auth.resetPassword.invalidTitle') : $t('auth.resetPassword.title')) }}
          </h1>
        </div>
      </div>
    </div>

    <div class="bg-white/95 px-6 py-6 sm:px-7 dark:bg-neutral-900/90">
      <div v-if="completed" class="space-y-5">
        <p class="text-sm leading-6 text-neutral-600 dark:text-neutral-300">
          {{ $t('auth.resetPassword.successDescription') }}
        </p>
        <UButton color="primary" size="lg" block :to="localePath('/login')">
          {{ $t('auth.resetPassword.login') }}
        </UButton>
      </div>

      <div v-else-if="!token" class="space-y-5">
        <p class="text-sm leading-6 text-neutral-600 dark:text-neutral-300">
          {{ $t('auth.resetPassword.invalidDescription') }}
        </p>
        <UButton color="primary" variant="soft" size="lg" block :to="localePath('/forgot-password')">
          {{ $t('auth.resetPassword.requestAgain') }}
        </UButton>
      </div>

      <template v-else>
        <p class="text-sm leading-6 text-neutral-500 dark:text-neutral-400">
          {{ $t('auth.resetPassword.subtitle') }}
        </p>

        <form class="mt-5 space-y-4" @submit.prevent="handleSubmit">
          <UFormField :label="$t('auth.fields.newPassword')" required>
            <div class="grid grid-cols-[minmax(0,1fr)_auto] gap-2">
              <UInput
                v-model="form.newPassword"
                class="w-full"
                size="lg"
                icon="i-lucide-lock-keyhole"
                autocomplete="new-password"
                :type="showPassword ? 'text' : 'password'"
                :disabled="pending"
              />
              <UButton
                type="button"
                color="neutral"
                variant="outline"
                size="lg"
                :icon="showPassword ? 'i-lucide-eye-off' : 'i-lucide-eye'"
                :aria-label="showPassword ? $t('common.hidePassword') : $t('common.showPassword')"
                :disabled="pending"
                @click="() => { showPassword = !showPassword }"
              />
            </div>
          </UFormField>

          <UFormField :label="$t('auth.fields.confirmPassword')" required :error="confirmError">
            <UInput
              v-model="form.confirmPassword"
              class="w-full"
              size="lg"
              icon="i-lucide-lock-keyhole"
              autocomplete="new-password"
              :type="showPassword ? 'text' : 'password'"
              :disabled="pending"
            />
          </UFormField>

          <UAlert
            v-if="errorMessage"
            color="error"
            variant="soft"
            icon="i-lucide-circle-alert"
            :title="errorMessage"
          />

          <UButton type="submit" color="primary" size="lg" block :loading="pending" :disabled="!canSubmit">
            {{ $t('auth.resetPassword.submit') }}
          </UButton>
        </form>
      </template>

      <div v-if="!completed" class="mt-6 border-t border-neutral-200/80 pt-4 text-center dark:border-neutral-800">
        <NuxtLink
          :to="localePath('/login')"
          class="inline-flex items-center gap-1.5 text-sm font-medium text-neutral-500 transition-colors hover:text-primary dark:text-neutral-400 dark:hover:text-primary"
        >
          <UIcon name="i-lucide-arrow-left" class="size-4" />
          <span>{{ $t('auth.resetPassword.backToLogin') }}</span>
        </NuxtLink>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'

const { siteName } = useSiteBranding()

definePageMeta({
  layout: 'auth',
  middleware: [
    () => {
      const localePath = useLocalePath()
      const { isLoggedIn } = useAuth()
      if (isLoggedIn.value) return navigateTo(localePath('/iam/users/me'), { replace: true })
    }
  ]
})

const { t } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const { resetPassword } = useAuth()

const token = computed(() => typeof route.query.token === 'string' ? route.query.token.trim() : '')
const form = reactive({ newPassword: '', confirmPassword: '' })
const pending = ref(false)
const completed = ref(false)
const showPassword = ref(false)
const errorMessage = ref('')
const passwordsMatch = computed(() => form.confirmPassword === '' || form.newPassword === form.confirmPassword)
const confirmError = computed(() => passwordsMatch.value ? undefined : t('auth.resetPassword.passwordMismatch'))
const canSubmit = computed(() => form.newPassword.length >= 6 && form.newPassword === form.confirmPassword)

async function handleSubmit() {
  if (!canSubmit.value || !token.value) return
  pending.value = true
  errorMessage.value = ''
  try {
    await resetPassword({ token: token.value, newPassword: form.newPassword })
    completed.value = true
  } catch (error) {
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    pending.value = false
  }
}

useSeoMeta({
  title: t('auth.resetPassword.metaTitle'),
  robots: 'noindex, nofollow'
})
</script>

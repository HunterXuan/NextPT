<template>
  <div class="app-card mx-auto w-full max-w-md overflow-hidden">
    <div class="border-b border-neutral-200/75 bg-gradient-to-br from-primary-50/80 via-white/80 to-neutral-50/70 px-6 py-5 sm:px-7 dark:border-neutral-800/80 dark:from-primary-950/35 dark:via-neutral-900/85 dark:to-neutral-900/95">
      <div class="flex items-start gap-3.5">
        <span class="app-selected flex size-10 shrink-0 items-center justify-center rounded-xl border border-primary/20">
          <UIcon :name="submitted ? 'i-lucide-mail-check' : 'i-lucide-key-round'" class="size-5" />
        </span>
        <div class="min-w-0">
          <p class="text-xs font-semibold tracking-wide text-primary">{{ $t('auth.forgotPassword.eyebrow') }}</p>
          <h1 class="mt-0.5 text-xl font-semibold text-neutral-950 dark:text-white">
            {{ submitted ? $t('auth.forgotPassword.successTitle') : $t('auth.forgotPassword.title') }}
          </h1>
        </div>
      </div>
    </div>

    <div class="bg-white/95 px-6 py-6 sm:px-7 dark:bg-neutral-900/90">
      <div v-if="submitted" class="space-y-5">
        <p class="text-sm leading-6 text-neutral-600 dark:text-neutral-300">
          {{ $t('auth.forgotPassword.successDescription') }}
        </p>
        <UButton color="primary" size="lg" block :to="localePath('/login')">
          {{ $t('auth.forgotPassword.backToLogin') }}
        </UButton>
      </div>

      <template v-else>
        <p class="text-sm leading-6 text-neutral-500 dark:text-neutral-400">
          {{ $t('auth.forgotPassword.subtitle') }}
        </p>

        <form class="mt-5 space-y-4" @submit.prevent="handleSubmit">
          <UFormField :label="$t('auth.fields.email')" required>
            <UInput
              v-model.trim="email"
              class="w-full"
              size="lg"
              type="email"
              icon="i-lucide-mail"
              autocomplete="email"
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
            {{ $t('auth.forgotPassword.submit') }}
          </UButton>
        </form>

        <div class="mt-6 border-t border-neutral-200/80 pt-4 text-center dark:border-neutral-800">
          <NuxtLink
            :to="localePath('/login')"
            class="inline-flex items-center gap-1.5 text-sm font-medium text-neutral-500 transition-colors hover:text-primary dark:text-neutral-400 dark:hover:text-primary"
          >
            <UIcon name="i-lucide-arrow-left" class="size-4" />
            <span>{{ $t('auth.forgotPassword.backToLogin') }}</span>
          </NuxtLink>
        </div>
      </template>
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
const { requestPasswordReset } = useAuth()

const email = ref('')
const pending = ref(false)
const submitted = ref(false)
const errorMessage = ref('')
const canSubmit = computed(() => email.value.includes('@'))

async function handleSubmit() {
  if (!canSubmit.value) return
  pending.value = true
  errorMessage.value = ''
  try {
    await requestPasswordReset(email.value)
    submitted.value = true
  } catch (error) {
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    pending.value = false
  }
}

useSeoMeta({
  title: t('auth.forgotPassword.metaTitle'),
  robots: 'noindex, nofollow'
})
</script>

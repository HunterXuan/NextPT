<template>
  <div class="app-card mx-auto w-full max-w-md overflow-hidden">
    <div class="border-b border-neutral-200/75 bg-gradient-to-br from-primary-50/80 via-white/80 to-neutral-50/70 px-6 py-5 sm:px-7 dark:border-neutral-800/80 dark:from-primary-950/35 dark:via-neutral-900/85 dark:to-neutral-900/95">
      <div class="flex items-start gap-3.5">
        <span
          class="flex size-10 shrink-0 items-center justify-center rounded-xl border"
          :class="state === 'verified'
            ? 'border-emerald-200/80 bg-emerald-50 text-emerald-600 dark:border-emerald-500/25 dark:bg-emerald-500/15 dark:text-emerald-300'
            : (state === 'invalid'
              ? 'border-red-200/80 bg-red-50 text-red-600 dark:border-red-500/25 dark:bg-red-500/15 dark:text-red-300'
              : 'app-selected border-primary/20')"
        >
          <UIcon
            :name="state === 'verifying'
              ? 'i-lucide-loader-circle'
              : (state === 'verified' ? 'i-lucide-badge-check' : (state === 'invalid' ? 'i-lucide-mail-x' : 'i-lucide-mail-check'))"
            class="size-5"
            :class="state === 'verifying' ? 'animate-spin' : ''"
          />
        </span>
        <div class="min-w-0">
          <p
            class="text-xs font-semibold tracking-wide"
            :class="state === 'invalid' ? 'text-red-600 dark:text-red-400' : 'text-primary'"
          >
            {{ $t(state === 'invalid' ? 'auth.verifyEmail.invalidEyebrow' : 'auth.verifyEmail.eyebrow') }}
          </p>
          <h1 class="mt-0.5 text-xl font-semibold text-neutral-950 dark:text-white">
            {{ state === 'verifying'
              ? $t('auth.verifyEmail.verifyingTitle')
              : (state === 'verified'
                ? $t('auth.verifyEmail.successTitle')
                : $t(state === 'invalid' ? 'auth.verifyEmail.invalidTitle' : 'auth.verifyEmail.title')) }}
          </h1>
        </div>
      </div>
    </div>

    <div class="bg-white/95 px-6 py-6 sm:px-7 dark:bg-neutral-900/90">
      <div v-if="state === 'verifying'">
        <p class="text-sm leading-6 text-neutral-500 dark:text-neutral-400">
          {{ $t('auth.verifyEmail.verifyingDescription') }}
        </p>
      </div>

      <div v-else-if="state === 'verified'" class="space-y-5">
        <p class="text-sm leading-6 text-neutral-600 dark:text-neutral-300">
          {{ $t('auth.verifyEmail.successDescription') }}
        </p>
        <UButton color="primary" size="lg" block :to="localePath('/login')">
          {{ $t('auth.verifyEmail.login') }}
        </UButton>
      </div>

      <template v-else>
        <p class="text-sm leading-6 text-neutral-500 dark:text-neutral-400">
          {{ $t(state === 'invalid' ? 'auth.verifyEmail.invalidDescription' : 'auth.verifyEmail.subtitle') }}
        </p>

        <form class="mt-5 space-y-4" @submit.prevent="handleResend">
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
            v-if="requestSent"
            color="success"
            variant="soft"
            icon="i-lucide-mail-check"
            :title="$t('auth.verifyEmail.sentTitle')"
            :description="$t('auth.verifyEmail.sentDescription')"
          />

          <UAlert
            v-else-if="errorMessage"
            color="error"
            variant="soft"
            icon="i-lucide-circle-alert"
            :title="errorMessage"
          />

          <UButton type="submit" color="primary" size="lg" block :loading="pending" :disabled="!canResend">
            {{ $t('auth.verifyEmail.resend') }}
          </UButton>
        </form>
      </template>

      <div v-if="state !== 'verified'" class="mt-6 border-t border-neutral-200/80 pt-4 text-center dark:border-neutral-800">
        <NuxtLink
          :to="localePath('/login')"
          class="inline-flex items-center gap-1.5 text-sm font-medium text-neutral-500 transition-colors hover:text-primary dark:text-neutral-400 dark:hover:text-primary"
        >
          <UIcon name="i-lucide-arrow-left" class="size-4" />
          <span>{{ $t('auth.verifyEmail.backToLogin') }}</span>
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

type VerificationState = 'waiting' | 'verifying' | 'verified' | 'invalid'

const { t } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const { requestEmailVerification, verifyEmail } = useAuth()
const verificationEmail = useState<string>('auth:verificationEmail', () => '')

const token = computed(() => typeof route.query.token === 'string' ? route.query.token.trim() : '')
const email = ref(verificationEmail.value)
const state = ref<VerificationState>(token.value ? 'verifying' : 'waiting')
const pending = ref(false)
const requestSent = ref(!token.value && Boolean(verificationEmail.value))
const errorMessage = ref('')
const canResend = computed(() => !pending.value && email.value.includes('@'))

async function handleResend() {
  if (!canResend.value) return
  pending.value = true
  requestSent.value = false
  errorMessage.value = ''
  try {
    await requestEmailVerification(email.value)
    verificationEmail.value = email.value
    requestSent.value = true
  } catch (error) {
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    pending.value = false
  }
}

onMounted(async () => {
  if (!token.value) return
  try {
    await verifyEmail({ token: token.value })
    verificationEmail.value = ''
    state.value = 'verified'
  } catch {
    state.value = 'invalid'
  }
})

useSeoMeta({
  title: t('auth.verifyEmail.metaTitle'),
  robots: 'noindex, nofollow'
})
</script>

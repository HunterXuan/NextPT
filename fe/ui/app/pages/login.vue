<template>
  <div class="app-card mx-auto grid w-full max-w-4xl overflow-hidden lg:grid-cols-[minmax(0,1fr)_420px]">
    <!-- Left Soft Theme-Tinted Brand Panel -->
    <section class="relative hidden flex-col overflow-hidden border-r border-neutral-200/75 bg-gradient-to-br from-primary-50/85 via-white/80 to-neutral-50/75 p-9 lg:flex dark:border-neutral-800/80 dark:from-primary-950/35 dark:via-neutral-900/85 dark:to-neutral-900/95">
      <div class="pointer-events-none absolute -right-16 -top-16 size-56 rounded-full bg-primary/10 blur-3xl dark:bg-primary/15" />

      <div class="relative">
        <span class="app-selected inline-flex items-center gap-1.5 rounded-full border border-primary/20 px-2.5 py-0.5 text-xs font-medium">
          <span class="size-1.5 rounded-full bg-primary" />
          <span>{{ $t('auth.login.eyebrow') }}</span>
        </span>
        <h1 class="mt-4 text-2xl font-semibold leading-snug text-neutral-950 dark:text-white">
          {{ $t('auth.login.heroTitle') }}
        </h1>
        <p class="mt-3 text-sm leading-6 text-neutral-600 dark:text-neutral-300">
          {{ $t('auth.login.heroDescription') }}
        </p>
      </div>

      <div class="relative mt-8 space-y-3">
        <div
          v-for="item in benefits"
          :key="item.title"
          class="flex items-start gap-3 rounded-xl border border-neutral-200/70 bg-white/75 p-3.5 shadow-2xs dark:border-neutral-800/80 dark:bg-neutral-900/65"
        >
          <span class="app-selected mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg border border-primary/15">
            <UIcon :name="item.icon" class="size-4" />
          </span>
          <div class="min-w-0">
            <p class="text-sm font-semibold text-neutral-900 dark:text-white">{{ item.title }}</p>
            <p class="mt-0.5 text-xs leading-5 text-neutral-500 dark:text-neutral-400">{{ item.description }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- Right Clean Form Panel -->
    <section class="flex flex-col justify-center bg-white/95 p-6 sm:p-8 lg:p-9 dark:bg-neutral-900/90">
      <div>
        <p class="text-xs font-semibold tracking-wide text-primary lg:hidden">{{ $t('auth.login.eyebrow') }}</p>
        <h2 class="mt-1.5 text-2xl font-semibold text-neutral-950 lg:mt-0 dark:text-white">{{ $t('auth.login.title') }}</h2>
        <p class="mt-1.5 text-sm leading-6 text-neutral-500 dark:text-neutral-400">{{ $t('auth.login.subtitle') }}</p>
      </div>

      <form class="mt-7 space-y-4" @submit.prevent="handleSubmit">
        <template v-if="!twoStepChallenge">
          <UFormField :label="$t('auth.fields.username')" required :error="fieldError">
            <UInput
              v-model="form.username"
              class="w-full"
              size="lg"
              icon="i-lucide-user-round"
              autocomplete="username"
              :disabled="pending"
            />
          </UFormField>

          <UFormField :label="$t('auth.fields.password')" required>
            <div class="grid grid-cols-[minmax(0,1fr)_auto] gap-2">
              <UInput
                v-model="form.password"
                class="w-full"
                size="lg"
                icon="i-lucide-lock-keyhole"
                autocomplete="current-password"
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
            <div class="mt-2 flex items-center justify-between gap-3">
              <NuxtLink :to="localePath('/verify-email')" class="text-xs font-medium text-neutral-500 transition-colors hover:text-neutral-900 dark:text-neutral-400 dark:hover:text-white">
                {{ $t('auth.login.verifyEmail') }}
              </NuxtLink>
              <NuxtLink :to="localePath('/forgot-password')" class="text-xs font-medium text-primary transition-opacity hover:opacity-80">
                {{ $t('auth.login.forgotPassword') }}
              </NuxtLink>
            </div>
          </UFormField>
        </template>

        <template v-else>
          <UFormField :label="$t('auth.login.twoStepCode')" required :error="fieldError">
            <UInput
              v-model="twoStepCode"
              class="w-full"
              size="lg"
              icon="i-lucide-shield-check"
              inputmode="numeric"
              autocomplete="one-time-code"
              :disabled="pending"
            />
          </UFormField>
          <div class="flex justify-start">
            <UButton
              type="button"
              color="neutral"
              variant="ghost"
              size="xs"
              icon="i-lucide-arrow-left"
              :disabled="pending"
              @click="resetTwoStep"
            >
              {{ $t('auth.login.backToCredentials') }}
            </UButton>
          </div>
        </template>

        <UAlert
          v-if="errorMessage"
          color="error"
          variant="soft"
          icon="i-lucide-circle-alert"
          :title="errorMessage"
        />

        <UButton type="submit" color="primary" size="lg" block :loading="pending" :disabled="!canSubmit">
          {{ twoStepChallenge ? $t('auth.login.verifyTwoStep') : $t('auth.login.submit') }}
        </UButton>
      </form>

      <div class="mt-6 flex items-center justify-between gap-3 border-t border-neutral-200/80 pt-5 text-sm dark:border-neutral-800">
        <span class="text-neutral-500 dark:text-neutral-400">{{ $t('auth.login.noAccount') }}</span>
        <NuxtLink :to="localePath('/register')" class="font-medium text-primary transition-opacity hover:opacity-80">
          {{ $t('auth.register.action') }}
        </NuxtLink>
      </div>
    </section>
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

      if (isLoggedIn.value) {
        return navigateTo(localePath('/iam/users/me'), { replace: true })
      }
    }
  ]
})

const { t } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const toast = useToast()
const { login, verifyTwoStepLogin } = useAuth()

const form = reactive({
  username: '',
  password: ''
})
const pending = ref(false)
const showPassword = ref(false)
const errorMessage = ref('')
const twoStepChallenge = ref('')
const twoStepCode = ref('')

const benefits = computed(() => [
  {
    title: t('auth.login.benefits.passkey.title'),
    description: t('auth.login.benefits.passkey.description'),
    icon: 'i-lucide-key-round'
  },
  {
    title: t('auth.login.benefits.stats.title'),
    description: t('auth.login.benefits.stats.description'),
    icon: 'i-lucide-chart-no-axes-combined'
  },
  {
    title: t('auth.login.benefits.community.title'),
    description: t('auth.login.benefits.community.description'),
    icon: 'i-lucide-messages-square'
  }
])

const canSubmit = computed(() => twoStepChallenge.value
  ? twoStepCode.value.trim().length > 0
  : form.username.trim().length > 0 && form.password.length > 0)
const fieldError = computed(() => errorMessage.value || undefined)

async function handleSubmit() {
  if (!canSubmit.value) return

  pending.value = true
  errorMessage.value = ''

  try {
    if (twoStepChallenge.value) {
      await verifyTwoStepLogin(twoStepChallenge.value, twoStepCode.value.trim())
    } else {
      const session = await login(form.username.trim(), form.password)
      if (session.twoStepRequired) {
        twoStepChallenge.value = session.twoStepChallenge
        return
      }
    }
    toast.add({
      title: t('auth.login.success'),
      color: 'success',
      icon: 'i-lucide-check-circle'
    })

    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : localePath('/iam/users/me')
    await navigateTo(redirect)
  } catch (error) {
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    pending.value = false
  }
}

function resetTwoStep() {
  twoStepChallenge.value = ''
  twoStepCode.value = ''
  errorMessage.value = ''
}

useSeoMeta({
  title: t('auth.login.metaTitle'),
  robots: 'noindex, nofollow'
})
</script>

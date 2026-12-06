<template>
  <div class="app-card mx-auto grid w-full max-w-4xl overflow-hidden lg:grid-cols-[minmax(0,1fr)_420px]">
    <!-- Left Soft Theme-Tinted Community Guide Panel (Consistent Side with Login) -->
    <section class="relative hidden flex-col overflow-hidden border-r border-neutral-200/75 bg-gradient-to-br from-primary-50/85 via-white/80 to-neutral-50/75 p-9 lg:flex dark:border-neutral-800/80 dark:from-primary-950/35 dark:via-neutral-900/85 dark:to-neutral-900/95">
      <div class="pointer-events-none absolute -right-16 -top-16 size-56 rounded-full bg-primary/10 blur-3xl dark:bg-primary/15" />

      <div class="relative">
        <span class="app-selected inline-flex items-center gap-1.5 rounded-full border border-primary/20 px-2.5 py-0.5 text-xs font-medium">
          <span class="size-1.5 rounded-full bg-primary" />
          <span>{{ $t('auth.register.eyebrow') }}</span>
        </span>
        <h2 class="mt-4 text-2xl font-semibold leading-snug text-neutral-950 dark:text-white">
          {{ $t('auth.register.heroTitle') }}
        </h2>
        <p class="mt-3 text-sm leading-6 text-neutral-600 dark:text-neutral-300">
          {{ $t('auth.register.heroDescription') }}
        </p>
      </div>

      <div class="relative mt-7 space-y-2.5">
        <div
          v-for="item in policies"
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

    <!-- Right Clean Registration Form Panel -->
    <section class="flex flex-col justify-center bg-white/95 p-6 sm:p-8 lg:p-9 dark:bg-neutral-900/90">
      <div>
        <p class="text-xs font-semibold tracking-wide text-primary lg:hidden">{{ $t('auth.register.eyebrow') }}</p>
        <h1 class="mt-1.5 text-2xl font-semibold text-neutral-950 lg:mt-0 dark:text-white">{{ $t('auth.register.title') }}</h1>
        <p class="mt-1.5 text-sm leading-6 text-neutral-500 dark:text-neutral-400">{{ $t('auth.register.subtitle') }}</p>
      </div>

      <form class="mt-7 space-y-4" @submit.prevent="handleSubmit">
        <UFormField :label="$t('auth.fields.username')" :error="usernameInvalid ? $t('auth.register.usernameHint') : undefined" required>
          <UInput
            v-model="form.username"
            class="w-full"
            size="lg"
            icon="i-lucide-user-round"
            autocomplete="username"
            autocapitalize="none"
            :spellcheck="false"
            :minlength="3"
            :maxlength="20"
            pattern="[A-Za-z0-9]{3,20}"
            required
            :disabled="pending"
          />
        </UFormField>

        <UFormField :label="$t('auth.fields.email')" required>
          <UInput
            v-model="form.email"
            class="w-full"
            size="lg"
            icon="i-lucide-mail"
            type="email"
            autocomplete="email"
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
              :type="showPassword ? 'text' : 'password'"
              autocomplete="new-password"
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

        <UFormField :label="$t('auth.fields.inviteHash')">
          <UInput
            v-model="form.inviteHash"
            class="w-full"
            size="lg"
            icon="i-lucide-ticket"
            :disabled="pending"
          />
          <p class="mt-1.5 text-xs leading-5 text-neutral-500 dark:text-neutral-400">{{ $t('auth.register.inviteHint') }}</p>
        </UFormField>

        <UAlert
          v-if="errorMessage"
          color="error"
          variant="soft"
          icon="i-lucide-circle-alert"
          :title="errorMessage"
        />

        <UButton type="submit" color="primary" size="lg" block :loading="pending" :disabled="!canSubmit">
          {{ $t('auth.register.submit') }}
        </UButton>
      </form>

      <div class="mt-6 flex items-center justify-between gap-3 border-t border-neutral-200/80 pt-5 text-sm dark:border-neutral-800">
        <span class="text-neutral-500 dark:text-neutral-400">{{ $t('auth.register.hasAccount') }}</span>
        <NuxtLink :to="localePath('/login')" class="font-medium text-primary transition-opacity hover:opacity-80">
          {{ $t('auth.login.action') }}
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
const { register } = useAuth()
const verificationEmail = useState<string>('auth:verificationEmail', () => '')

const form = reactive({
  username: '',
  email: '',
  password: '',
  inviteHash: typeof route.query.invite === 'string' ? route.query.invite : ''
})
const pending = ref(false)
const showPassword = ref(false)
const errorMessage = ref('')
const usernameValid = computed(() => form.username.length >= 3 && form.username.length <= 20 && !/[^A-Za-z0-9]/.test(form.username))
const usernameInvalid = computed(() => form.username.length > 0 && !usernameValid.value)

const canSubmit = computed(() => (
  usernameValid.value &&
  form.email.includes('@') &&
  form.password.length >= 6
))

const policies = computed(() => [
  {
    title: t('auth.register.policies.identity.title'),
    description: t('auth.register.policies.identity.description'),
    icon: 'i-lucide-badge-check'
  },
  {
    title: t('auth.register.policies.ratio.title'),
    description: t('auth.register.policies.ratio.description'),
    icon: 'i-lucide-scale'
  },
  {
    title: t('auth.register.policies.community.title'),
    description: t('auth.register.policies.community.description'),
    icon: 'i-lucide-message-square-heart'
  },
  {
    title: t('auth.register.policies.security.title'),
    description: t('auth.register.policies.security.description'),
    icon: 'i-lucide-key-round'
  }
])

async function handleSubmit() {
  if (!canSubmit.value) return

  pending.value = true
  errorMessage.value = ''

  try {
    await register({
      username: form.username.trim(),
      email: form.email.trim(),
      password: form.password,
      inviteHash: form.inviteHash.trim()
    })
    verificationEmail.value = form.email.trim()
    await navigateTo(localePath('/verify-email'))
  } catch (error) {
    errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    pending.value = false
  }
}

useSeoMeta({
  title: t('auth.register.metaTitle'),
  robots: 'noindex, nofollow'
})
</script>

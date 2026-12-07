<template>
  <section class="app-card p-4">
    <div class="flex min-h-10 items-center justify-between gap-4">
      <div class="flex min-w-0 items-center gap-3">
        <span class="app-selected flex size-9 shrink-0 items-center justify-center rounded-lg border border-primary/20">
          <UIcon name="i-lucide-shield-check" class="size-4" />
        </span>
        <div class="flex min-w-0 items-center gap-2.5">
          <h2 class="truncate text-sm font-semibold text-neutral-950 dark:text-white">{{ t('user.twoStep.title') }}</h2>
          <UBadge :color="enabled ? 'success' : 'neutral'" variant="subtle" size="sm">
            {{ enabled ? t('user.twoStep.status.enabled') : t('user.twoStep.status.disabled') }}
          </UBadge>
        </div>
      </div>

      <UButton v-if="!enabled" color="primary" variant="soft" size="sm" icon="i-lucide-plus" @click="() => { setupOpen = true }">
        {{ t('user.twoStep.enable') }}
      </UButton>
      <div v-else class="flex shrink-0 items-center gap-1.5">
        <UTooltip :text="t('user.twoStep.regenerate')">
          <UButton color="neutral" variant="soft" size="sm" icon="i-lucide-key-round" :aria-label="t('user.twoStep.regenerate')" @click="() => { regenerateOpen = true }" />
        </UTooltip>
        <UButton color="error" variant="soft" size="sm" icon="i-lucide-shield-off" @click="() => { disableOpen = true }">{{ t('user.twoStep.disable') }}</UButton>
      </div>
    </div>
  </section>

  <UModal :open="setupOpen" :dismissible="!setupPending && !confirmPending" :title="setupData ? t('user.twoStep.setupTitle') : t('user.twoStep.enableTitle')" :ui="setupModalUi" @update:open="setSetupOpen">
    <template #body>
      <div v-if="!setupData" class="px-4 py-3">
        <UFormField size="sm" :label="t('user.twoStep.password')" required :error="setupError || undefined">
          <UInput v-model="setupPassword" class="w-full" icon="i-lucide-lock-keyhole" type="password" autocomplete="current-password" :disabled="setupPending" @keyup.enter="startSetup" />
        </UFormField>
      </div>
      <div v-else class="grid gap-4 px-4 py-4 sm:grid-cols-[164px_minmax(0,1fr)] sm:items-center">
        <div class="flex items-center justify-center rounded-lg border border-neutral-200 bg-white p-2.5 dark:border-neutral-700">
          <img :src="setupData.qrCodeDataUrl" :alt="t('user.twoStep.qrCode')" class="size-36 bg-white">
        </div>
        <div class="grid gap-3">
          <UFormField size="sm" :label="t('user.twoStep.manualKey')">
            <UInput :model-value="setupData.secret" readonly class="w-full font-mono text-xs" icon="i-lucide-key-round">
              <template #trailing>
                <UTooltip :text="t('common.copy')">
                  <UButton color="neutral" variant="ghost" size="xs" icon="i-lucide-copy" :aria-label="t('common.copy')" @click="copyText(setupData.secret)" />
                </UTooltip>
              </template>
            </UInput>
          </UFormField>
          <UFormField size="sm" :label="t('user.twoStep.authenticatorCode')" required :error="setupError || undefined">
            <UInput v-model="setupCode" class="w-full" icon="i-lucide-smartphone" inputmode="numeric" autocomplete="one-time-code" :disabled="confirmPending" @keyup.enter="confirmSetup" />
          </UFormField>
        </div>
      </div>
    </template>
    <template #footer>
      <div class="flex w-full justify-end">
        <UButton v-if="!setupData" color="primary" size="sm" trailing-icon="i-lucide-arrow-right" :loading="setupPending" :disabled="!setupPassword" @click="startSetup">{{ t('user.twoStep.continue') }}</UButton>
        <UButton v-else color="primary" size="sm" icon="i-lucide-shield-check" :loading="confirmPending" :disabled="!setupCode" @click="confirmSetup">{{ t('user.twoStep.confirm') }}</UButton>
      </div>
    </template>
  </UModal>

  <UModal :open="regenerateOpen" :title="t('user.twoStep.regenerate')" :ui="compactModalUi" @update:open="setRegenerateOpen">
    <template #body>
      <div class="px-4 py-3">
        <UFormField size="sm" :label="t('user.twoStep.code')" required :error="regenerateError || undefined">
          <UInput v-model="regenerateCode" class="w-full" icon="i-lucide-shield-keyhole" inputmode="numeric" autocomplete="one-time-code" :disabled="regeneratePending" @keyup.enter="regenerateRecoveryCodes" />
        </UFormField>
      </div>
    </template>
    <template #footer>
      <div class="flex w-full justify-end">
        <UButton color="primary" size="sm" icon="i-lucide-refresh-cw" :loading="regeneratePending" :disabled="!regenerateCode" @click="regenerateRecoveryCodes">{{ t('user.twoStep.regenerate') }}</UButton>
      </div>
    </template>
  </UModal>

  <UModal :open="disableOpen" :title="t('user.twoStep.disableTitle')" :ui="compactModalUi" @update:open="setDisableOpen">
    <template #body>
      <div class="grid gap-3 px-4 py-3">
        <UFormField size="sm" :label="t('user.twoStep.password')" required>
          <UInput v-model="disablePassword" class="w-full" icon="i-lucide-lock-keyhole" type="password" autocomplete="current-password" :disabled="disablePending" />
        </UFormField>
        <UFormField size="sm" :label="t('user.twoStep.code')" required :error="disableError || undefined">
          <UInput v-model="disableCode" class="w-full" icon="i-lucide-shield-keyhole" inputmode="numeric" autocomplete="one-time-code" :disabled="disablePending" @keyup.enter="disableTwoStepVerification" />
        </UFormField>
      </div>
    </template>
    <template #footer>
      <div class="flex w-full justify-end">
        <UButton color="error" size="sm" icon="i-lucide-shield-off" :loading="disablePending" :disabled="!disablePassword || !disableCode" @click="disableTwoStepVerification">{{ t('user.twoStep.disable') }}</UButton>
      </div>
    </template>
  </UModal>

  <UModal :open="recoveryOpen" :dismissible="false" :close="false" :title="t('user.twoStep.recoveryTitle')" :ui="recoveryModalUi">
    <template #body>
      <div class="px-4 py-3">
        <div class="grid grid-cols-2 gap-px overflow-hidden rounded-lg border border-neutral-200 bg-neutral-200 text-center font-mono text-sm dark:border-neutral-700 dark:bg-neutral-700">
          <span v-for="code in recoveryCodes" :key="code" class="bg-white px-3 py-2.5 dark:bg-neutral-900">{{ code }}</span>
        </div>
      </div>
    </template>
    <template #footer>
      <div class="flex w-full items-center justify-between gap-3">
        <UButton color="neutral" variant="soft" size="sm" icon="i-lucide-copy" @click="copyText(recoveryCodes.join('\n'))">
          {{ t('user.twoStep.copyCodes') }}
        </UButton>
        <UButton color="primary" size="sm" @click="finishRecoveryCodes">{{ t('user.twoStep.done') }}</UButton>
      </div>
    </template>
  </UModal>
</template>

<script setup lang="ts">
import type { AuthTwoStepSetupOut } from '~/composables/useAuth'
import { ApiError } from '~/composables/useApi'

const { t } = useI18n()
const toast = useToast()
const { user, setupTwoStep, confirmTwoStep, createTwoStepRecoveryCodes, disableTwoStep } = useAuth()

const compactModalUi = {
  content: 'w-[calc(100vw-2rem)] max-w-[22rem] sm:max-w-[22rem]',
  header: 'min-h-0 p-0 sm:p-0 px-3 py-2.5 sm:px-3 sm:py-2.5',
  title: 'text-sm font-semibold',
  close: 'top-1.5 end-1.5',
  body: 'p-0 sm:p-0',
  footer: 'p-0 sm:p-0 px-3 py-2.5 sm:px-3 sm:py-2.5'
}

const enabled = computed(() => Boolean(user.value?.user.twoStepEnabled))
const setupOpen = ref(false)
const regenerateOpen = ref(false)
const disableOpen = ref(false)
const recoveryOpen = ref(false)
const setupPassword = ref('')
const setupCode = ref('')
const setupData = ref<AuthTwoStepSetupOut | null>(null)
const setupPending = ref(false)
const confirmPending = ref(false)
const regenerateCode = ref('')
const regeneratePending = ref(false)
const disablePassword = ref('')
const disableCode = ref('')
const disablePending = ref(false)
const setupError = ref('')
const regenerateError = ref('')
const disableError = ref('')
const recoveryCodes = ref<string[]>([])
const setupModalUi = computed(() => ({
  ...compactModalUi,
  content: setupData.value ? 'w-[calc(100vw-2rem)] max-w-[30rem] sm:max-w-[30rem]' : compactModalUi.content
}))
const recoveryModalUi = {
  ...compactModalUi,
  content: 'w-[calc(100vw-2rem)] max-w-[26rem] sm:max-w-[26rem]'
}

function setSetupOpen(value: boolean) {
  setupOpen.value = value
  if (!value) resetSetup()
}

function resetSetup() {
  setupPassword.value = ''
  setupCode.value = ''
  setupData.value = null
  setupError.value = ''
}

function setRegenerateOpen(value: boolean) {
  regenerateOpen.value = value
  if (!value) {
    regenerateCode.value = ''
    regenerateError.value = ''
  }
}

function setDisableOpen(value: boolean) {
  disableOpen.value = value
  if (!value) {
    disablePassword.value = ''
    disableCode.value = ''
    disableError.value = ''
  }
}

async function startSetup() {
  setupPending.value = true
  setupError.value = ''
  try {
    setupData.value = await setupTwoStep(setupPassword.value)
  } catch (error) {
    setupError.value = errorMessage(error)
  } finally {
    setupPending.value = false
  }
}

async function confirmSetup() {
  if (!setupData.value) return
  confirmPending.value = true
  setupError.value = ''
  try {
    const data = await confirmTwoStep(setupData.value.challenge, setupCode.value)
    recoveryCodes.value = data.recoveryCodes
    setupOpen.value = false
    resetSetup()
    recoveryOpen.value = true
  } catch (error) {
    setupError.value = errorMessage(error)
  } finally {
    confirmPending.value = false
  }
}

async function regenerateRecoveryCodes() {
  regeneratePending.value = true
  regenerateError.value = ''
  try {
    const data = await createTwoStepRecoveryCodes(regenerateCode.value)
    recoveryCodes.value = data.recoveryCodes
    setRegenerateOpen(false)
    recoveryOpen.value = true
  } catch (error) {
    regenerateError.value = errorMessage(error)
  } finally {
    regeneratePending.value = false
  }
}

async function disableTwoStepVerification() {
  disablePending.value = true
  disableError.value = ''
  try {
    await disableTwoStep(disablePassword.value, disableCode.value)
    setDisableOpen(false)
    toast.add({ title: t('user.twoStep.status.disabled'), color: 'success', icon: 'i-lucide-circle-check' })
  } catch (error) {
    disableError.value = errorMessage(error)
  } finally {
    disablePending.value = false
  }
}

async function copyText(value: string) {
  if (typeof navigator === 'undefined' || !navigator.clipboard || !value) return
  try {
    await navigator.clipboard.writeText(value)
    toast.add({ title: t('common.copied'), color: 'success', icon: 'i-lucide-circle-check' })
  } catch {
    toast.add({ title: t('common.requestFailed'), color: 'error', icon: 'i-lucide-circle-alert' })
  }
}

function finishRecoveryCodes() {
  recoveryOpen.value = false
  recoveryCodes.value = []
}

function errorMessage(error: unknown) {
  return error instanceof ApiError ? error.message : t('common.requestFailed')
}
</script>

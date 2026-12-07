<template>
  <section class="app-card p-4 sm:p-5">
    <div class="flex min-w-0 flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
      <div class="flex min-w-0 items-start gap-4">
        <IamUserAvatar
          :id="user?.user.id"
          :username="user?.user.username"
          :avatar="user?.profile.avatar"
          :alt="displayName"
          size="xl"
        />
        <div class="min-w-0 pt-0.5">
          <div class="flex flex-wrap items-center gap-2">
            <p class="truncate text-xl font-semibold" :class="roleNameTextClass(user?.role, vipActive)">{{ displayName }}</p>
            <UBadge :color="roleBadgeColor(user?.role)" variant="soft">
              {{ roleDisplayName }}
            </UBadge>
            <UBadge v-if="vipActive" color="warning" variant="soft">
              VIP
            </UBadge>
            <UBadge color="success" variant="soft">
              {{ $t('user.status.normal') }}
            </UBadge>
          </div>
          <p class="mt-1 truncate text-sm text-neutral-500 dark:text-neutral-400">{{ user?.user.email || '-' }}</p>
        </div>
      </div>

      <dl class="grid gap-2 text-sm sm:grid-cols-2 lg:shrink-0">
        <div v-for="item in identityItems" :key="item.label" class="min-w-28 rounded-lg border border-neutral-200/75 bg-neutral-50/75 px-3 py-2 dark:border-neutral-800 dark:bg-neutral-950/60">
          <dt class="text-xs text-neutral-500 dark:text-neutral-400">{{ item.label }}</dt>
          <dd class="mt-1 whitespace-nowrap font-medium tabular-nums text-neutral-950 dark:text-white">{{ item.value }}</dd>
        </div>
      </dl>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { AuthUser } from '~/composables/useAuth'
import { formatDateTime } from '~/utils/format'
import { isVipActive, roleBadgeColor, roleNameTextClass } from '~/utils/ptVisual'

const props = defineProps<{
  user?: AuthUser | null
}>()

const { t, locale } = useI18n()

const displayName = computed(() => props.user?.user.username || t('user.fallbackName'))
const roleDisplayName = computed(() => props.user?.role.name || (props.user?.role.isStaff ? t('user.staff') : t('user.member')))
const vipActive = computed(() => isVipActive(props.user?.user.vipUntil))
const identityItems = computed(() => [
  {
    label: t('user.fields.id'),
    value: props.user?.user.id ? `#${props.user.user.id}` : '-'
  },
  {
    label: t('user.fields.createdAt'),
    value: formatDateTime(props.user?.user.createdAt, locale.value)
  }
])
</script>

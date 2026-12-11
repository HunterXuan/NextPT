<template>
  <div class="py-5">
    <div class="w-full space-y-4 px-3 sm:px-4 lg:px-6">
      <section class="app-banner flex flex-col gap-3 px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between sm:px-5">
        <div class="flex items-center gap-3">
          <span class="app-selected flex size-9 shrink-0 items-center justify-center rounded-lg border border-primary/20">
            <UIcon name="i-lucide-list-checks" class="size-4.5" />
          </span>
          <div>
            <h1 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('site.tasks.title') }}</h1>
            <p class="mt-0.5 text-xs text-neutral-500 dark:text-neutral-400">
              {{ pending ? $t('site.tasks.title') : $t('common.pagination.total', { total: filteredTasks.length }) }}
            </p>
          </div>
        </div>

        <nav v-if="taskCategories.length > 2" :class="[SEGMENTED_BANNER_TRACK_CLASS, 'flex-wrap']">
          <button
            v-for="category in taskCategories"
            :key="category"
            type="button"
            :class="segmentedItemClass(activeCategory === category)"
            :aria-pressed="activeCategory === category"
            @click="activeCategory = category"
          >
            <UIcon :name="categoryIcon(category)" class="size-3.5 shrink-0" />
            <span>{{ categoryLabel(category) }}</span>
          </button>
        </nav>
      </section>

      <div v-if="pending" class="grid gap-3.5 md:grid-cols-2 lg:grid-cols-3">
        <div v-for="index in 8" :key="index" class="app-card h-48 animate-pulse p-4">
          <div class="h-3 w-16 rounded bg-neutral-100 dark:bg-neutral-800" />
          <div class="mt-2.5 h-4 w-2/3 rounded bg-neutral-100 dark:bg-neutral-800" />
          <div class="mt-2 h-3 w-full rounded bg-neutral-100 dark:bg-neutral-800" />
          <div class="mt-6 h-1.5 w-full rounded-full bg-neutral-100 dark:bg-neutral-800" />
        </div>
      </div>

      <div v-else-if="errorMessage" class="app-card flex flex-col items-center justify-center px-4 py-12 text-center">
        <UIcon name="i-lucide-circle-alert" class="size-9 text-red-500" />
        <p class="mt-3 text-sm font-medium text-red-700 dark:text-red-200">{{ errorMessage }}</p>
        <UButton class="mt-4" color="neutral" variant="outline" size="sm" icon="i-lucide-refresh-cw" @click="() => { void load() }">
          {{ $t('common.retry') }}
        </UButton>
      </div>

      <div v-else-if="filteredTasks.length === 0" class="app-card flex flex-col items-center justify-center px-4 py-12 text-center">
        <UIcon name="i-lucide-clipboard-list" class="size-9 text-neutral-400 dark:text-neutral-500" />
        <p class="mt-3 text-sm text-neutral-500 dark:text-neutral-400">{{ $t('site.tasks.empty') }}</p>
      </div>

      <div v-else class="grid gap-3.5 md:grid-cols-2 lg:grid-cols-3">
        <article
          v-for="task in filteredTasks"
          :key="task.key"
          class="app-card app-card-interactive flex flex-col justify-between gap-4 p-4"
          :class="task.userTask?.status === TaskStatus.Completed ? 'ring-1 ring-primary/30' : ''"
        >
          <div>
            <div class="flex items-start justify-between gap-3">
              <div class="flex min-w-0 items-center gap-2.5">
                <span class="flex size-9 shrink-0 items-center justify-center rounded-lg border" :class="categoryToneClass(taskCategory(task))">
                  <UIcon :name="categoryIcon(taskCategory(task))" class="size-4.5" />
                </span>
                <div class="min-w-0">
                  <p class="text-[11px] font-medium text-neutral-500 dark:text-neutral-400">{{ categoryLabel(taskCategory(task)) }}</p>
                  <div class="mt-0.5 flex flex-wrap items-center gap-1.5">
                    <h2 class="max-w-full truncate text-sm font-semibold text-neutral-950 dark:text-white">{{ taskName(task) }}</h2>
                    <UBadge :color="statusColor(task)" variant="soft" size="xs">{{ statusLabel(task) }}</UBadge>
                  </div>
                </div>
              </div>
              <div class="flex shrink-0 items-center gap-1 rounded-full border border-amber-200/80 bg-amber-50 px-2.5 py-0.5 text-xs font-semibold tabular-nums text-amber-700 dark:border-amber-500/25 dark:bg-amber-500/14 dark:text-amber-300">
                <UIcon :name="rewardIcon(task)" class="size-3.5 shrink-0" />
                <span>{{ rewardsLabel(task) }}</span>
              </div>
            </div>

            <p v-if="taskDescription(task)" class="mt-3 line-clamp-2 text-xs leading-5 text-neutral-500 dark:text-neutral-400">{{ taskDescription(task) }}</p>

            <div v-if="task.userTask" class="mt-4">
              <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 text-xs">
                <span class="font-medium tabular-nums text-neutral-700 dark:text-neutral-200">{{ progressLabel(task) }}</span>
                <span class="font-semibold tabular-nums text-primary">{{ progressPercent(task) }}%</span>
              </div>
              <div class="mt-2 h-1.5 overflow-hidden rounded-full bg-neutral-100 dark:bg-neutral-800">
                <div class="h-full rounded-full bg-primary transition-[width]" :style="{ width: `${progressPercent(task)}%` }" />
              </div>
              <p v-if="task.userTask.cycleEndedAt" class="mt-1.5 text-[11px] tabular-nums text-neutral-400 dark:text-neutral-500">
                {{ $t('site.tasks.endsAt', { time: formatDateTime(task.userTask.cycleEndedAt, locale) }) }}
              </p>
            </div>
            <div v-else class="mt-4 rounded-md border border-neutral-100 bg-neutral-50/75 px-3 py-2 text-xs text-neutral-600 dark:border-neutral-800/80 dark:bg-neutral-950/50 dark:text-neutral-300">
              {{ taskRuleLabel(task) }}
            </div>
          </div>

          <div class="flex min-h-7 items-center justify-end border-t border-neutral-100 pt-3 dark:border-neutral-800">
            <UButton v-if="!task.userTask" color="primary" variant="soft" size="sm" icon="i-lucide-hand" :loading="workingKey === task.key" :disabled="!task.enabled || workingKey !== ''" @click="claim(task)">{{ $t('site.tasks.claim') }}</UButton>
            <UButton v-else-if="task.userTask.status === TaskStatus.Completed" color="primary" size="sm" icon="i-lucide-gift" :loading="workingKey === task.key" :disabled="workingKey !== ''" @click="claimReward(task)">{{ $t('site.tasks.claimReward') }}</UButton>
            <span v-else class="text-xs font-medium text-neutral-400 dark:text-neutral-500">{{ statusLabel(task) }}</span>
          </div>
        </article>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { SEGMENTED_BANNER_TRACK_CLASS, segmentedItemClass } from '~/utils/segmented'
import type { SiteTask } from '~/composables/useSite'
import type { AuthRoleItem } from '~/composables/useAuth'
import { ApiError } from '~/composables/useApi'
import { formatBytes, formatDateTime, localizeI18nName } from '~/utils/format'

const TaskStatus = {
  Active: 0,
  Completed: 1,
  Rewarded: 2,
  Expired: 3
} as const

definePageMeta({ middleware: 'auth' })
const { t, locale } = useI18n()
const toast = useToast()
const siteApi = useSite()
const { listRoles, fetchUser } = useAuth()
const tasks = ref<SiteTask[]>([])
const roles = ref<AuthRoleItem[]>([])
const pending = ref(true)
const errorMessage = ref('')
const workingKey = ref('')
const activeCategory = ref<TaskCategory>('all')

type TaskCategory = 'all' | 'publishing' | 'sharing' | 'growth'

const taskCategories = computed<TaskCategory[]>(() => {
  const categories: TaskCategory[] = ['all']
  for (const category of ['publishing', 'sharing', 'growth'] as const) {
    if (tasks.value.some(task => taskCategory(task) === category)) categories.push(category)
  }
  return categories
})
const filteredTasks = computed(() => activeCategory.value === 'all'
  ? tasks.value
  : tasks.value.filter(task => taskCategory(task) === activeCategory.value))

useSeoMeta({ title: () => t('site.tasks.title'), robots: 'noindex, nofollow' })
onMounted(() => {
  void load()
})

async function load(silent = false) {
  if (!silent) pending.value = true
  errorMessage.value = ''
  try {
    const [taskData, roleData] = await Promise.all([
      siteApi.listTasks(),
      roles.value.length > 0 ? Promise.resolve({ roles: roles.value }) : listRoles().catch(() => ({ roles: [] }))
    ])
    tasks.value = taskData.list || []
    roles.value = roleData.roles || []
    if (!taskCategories.value.includes(activeCategory.value)) activeCategory.value = 'all'
  } catch (error: unknown) {
    if (!silent) {
      errorMessage.value = error instanceof ApiError ? error.message : t('common.requestFailed')
    }
  } finally {
    pending.value = false
  }
}

async function claim(task: SiteTask) {
  if (workingKey.value) return
  workingKey.value = task.key
  try {
    await siteApi.claimTask(task.key)
    toast.add({ title: t('site.tasks.claimed'), color: 'success', icon: 'i-lucide-circle-check' })
    await load(true)
  } catch (error: unknown) {
    toast.add({ title: error instanceof ApiError ? error.message : t('common.requestFailed'), color: 'error', icon: 'i-lucide-circle-alert' })
  } finally {
    workingKey.value = ''
  }
}

async function claimReward(task: SiteTask) {
  if (!task.userTask || workingKey.value) return
  workingKey.value = task.key
  try {
    await siteApi.claimTaskReward(task.userTask.id)
    toast.add({ title: t('site.tasks.rewarded'), color: 'success', icon: 'i-lucide-circle-check' })
    await Promise.allSettled([load(true), fetchUser()])
  } catch (error: unknown) {
    toast.add({ title: error instanceof ApiError ? error.message : t('common.requestFailed'), color: 'error', icon: 'i-lucide-circle-alert' })
  } finally {
    workingKey.value = ''
  }
}

function taskName(task: SiteTask) { return localizeI18nName(task.nameI18n, locale.value, task.key) }
function taskDescription(task: SiteTask) {
  const description = localizeI18nName(task.descriptionI18n, locale.value, '')
  return description === taskName(task) ? '' : description
}
function statusLabel(task: SiteTask) {
  if (!task.userTask) return task.enabled ? t('site.tasks.status.available') : t('site.tasks.status.disabled')
  return t(`site.tasks.status.${['active', 'completed', 'rewarded', 'expired'][task.userTask.status] || 'active'}`)
}
function statusColor(task: SiteTask) {
  const status = task.userTask?.status
  if (status === TaskStatus.Completed || status === TaskStatus.Rewarded) return 'success'
  if (status === TaskStatus.Expired || !task.enabled) return 'neutral'
  return 'primary'
}
function progressPercent(task: SiteTask) {
  const item = task.userTask
  if (!item || item.target <= 0) return 0
  return Math.min(100, Math.round(item.progress / item.target * 100))
}
function progressLabel(task: SiteTask) {
  const item = task.userTask
  if (!item) return ''
  if (task.rule.type === 'iam.role_level_reached') return taskRuleLabel(task)
  if (task.rule.type === 'tracker.uploaded') return `${formatBytes(item.progress)} / ${formatBytes(item.target)}`
  if (task.rule.type === 'tracker.seed_duration') return `${formatHours(item.progress)} / ${formatHours(item.target)}`
  return `${item.progress} / ${item.target}`
}
function rewardIcon(task: SiteTask) {
  const firstType = task.rewards[0]?.type
  if (firstType === 'vip') return 'i-lucide-crown'
  if (firstType === 'invite') return 'i-lucide-ticket-plus'
  return 'i-lucide-coins'
}
function rewardsLabel(task: SiteTask) { return task.rewards.map(reward => t(`site.tasks.rewards.${reward.type}`, { amount: reward.amount })).join(' · ') }
function taskRuleLabel(task: SiteTask) {
  if (task.rule.type === 'catalog.torrent_published') return t('site.tasks.rules.torrents', { value: task.rule.target })
  if (task.rule.type === 'tracker.seed_duration') return t('site.tasks.rules.seedHours', { value: task.rule.target })
  if (task.rule.type === 'tracker.uploaded') return t('site.tasks.rules.uploaded', { value: task.rule.target })
  if (task.rule.type === 'iam.role_level_reached') {
    const role = roles.value.find(item => item.level === task.rule.target)
    return role
      ? t('site.tasks.rules.roleLevel', { value: localizeI18nName(role.nameI18N, locale.value, role.name) })
      : t('site.tasks.rules.roleLevelFallback')
  }
  return ''
}
function taskCategory(task: SiteTask): Exclude<TaskCategory, 'all'> {
  if (task.rule.type === 'catalog.torrent_published') return 'publishing'
  if (task.rule.type === 'iam.role_level_reached') return 'growth'
  return 'sharing'
}
function categoryLabel(category: TaskCategory) { return t(`site.tasks.categories.${category}`) }
function categoryIcon(category: TaskCategory) {
  if (category === 'publishing') return 'i-lucide-upload'
  if (category === 'sharing') return 'i-lucide-share-2'
  if (category === 'growth') return 'i-lucide-trending-up'
  return 'i-lucide-layout-grid'
}
function categoryToneClass(category: Exclude<TaskCategory, 'all'>) {
  if (category === 'publishing') return 'border-sky-200/80 bg-sky-50 text-sky-600 dark:border-sky-500/25 dark:bg-sky-500/15 dark:text-sky-300'
  if (category === 'sharing') return 'border-emerald-200/80 bg-emerald-50 text-emerald-600 dark:border-emerald-500/25 dark:bg-emerald-500/15 dark:text-emerald-300'
  return 'border-violet-200/80 bg-violet-50 text-violet-600 dark:border-violet-500/25 dark:bg-violet-500/15 dark:text-violet-300'
}
function formatHours(seconds: number) { return t('site.tasks.hours', { value: Math.floor(seconds / 3600) }) }
</script>

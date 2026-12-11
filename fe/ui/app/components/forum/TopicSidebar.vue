<template>
  <aside class="app-sticky-offset app-sticky-scroll space-y-4 lg:sticky lg:-mx-1.5 lg:max-h-[calc(100vh-var(--app-sticky-top,5rem)-1rem)] lg:overflow-y-auto lg:px-1.5 lg:pb-2">
    <section class="app-card overflow-hidden">
      <div class="flex items-center gap-2 border-b border-neutral-200/80 px-4 py-3 dark:border-neutral-800/80">
        <UIcon name="i-lucide-file-text" class="size-4 shrink-0 text-primary" />
        <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ t('forum.detail.info.title') }}</h2>
      </div>

      <dl class="space-y-2.5 p-4 text-sm">
        <div class="flex items-center justify-between gap-3">
          <dt class="text-neutral-500 dark:text-neutral-400">{{ t('forum.detail.info.topic') }}</dt>
          <dd class="font-medium tabular-nums text-neutral-950 dark:text-white">#{{ topic.id }}</dd>
        </div>
        <div class="flex items-center justify-between gap-3">
          <dt class="text-neutral-500 dark:text-neutral-400">{{ t('forum.detail.info.views') }}</dt>
          <dd class="font-medium tabular-nums text-neutral-950 dark:text-white">{{ numberFormatter.format(topic.views) }}</dd>
        </div>
        <div class="flex items-center justify-between gap-3">
          <dt class="text-neutral-500 dark:text-neutral-400">{{ t('forum.detail.info.replies') }}</dt>
          <dd class="font-medium tabular-nums text-neutral-950 dark:text-white">{{ numberFormatter.format(topic.replyCount) }}</dd>
        </div>
        <div class="flex items-center justify-between gap-3">
          <dt class="text-neutral-500 dark:text-neutral-400">{{ t('forum.detail.info.status') }}</dt>
          <dd class="flex flex-wrap justify-end gap-1">
            <UBadge v-if="topic.isSticky" color="warning" variant="soft" size="xs">{{ t('forum.detail.info.statusSticky') }}</UBadge>
            <UBadge v-if="topic.isLocked" color="neutral" variant="soft" size="xs">{{ t('forum.detail.info.statusLocked') }}</UBadge>
            <UBadge v-if="!topic.isSticky && !topic.isLocked" color="success" variant="soft" size="xs">{{ t('forum.detail.info.statusNormal') }}</UBadge>
          </dd>
        </div>
      </dl>
    </section>

    <RewardPanel
      :title="t('forum.detail.reward.title')"
      :source-key="topic.id"
      success-key="forum.detail.reward.success"
      :load-rewards="loadRewards"
      :submit-reward="submitReward"
    />

    <details v-if="canManageTopic" class="app-card group overflow-hidden">
      <summary class="flex cursor-pointer list-none items-center justify-between gap-3 px-4 py-3.5 transition hover:bg-neutral-50 [&::-webkit-details-marker]:hidden dark:hover:bg-neutral-800/60">
        <span class="flex min-w-0 items-center gap-2 text-sm font-semibold text-neutral-950 dark:text-white">
          <UIcon name="i-lucide-sliders-horizontal" class="size-4 shrink-0 text-primary" />
          {{ t('forum.detail.admin.title') }}
        </span>
        <UIcon name="i-lucide-chevron-down" class="size-4 shrink-0 text-neutral-400 transition-transform group-open:rotate-180" />
      </summary>

      <div class="space-y-4 border-t border-neutral-200/80 p-4 dark:border-neutral-800/80">
        <div class="grid grid-cols-2 gap-2">
          <UButton
            color="neutral"
            variant="outline"
            size="sm"
            class="justify-center"
            :icon="topic.isLocked ? 'i-lucide-lock-open' : 'i-lucide-lock'"
            :loading="adminActionPending === 'lock'"
            :disabled="Boolean(adminActionPending)"
            @click="$emit('adminAction', topic.isLocked ? 'unlock' : 'lock')"
          >
            {{ topic.isLocked ? t('forum.detail.admin.unlock') : t('forum.detail.admin.lock') }}
          </UButton>
          <UButton
            color="neutral"
            variant="outline"
            size="sm"
            class="justify-center"
            :icon="topic.isSticky ? 'i-lucide-pin-off' : 'i-lucide-pin'"
            :loading="adminActionPending === 'pin'"
            :disabled="Boolean(adminActionPending)"
            @click="$emit('adminAction', topic.isSticky ? 'unpin' : 'pin')"
          >
            {{ topic.isSticky ? t('forum.detail.admin.unpin') : t('forum.detail.admin.pin') }}
          </UButton>
        </div>

        <form class="grid gap-2 border-t border-neutral-200/80 pt-4 dark:border-neutral-800/80" @submit.prevent="$emit('move')">
          <UFormField :label="t('forum.detail.admin.moveTo')">
            <USelect
              :model-value="moveNodeIdValue"
              class="w-full"
              size="sm"
              :items="adminNodeOptions"
              value-key="value"
              :disabled="adminNodesPending || Boolean(adminActionPending)"
              @update:model-value="moveNodeIdValue = Number($event || 0)"
            />
          </UFormField>
          <UButton type="submit" color="primary" variant="soft" size="sm" block icon="i-lucide-move-right" :loading="adminActionPending === 'move'" :disabled="Boolean(adminActionPending) || !moveNodeIdValue || moveNodeIdValue === topic.nodeId">
            {{ t('forum.detail.admin.move') }}
          </UButton>
        </form>

        <UAlert
          v-if="adminError"
          color="error"
          variant="soft"
          icon="i-lucide-circle-alert"
          :title="adminError"
        />

        <div class="border-t border-neutral-200/80 pt-4 dark:border-neutral-800/80">
          <UPopover
            :open="deleteConfirmOpen"
            :content="{ side: 'top', align: 'center', sideOffset: 8 }"
            :ui="{ content: 'w-72 p-3' }"
            @update:open="setDeleteConfirmOpen"
          >
            <UButton color="error" variant="soft" size="sm" icon="i-lucide-trash-2" block :loading="adminActionPending === 'delete'" :disabled="Boolean(adminActionPending)">
              {{ t('forum.detail.admin.delete') }}
            </UButton>

            <template #content="{ close }">
              <div class="space-y-3">
                <p class="text-sm font-medium text-neutral-950 dark:text-white">
                  {{ t('forum.detail.admin.confirmDelete') }}
                </p>
                <div class="flex justify-end gap-2">
                  <UButton color="neutral" variant="ghost" size="xs" type="button" :disabled="adminActionPending === 'delete'" @click="closeDeletePopover(close)">
                    {{ t('common.cancel') }}
                  </UButton>
                  <UButton color="error" size="xs" type="button" icon="i-lucide-trash-2" :loading="adminActionPending === 'delete'" :disabled="adminActionPending === 'delete'" @click="$emit('delete')">
                    {{ t('forum.detail.admin.delete') }}
                  </UButton>
                </div>
              </div>
            </template>
          </UPopover>
        </div>
      </div>
    </details>
  </aside>
</template>

<script setup lang="ts">
import type { AdminForumCategory, AdminForumNode } from '~/composables/useAdmin'
import type { ForumRewardListOut, ForumTopicDetail } from '~/composables/useForum'
import { localizeI18nName } from '~/utils/format'

type TopicAdminAction = 'lock' | 'unlock' | 'pin' | 'unpin'
type RewardLoader = (page: number, size: number) => Promise<ForumRewardListOut>
type RewardSubmitter = (amount: number) => Promise<void>

const props = withDefaults(defineProps<{
  topic: ForumTopicDetail
  canManageTopic?: boolean
  moveNodeId: number
  adminNodes: AdminForumNode[]
  adminCategories: AdminForumCategory[]
  adminNodesPending?: boolean
  adminActionPending?: string
  adminError?: string
  loadRewards: RewardLoader
  submitReward: RewardSubmitter
}>(), {
  canManageTopic: false,
  adminNodesPending: false,
  adminActionPending: '',
  adminError: ''
})

const emit = defineEmits<{
  'update:moveNodeId': [value: number]
  adminAction: [action: TopicAdminAction]
  move: []
  delete: []
}>()

const { t, locale } = useI18n()

const deleteConfirmOpen = ref(false)
const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const moveNodeIdValue = computed({
  get: () => props.moveNodeId,
  set: (value) => emit('update:moveNodeId', value)
})

watch(() => props.adminActionPending, (pending, prev) => {
  if (prev === 'delete' && !pending && !props.adminError) {
    deleteConfirmOpen.value = false
  }
})

const adminNodeGroups = computed(() => {
  const nodesByCategory = new Map<number, AdminForumNode[]>()
  for (const node of props.adminNodes) {
    const nodes = nodesByCategory.get(node.categoryId) || []
    nodes.push(node)
    nodesByCategory.set(node.categoryId, nodes)
  }

  const groups = props.adminCategories
    .map((category) => ({
      key: `category:${category.id}`,
      name: adminCategoryName(category),
      nodes: nodesByCategory.get(category.id) || []
    }))
    .filter((group) => group.nodes.length > 0)

  const groupedNodeIds = new Set(groups.flatMap((group) => group.nodes.map((node) => node.id)))
  const uncategorizedNodes = props.adminNodes.filter((node) => !groupedNodeIds.has(node.id))
  if (uncategorizedNodes.length > 0) {
    groups.push({
      key: 'category:unknown',
      name: t('forum.fallback.category'),
      nodes: uncategorizedNodes
    })
  }

  return groups
})
const adminNodeOptions = computed(() => adminNodeGroups.value.flatMap(group => group.nodes.map(node => ({
  value: node.id,
  label: `${group.name} / ${forumNodeName(node)}`
}))))

function forumNodeName(node: AdminForumNode) {
  return localizeI18nName(node.nameI18N as Record<string, string>, locale.value, node.slug || `#${node.id}`)
}

function adminCategoryName(category: AdminForumCategory) {
  return localizeI18nName(category.nameI18N as Record<string, string>, locale.value, t('forum.fallback.category'))
}

function setDeleteConfirmOpen(value: boolean) {
  if (props.adminActionPending === 'delete') return
  deleteConfirmOpen.value = value
}

function closeDeletePopover(close?: () => void) {
  deleteConfirmOpen.value = false
  close?.()
}
</script>

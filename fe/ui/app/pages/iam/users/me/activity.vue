<template>
  <div class="py-5">
    <div class="w-full space-y-4 px-3 sm:px-4 lg:px-6">
      <IamUserCenterHeader />

      <div class="flex flex-wrap items-center gap-1 rounded-xl border border-neutral-200/80 bg-white/85 p-1.5 shadow-2xs dark:border-neutral-800/80 dark:bg-neutral-900/75">
        <button
          v-for="tab in activityTabs"
          :key="tab.value"
          type="button"
          class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition-colors"
          :class="activeTab === tab.value
            ? 'app-selected'
            : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
          :aria-pressed="activeTab === tab.value"
          @click="setActiveTab(tab.value)"
        >
          <UIcon :name="tab.icon" class="size-3.5 shrink-0" />
          <span>{{ tab.label }}</span>
        </button>
      </div>

      <IamUserTrafficTrend v-if="visitedTabs.includes('trend')" v-show="activeTab === 'trend'" />
      <IamUserTorrents v-if="visitedTabs.includes('torrents')" v-show="activeTab === 'torrents'" />
      <IamUserPeers v-if="visitedTabs.includes('peers')" v-show="activeTab === 'peers'" />
      <IamUserSnatches v-if="visitedTabs.includes('snatches')" v-show="activeTab === 'snatches'" />
    </div>
  </div>
</template>

<script setup lang="ts">
type ActivityTab = 'trend' | 'torrents' | 'peers' | 'snatches'

definePageMeta({
  middleware: 'auth'
})

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const activityTabs = computed(() => [
  { value: 'trend' as const, label: t('user.trafficHistory.title'), icon: 'i-lucide-chart-line' },
  { value: 'torrents' as const, label: t('user.torrents.title'), icon: 'i-lucide-upload' },
  { value: 'peers' as const, label: t('user.peers.title'), icon: 'i-lucide-radio-tower' },
  { value: 'snatches' as const, label: t('user.snatches.title'), icon: 'i-lucide-history' }
])

const activeTab = ref<ActivityTab>(normalizeTab(route.query.tab))
const visitedTabs = ref<ActivityTab[]>([activeTab.value])

watch(
  () => route.query.tab,
  (tab) => {
    const next = normalizeTab(tab)
    activeTab.value = next
    if (!visitedTabs.value.includes(next)) {
      visitedTabs.value.push(next)
    }
  }
)

function normalizeTab(value: unknown): ActivityTab {
  if (value === 'torrents' || value === 'peers' || value === 'snatches') return value
  return 'trend'
}

function setActiveTab(tab: ActivityTab) {
  if (activeTab.value === tab) return
  const query = { ...route.query }
  if (tab === 'trend') {
    delete query.tab
  } else {
    query.tab = tab
  }
  router.replace({ query })
}

useSeoMeta({
  title: () => t('user.nav.activity'),
  robots: 'noindex, nofollow'
})
</script>

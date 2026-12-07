<template>
  <div class="py-5">
    <div class="w-full space-y-4 px-3 sm:px-4 lg:px-6">
      <IamUserCenterHeader />

      <div class="grid gap-4 xl:grid-cols-[220px_minmax(0,1fr)] xl:items-start">
        <aside class="app-sticky-offset xl:sticky">
          <nav class="app-card flex gap-1.5 overflow-x-auto p-1.5 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden xl:block xl:space-y-1 xl:overflow-visible">
            <button
              v-for="tab in activityTabs"
              :key="tab.value"
              type="button"
              class="flex min-w-max items-center gap-2.5 rounded-md px-3 py-2 text-left text-sm transition xl:w-full xl:min-w-0"
              :class="activeTab === tab.value
                ? 'app-selected'
                : 'text-neutral-600 hover:bg-neutral-50 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
              :aria-current="activeTab === tab.value ? 'page' : undefined"
              @click="setActiveTab(tab.value)"
            >
              <span
                class="flex size-7 shrink-0 items-center justify-center rounded-md"
                :class="activeTab === tab.value
                  ? 'bg-default text-primary'
                  : 'bg-neutral-100 text-neutral-500 dark:bg-neutral-800 dark:text-neutral-400'"
              >
                <UIcon :name="tab.icon" class="size-3.5" />
              </span>
              <span class="truncate font-medium">{{ tab.label }}</span>
            </button>
          </nav>
        </aside>

        <main class="min-w-0">
          <IamUserTrafficTrend v-if="visitedTabs.includes('trend')" v-show="activeTab === 'trend'" />
          <IamUserTorrents v-if="visitedTabs.includes('torrents')" v-show="activeTab === 'torrents'" />
          <IamUserPeers v-if="visitedTabs.includes('peers')" v-show="activeTab === 'peers'" />
          <IamUserSnatches v-if="visitedTabs.includes('snatches')" v-show="activeTab === 'snatches'" />
        </main>
      </div>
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
  const raw = Array.isArray(value) ? value[0] : value
  if (raw === 'torrents' || raw === 'peers' || raw === 'snatches') return raw
  return 'trend'
}

function setActiveTab(tab: ActivityTab) {
  if (activeTab.value === tab) return
  activeTab.value = tab
  if (!visitedTabs.value.includes(tab)) {
    visitedTabs.value.push(tab)
  }
  const query = { ...route.query }
  if (tab === 'trend') {
    delete query.tab
  } else {
    query.tab = tab
  }
  void router.replace({ query })
}

useSeoMeta({
  title: () => t('user.activity.metaTitle'),
  robots: 'noindex, nofollow'
})
</script>

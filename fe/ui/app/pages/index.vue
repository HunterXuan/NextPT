<template>
  <div>
    <HomeGuestLanding v-if="!isLoggedIn" />

    <section v-else class="py-5">
      <div class="w-full space-y-4 px-3 sm:px-4 lg:px-6">
        <HomeAnnouncementBanner :claimable-task-count="claimableTaskCount" />

        <div class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_340px] xl:items-start">
          <HomeDashboardFeeds>
            <template #middle>
              <SiteChatBox
                v-if="hasPermission(Permission.SiteChatMessageRead)"
                :can-send="hasPermission(Permission.SiteChatMessageCreate)"
              />
            </template>
          </HomeDashboardFeeds>

          <aside class="space-y-4 xl:sticky xl:top-20">
            <HomeMemberOverviewCard :claimable-task-count="claimableTaskCount" />

            <HomeDailyCheckinCard />
          </aside>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
const { siteName } = useSiteBranding()
const { t } = useI18n()
const { isLoggedIn, hasPermission } = useAuth()
const siteApi = useSite()

const claimableTaskCount = ref(0)

onMounted(() => {
  if (isLoggedIn.value) {
    void loadClaimableTasks()
  }
})

watch(isLoggedIn, (value) => {
  if (value) {
    void loadClaimableTasks()
    return
  }
  claimableTaskCount.value = 0
})

async function loadClaimableTasks() {
  try {
    const data = await siteApi.listTasks()
    claimableTaskCount.value = (data.list || []).filter(task => task.userTask?.status === 1).length
  } catch {
    claimableTaskCount.value = 0
  }
}

useSeoMeta({
  title: t('home.metaTitle'),
  description: () => t('home.metaDescription', { siteName: siteName.value })
})
</script>

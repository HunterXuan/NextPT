<template>
  <div class="min-h-[calc(100vh-4rem)] py-5">
    <div class="w-full px-3 sm:px-4 lg:px-6">
      <div class="space-y-4">
        <IamUserTrafficTrend />
        <IamUserTorrents />
        <IamUserPeers />
        <IamUserSnatches />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({
  middleware: 'auth'
})

const { t } = useI18n()

useSeoMeta({
  title: t('user.nav.activity'),
  robots: 'noindex, nofollow'
})
</script>

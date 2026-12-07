<template>
  <div class="py-5">
    <div class="w-full space-y-4 px-3 sm:px-4 lg:px-6">
      <IamUserCenterHeader />
      <IamUserBonusLogs />
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({
  middleware: 'auth'
})

const { t } = useI18n()

useSeoMeta({
  title: () => t('user.bonusLogs.title'),
  robots: 'noindex, nofollow'
})
</script>

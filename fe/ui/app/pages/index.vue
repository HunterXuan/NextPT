<template>
  <div>
    <template v-if="!isLoggedIn">
      <section class="relative isolate overflow-hidden bg-neutral-950 text-white">
        <img
          src="/images/home-hero.png"
          alt=""
          class="absolute inset-0 -z-10 h-full w-full object-cover"
        >
        <div class="absolute inset-0 -z-10 bg-neutral-950/62" />

        <div class="mx-auto flex min-h-[calc(100svh-9rem)] max-w-7xl items-center px-4 py-16 sm:px-6 lg:min-h-[calc(100svh-4rem)] lg:px-8 lg:py-20">
          <div class="max-w-3xl">
            <p class="inline-flex items-center gap-2 rounded-md border border-white/15 bg-white/10 px-3 py-1.5 text-xs font-medium text-primary-100 backdrop-blur">
              <UIcon name="i-lucide-sparkles" class="size-4 text-amber-300" />
              {{ $t('home.guest.eyebrow') }}
            </p>
            <h1 class="mt-5 text-4xl font-semibold leading-tight sm:text-5xl lg:text-6xl">
              {{ $t('home.guest.title', { siteName }) }}
            </h1>
            <p class="mt-5 max-w-2xl text-base leading-7 text-neutral-200 sm:text-lg">
              {{ $t('home.guest.description') }}
            </p>

            <div class="mt-8 flex flex-col gap-3 sm:flex-row">
              <UButton color="primary" size="lg" icon="i-lucide-user-plus" :to="localePath('/register')">
                {{ $t('home.guest.primaryAction') }}
              </UButton>
              <UButton color="neutral" variant="outline" size="lg" icon="i-lucide-log-in" :to="localePath('/login')">
                {{ $t('home.guest.secondaryAction') }}
              </UButton>
            </div>

            <dl class="mt-10 grid max-w-2xl grid-cols-1 gap-3 sm:grid-cols-3">
              <div v-for="item in guestStats" :key="item.label" class="rounded-lg border border-white/12 bg-white/10 px-4 py-3 backdrop-blur">
                <dt class="text-xs font-medium text-neutral-300">{{ item.label }}</dt>
                <dd class="mt-1 text-lg font-semibold text-white">{{ item.value }}</dd>
              </div>
            </dl>
          </div>
        </div>
      </section>

      <section class="bg-white py-14 dark:bg-neutral-950">
        <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div class="max-w-2xl">
            <p class="text-sm font-medium text-primary-600 dark:text-primary-400">{{ $t('home.guest.features.eyebrow') }}</p>
            <h2 class="mt-2 text-2xl font-semibold text-neutral-950 dark:text-white">{{ $t('home.guest.features.title') }}</h2>
            <p class="mt-3 text-sm leading-6 text-neutral-600 dark:text-neutral-300">{{ $t('home.guest.features.description') }}</p>
          </div>

          <div class="mt-8 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            <article v-for="feature in guestFeatures" :key="feature.title" class="app-card app-card-interactive p-5">
              <span class="flex size-10 items-center justify-center rounded-lg" :class="feature.iconClass">
                <UIcon :name="feature.icon" class="size-5" />
              </span>
              <h3 class="mt-4 text-base font-semibold text-neutral-950 dark:text-white">{{ feature.title }}</h3>
              <p class="mt-2 text-sm leading-6 text-neutral-600 dark:text-neutral-300">{{ feature.description }}</p>
            </article>
          </div>
        </div>
      </section>

      <section class="border-y border-neutral-200/80 bg-neutral-50/70 py-14 dark:border-neutral-800 dark:bg-neutral-900/40">
        <div class="mx-auto grid max-w-7xl gap-10 px-4 sm:px-6 lg:grid-cols-[360px_minmax(0,1fr)] lg:px-8">
          <div>
            <p class="text-sm font-medium text-primary-600 dark:text-primary-400">{{ $t('home.guest.flow.eyebrow') }}</p>
            <h2 class="mt-2 text-2xl font-semibold text-neutral-950 dark:text-white">{{ $t('home.guest.flow.title') }}</h2>
            <p class="mt-3 text-sm leading-6 text-neutral-600 dark:text-neutral-300">{{ $t('home.guest.flow.description') }}</p>
          </div>

          <div class="grid gap-3 md:grid-cols-2">
            <article v-for="(step, index) in guestFlow" :key="step.title" class="app-card p-5">
              <p class="text-xs font-semibold text-primary-600 dark:text-primary-400">{{ numberFormatter.format(index + 1) }}</p>
              <h3 class="mt-2 text-base font-semibold text-neutral-950 dark:text-white">{{ step.title }}</h3>
              <p class="mt-2 text-sm leading-6 text-neutral-600 dark:text-neutral-300">{{ step.description }}</p>
            </article>
          </div>
        </div>
      </section>

      <section class="bg-white py-14 dark:bg-neutral-950">
        <div class="mx-auto grid max-w-7xl gap-10 px-4 sm:px-6 lg:grid-cols-[minmax(0,1fr)_420px] lg:px-8">
          <div>
            <p class="text-sm font-medium text-primary-600 dark:text-primary-400">{{ $t('home.guest.faq.eyebrow') }}</p>
            <h2 class="mt-2 text-2xl font-semibold text-neutral-950 dark:text-white">{{ $t('home.guest.faq.title') }}</h2>
            <div class="app-card mt-6 divide-y divide-neutral-200/80 dark:divide-neutral-800/80">
              <details v-for="item in guestFaqs" :key="item.question" class="group px-4 py-4">
                <summary class="flex cursor-pointer list-none items-center justify-between gap-4 text-sm font-semibold text-neutral-950 dark:text-white">
                  {{ item.question }}
                  <UIcon name="i-lucide-chevron-down" class="size-4 shrink-0 text-neutral-400 transition group-open:rotate-180" />
                </summary>
                <p class="mt-3 text-sm leading-6 text-neutral-600 dark:text-neutral-300">{{ item.answer }}</p>
              </details>
            </div>
          </div>

          <aside class="app-banner p-6">
            <UIcon name="i-lucide-ticket-plus" class="size-8 text-primary-500" />
            <h2 class="mt-5 text-xl font-semibold text-neutral-950 dark:text-white">{{ $t('home.guest.cta.title') }}</h2>
            <p class="mt-3 text-sm leading-6 text-neutral-600 dark:text-neutral-300">{{ $t('home.guest.cta.description') }}</p>
            <div class="mt-6 grid gap-3">
              <UButton color="primary" icon="i-lucide-user-plus" block :to="localePath('/register')">
                {{ $t('home.guest.primaryAction') }}
              </UButton>
              <UButton color="neutral" variant="outline" icon="i-lucide-log-in" block :to="localePath('/login')">
                {{ $t('home.guest.secondaryAction') }}
              </UButton>
            </div>
          </aside>
        </div>
      </section>
    </template>

    <template v-else>
      <section class="min-h-[calc(100vh-4rem)] py-5">
        <div class="w-full space-y-4 px-3 sm:px-4 lg:px-6">
          <!-- Fresh Welcome & Announcement Spotlight Banner (Compact so Torrents + Forum + Chat shine above the fold) -->
          <section class="app-banner overflow-hidden">
            <div class="flex flex-col gap-3 px-4 py-3.5 sm:px-5 lg:flex-row lg:items-center lg:justify-between">
              <div class="flex min-w-0 items-start gap-3 sm:items-center">
                <span class="app-selected flex size-9 shrink-0 items-center justify-center rounded-lg border border-primary/20">
                  <UIcon :name="latestAnnouncement ? 'i-lucide-megaphone' : 'i-lucide-sparkles'" class="size-4.5" />
                </span>
                <div class="min-w-0">
                  <div class="flex flex-wrap items-center gap-2">
                    <button
                      v-if="latestAnnouncement"
                      type="button"
                      class="max-w-full truncate text-left text-sm font-semibold text-neutral-950 transition hover:text-primary-700 dark:text-white dark:hover:text-primary-300"
                      @click="openAnnouncement(latestAnnouncement)"
                    >
                      {{ latestAnnouncement.title }}
                    </button>
                    <p v-else class="truncate text-sm font-semibold text-neutral-950 dark:text-white">
                      {{ $t('home.member.welcome', { name: user?.user.username || siteName }) }}
                    </p>
                    <span
                      v-if="unreadAnnouncementCount > 0"
                      class="app-selected inline-flex shrink-0 items-center rounded-full border border-primary/20 px-2 py-0.5 text-[11px] font-medium"
                    >
                      {{ $t('home.member.unreadAnnouncements', { count: numberFormatter.format(unreadAnnouncementCount) }) }}
                    </span>
                    <UTooltip v-if="latestAnnouncement && !latestAnnouncement.isRead" :text="$t('site.announcements.markRead')" :content="{ side: 'top', sideOffset: 6 }" :delay-duration="300">
                      <UButton
                        color="neutral"
                        variant="ghost"
                        size="xs"
                        icon="i-lucide-check"
                        :loading="readingAnnouncementId === latestAnnouncement.id"
                        :aria-label="$t('site.announcements.markRead')"
                        @click.stop="markAnnouncementRead(latestAnnouncement)"
                      />
                    </UTooltip>
                  </div>
                  <p class="mt-0.5 truncate text-xs text-neutral-500 dark:text-neutral-400">
                    <template v-if="claimableTaskCount > 0">
                      {{ $t('home.member.claimableTasksHint', { count: numberFormatter.format(claimableTaskCount) }) }}
                    </template>
                    <template v-else>
                      {{ $t('home.member.welcomeSubtitle', { siteName }) }}
                    </template>
                  </p>
                </div>
              </div>

              <div class="flex shrink-0 flex-wrap items-center gap-2">
                <UButton color="primary" size="sm" icon="i-lucide-library" :to="localePath('/catalog/torrents')">
                  {{ $t('home.member.actions.catalog.title') }}
                </UButton>
                <UButton
                  v-if="claimableTaskCount > 0"
                  color="warning"
                  variant="soft"
                  size="sm"
                  icon="i-lucide-gift"
                  :to="localePath('/site/tasks')"
                >
                  {{ $t('site.tasks.claimReward') }}
                </UButton>
                <UButton
                  v-else-if="hasPermission(Permission.CatalogTorrentCreate)"
                  color="neutral"
                  variant="outline"
                  size="sm"
                  icon="i-lucide-upload"
                  :to="localePath('/catalog/torrents/upload')"
                >
                  {{ $t('home.member.actions.upload.title') }}
                </UButton>
              </div>
            </div>

            <!-- Compact Secondary Announcements Strip (only if more than 1 announcement) -->
            <div
              v-if="announcements.length > 1"
              class="flex flex-wrap items-center gap-x-4 gap-y-1.5 border-t border-neutral-200/60 bg-white/55 px-4 py-2 text-xs sm:px-5 dark:border-neutral-800/70 dark:bg-neutral-950/35"
            >
              <span class="shrink-0 font-medium text-neutral-400 dark:text-neutral-500">{{ $t('site.announcements.title') }}</span>
              <button
                v-for="item in announcements.slice(0, 4)"
                :key="item.id"
                type="button"
                class="group inline-flex max-w-64 items-center gap-1.5 truncate text-left transition hover:text-primary-700 dark:hover:text-primary-300"
                :class="item.isRead ? 'text-neutral-500 dark:text-neutral-400' : 'font-medium text-neutral-800 dark:text-neutral-100'"
                @click="openAnnouncement(item)"
              >
                <span class="size-1.5 shrink-0 rounded-full" :class="item.isRead ? 'bg-neutral-300 dark:bg-neutral-700' : 'bg-primary'" />
                <span class="truncate">{{ item.title }}</span>
              </button>
            </div>
          </section>

          <div class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_340px] xl:items-start">
            <main class="min-w-0 space-y-4">
              <div v-if="announcementError" class="app-card px-4 py-3 text-sm text-red-600 dark:text-red-300">
                {{ announcementError }}
              </div>

              <SiteAdvertisement placement="home" />

              <section class="app-card overflow-hidden">
                <div class="flex flex-col gap-2 border-b border-neutral-200/80 px-4 py-3 sm:flex-row sm:items-center sm:justify-between dark:border-neutral-800/80">
                  <div class="flex items-center gap-2">
                    <UIcon name="i-lucide-library" class="size-4 text-primary" />
                    <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('home.member.torrents.title') }}</h2>
                  </div>
                  <UButton color="primary" variant="ghost" size="xs" trailing-icon="i-lucide-arrow-right" :to="localePath('/catalog/torrents')">
                    {{ $t('home.member.viewAll') }}
                  </UButton>
                </div>
                <div v-if="torrentsPending" class="divide-y divide-neutral-100 dark:divide-neutral-800">
                  <div v-for="item in 5" :key="item" class="px-4 py-3">
                    <div class="h-4 w-3/4 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
                    <div class="mt-2 h-3 w-1/2 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
                  </div>
                </div>
                <div v-else-if="torrentsError" class="px-4 py-4 text-sm text-red-600 dark:text-red-300">{{ torrentsError }}</div>
                <div v-else-if="torrents.length === 0" class="px-4 py-8 text-center text-sm text-neutral-500 dark:text-neutral-400">{{ $t('home.member.empty') }}</div>
                <div v-else>
                  <NuxtLink
                    v-for="torrent in torrents"
                    :key="torrent.id"
                    :to="localePath(`/catalog/torrents/${torrent.id}`)"
                    class="grid gap-2.5 border-t border-neutral-100/90 px-4 py-3 outline-none transition-colors first:border-t-0 hover:bg-neutral-50/85 focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-300 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center dark:border-neutral-800/80 dark:hover:bg-neutral-950/50 dark:focus-visible:ring-primary-700"
                    :class="torrent.isPinned ? 'app-pinned-row' : ''"
                  >
                    <div class="min-w-0">
                      <div class="flex min-w-0 flex-wrap items-center gap-1.5">
                        <span class="inline-flex h-5.5 max-w-28 shrink-0 items-center gap-1.5 rounded-full border border-neutral-200/90 bg-neutral-50/90 px-2 text-[11px] font-medium text-neutral-600 dark:border-neutral-700/80 dark:bg-neutral-950/70 dark:text-neutral-300">
                          <span class="size-1.5 shrink-0 rounded-full" :class="categoryDotClass(torrent.categoryId)" />
                          <span class="truncate">{{ torrentCategoryName(torrent) }}</span>
                        </span>
                        <p class="min-w-0 flex-1 truncate text-sm font-medium text-neutral-950 dark:text-white">{{ torrent.name || `#${torrent.id}` }}</p>
                        <span
                          v-for="badge in hotTorrentBadges(torrent)"
                          :key="badge.key"
                          class="inline-flex h-5 shrink-0 items-center rounded-full px-2 text-[10px] font-semibold leading-none"
                          :class="badge.class"
                        >
                          {{ badge.label }}
                        </span>
                      </div>
                      <p class="mt-1 truncate text-xs text-neutral-500 dark:text-neutral-400">
                        <template v-if="torrent.subTitle">{{ torrent.subTitle }} · </template>
                        {{ formatRelativeDateTime(torrent.createdAt, locale) }} · {{ formatBytes(torrent.size) }}
                      </p>
                    </div>
                    <div class="flex items-center gap-3 text-xs sm:justify-end">
                      <UTooltip v-for="metric in torrentMetrics(torrent)" :key="metric.key" :text="metric.label" :content="{ side: 'top', sideOffset: 8 }" :delay-duration="300">
                        <span class="inline-flex items-center gap-1 font-medium" :class="metric.class">
                          <UIcon :name="metric.icon" class="size-3.5" />
                          <span class="tabular-nums">{{ numberFormatter.format(metric.value) }}</span>
                        </span>
                      </UTooltip>
                    </div>
                  </NuxtLink>
                </div>
              </section>

              <section class="app-card overflow-hidden">
                <div class="flex flex-col gap-2 border-b border-neutral-200/80 px-4 py-3 sm:flex-row sm:items-center sm:justify-between dark:border-neutral-800/80">
                  <div class="flex items-center gap-2">
                    <UIcon name="i-lucide-messages-square" class="size-4 text-primary" />
                    <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('home.member.forum.title') }}</h2>
                  </div>
                  <UButton color="primary" variant="ghost" size="xs" trailing-icon="i-lucide-arrow-right" :to="localePath('/forum')">
                    {{ $t('home.member.viewAll') }}
                  </UButton>
                </div>
                <div v-if="topicsPending" class="divide-y divide-neutral-100 dark:divide-neutral-800">
                  <div v-for="item in 5" :key="item" class="px-4 py-3">
                    <div class="h-4 w-3/4 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
                    <div class="mt-2 h-3 w-1/2 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800" />
                  </div>
                </div>
                <div v-else-if="topicsError" class="px-4 py-4 text-sm text-red-600 dark:text-red-300">{{ topicsError }}</div>
                <div v-else-if="dashboardTopics.length === 0" class="px-4 py-8 text-center text-sm text-neutral-500 dark:text-neutral-400">{{ $t('home.member.empty') }}</div>
                <div v-else>
                  <NuxtLink v-for="topic in dashboardTopics" :key="topic.id" :to="localePath(`/forum/topics/${topic.id}`)" class="grid gap-3 border-t border-neutral-100/90 px-4 py-3 outline-none transition-colors first:border-t-0 hover:bg-neutral-50/85 focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-300 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center dark:border-neutral-800/80 dark:hover:bg-neutral-950/50 dark:focus-visible:ring-primary-700">
                    <div class="flex min-w-0 items-center gap-3">
                      <IamUserAvatar :user="topic.author" :id="topic.author?.id || topic.id" size="sm" />
                      <div class="min-w-0 flex-1">
                        <p class="truncate text-sm font-medium text-neutral-950 dark:text-white">{{ topic.subject || `#${topic.id}` }}</p>
                        <div class="mt-1 flex min-w-0 items-center gap-1.5 text-xs text-neutral-500 dark:text-neutral-400">
                          <span class="app-selected shrink-0 rounded px-1.5 py-0.25 text-[11px] font-medium">{{ topicNodeName(topic) }}</span>
                          <span class="text-neutral-300 dark:text-neutral-700">&middot;</span>
                          <IamUserPopover :user="topic.author" class="min-w-0 truncate" />
                          <span class="text-neutral-300 dark:text-neutral-700">&middot;</span>
                          <span class="shrink-0">{{ formatRelativeDateTime(topicLastActivityAt(topic), locale) }}</span>
                        </div>
                      </div>
                    </div>
                    <div class="flex items-center gap-2.5 text-xs sm:justify-end">
                      <UTooltip :text="$t('home.member.metrics.views')" :content="{ side: 'top', sideOffset: 8 }" :delay-duration="300">
                        <span class="inline-flex items-center gap-1 font-medium text-neutral-400 dark:text-neutral-500">
                          <UIcon name="i-lucide-eye" class="size-3.5" />
                          <span class="tabular-nums">{{ numberFormatter.format(topic.views) }}</span>
                        </span>
                      </UTooltip>
                      <UTooltip :text="$t('home.member.metrics.replies')" :content="{ side: 'top', sideOffset: 8 }" :delay-duration="300">
                        <span class="inline-flex h-6 min-w-9 items-center justify-center gap-1 rounded-full px-2 font-semibold tabular-nums" :class="forumReplyBadgeClass(topic.replyCount)">
                          <UIcon name="i-lucide-message-square" class="size-3" />
                          <span>{{ numberFormatter.format(topic.replyCount) }}</span>
                        </span>
                      </UTooltip>
                    </div>
                  </NuxtLink>
                </div>
              </section>
            </main>

            <aside class="space-y-4">
              <section class="app-card p-4">
                <div class="flex items-center justify-between gap-2">
                  <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('home.member.mySite') }}</h2>
                  <NuxtLink :to="localePath('/iam/users/me')" class="text-xs font-medium text-primary hover:underline">
                    {{ $t('nav.user') }}
                  </NuxtLink>
                </div>

                <div class="mt-3.5 flex items-center gap-3">
                  <IamUserAvatar :id="user?.user.id" :username="user?.user.username" :avatar="user?.profile.avatar" size="lg" />
                  <div class="min-w-0 flex-1">
                    <div class="flex flex-wrap items-center gap-1.5">
                      <p class="truncate text-sm font-semibold" :class="roleNameTextClass(user?.role, vipActive)">{{ user?.user.username || '-' }}</p>
                      <UBadge v-if="user?.role.name" :color="roleBadgeColor(user.role)" variant="soft" size="xs">{{ user.role.name }}</UBadge>
                      <UBadge v-if="vipActive" color="warning" variant="soft" size="xs">VIP</UBadge>
                    </div>
                    <p class="mt-0.5 truncate text-xs text-neutral-500 dark:text-neutral-400">#{{ user?.user.id || '-' }}</p>
                  </div>
                </div>

                <div class="mt-4 grid grid-cols-2 gap-2">
                  <div v-for="item in memberStatCards" :key="item.key" class="rounded-lg border border-neutral-200/80 bg-neutral-50/65 px-3 py-2.5 dark:border-neutral-800/80 dark:bg-neutral-950/50">
                    <div class="flex items-center justify-between gap-2">
                      <p class="text-xs text-neutral-500 dark:text-neutral-400">{{ item.label }}</p>
                      <span class="flex size-5.5 shrink-0 items-center justify-center rounded-md" :class="item.iconClass">
                        <UIcon :name="item.icon" class="size-3" />
                      </span>
                    </div>
                    <p class="mt-1.5 truncate text-sm font-semibold tabular-nums" :class="item.valueClass || 'text-neutral-950 dark:text-white'">{{ item.value }}</p>
                  </div>
                </div>

                <NuxtLink
                  v-if="claimableTaskCount > 0"
                  :to="localePath('/site/tasks')"
                  class="mt-3 flex items-center justify-between gap-2 rounded-lg border border-amber-200/80 bg-amber-50/75 px-3 py-2 text-xs transition hover:bg-amber-50 dark:border-amber-500/25 dark:bg-amber-500/10 dark:hover:bg-amber-500/15"
                >
                  <span class="inline-flex min-w-0 items-center gap-1.5 font-medium text-amber-800 dark:text-amber-200">
                    <UIcon name="i-lucide-gift" class="size-3.5 shrink-0 text-amber-600 dark:text-amber-300" />
                    <span class="truncate">{{ $t('home.member.claimableTasksHint', { count: numberFormatter.format(claimableTaskCount) }) }}</span>
                  </span>
                  <UIcon name="i-lucide-chevron-right" class="size-3.5 shrink-0 text-amber-600 dark:text-amber-300" />
                </NuxtLink>

                <div class="mt-4 border-t border-neutral-200/80 pt-3.5 dark:border-neutral-800/80">
                  <h3 class="text-xs font-medium text-neutral-500 dark:text-neutral-400">{{ $t('home.member.quickActions') }}</h3>
                  <div class="mt-2.5 grid grid-cols-2 gap-2">
                    <NuxtLink v-for="action in memberActions" :key="action.to" :to="localePath(action.to)" class="rounded-lg border border-neutral-200/80 bg-white px-2.5 py-2 text-xs transition hover:border-primary/35 hover:bg-primary-50/40 dark:border-neutral-800 dark:bg-neutral-900/70 dark:hover:border-primary/40 dark:hover:bg-primary-950/25">
                      <div class="flex items-center gap-2">
                        <span class="flex size-7 shrink-0 items-center justify-center rounded-md" :class="action.iconClass">
                          <UIcon :name="action.icon" class="size-3.5" />
                        </span>
                        <span class="min-w-0 flex-1 truncate font-medium text-neutral-700 dark:text-neutral-200">{{ action.title }}</span>
                      </div>
                    </NuxtLink>
                  </div>
                </div>
              </section>

              <SiteChatBox
                v-if="hasPermission(Permission.SiteChatMessageRead)"
                :can-send="hasPermission(Permission.SiteChatMessageCreate)"
              />
            </aside>
          </div>
        </div>
      </section>
    </template>

    <UModal
      :open="announcementModalOpen"
      :title="selectedAnnouncement?.title || $t('site.announcements.title')"
      :description="selectedAnnouncementDescription"
      :ui="{
        content: 'sm:max-w-3xl overflow-hidden',
        header: 'min-h-0 px-5 py-4 sm:px-5',
        body: 'p-0 sm:p-0',
        title: 'text-base font-semibold text-neutral-950 dark:text-white',
        description: 'mt-1 text-sm text-neutral-500 dark:text-neutral-400',
        close: 'top-4 end-4'
      }"
      @update:open="setAnnouncementModalOpen"
    >
      <template #body>
        <div class="max-h-[70vh] overflow-auto px-5 py-4">
          <div
            v-if="selectedAnnouncementContent"
            class="rich-text"
            v-html="selectedAnnouncementContent"
          />
        </div>
      </template>
    </UModal>
  </div>
</template>

<script setup lang="ts">
import { useCatalogTorrents, type TorrentHotItem } from '~/composables/useCatalogTorrents'
import { ApiError } from '~/composables/useApi'
import type { SiteAnnouncement } from '~/composables/useSite'
import { useForum, type ForumTopicHotItem } from '~/composables/useForum'
import { formatBytes, formatDateTime, formatRelativeDateTime, localizeI18nName } from '~/utils/format'
import { renderUserMarkdown } from '~/utils/richText'
import {
  categoryDotClass,
  forumReplyBadgeClass,
  isVipActive,
  roleBadgeColor,
  roleNameTextClass,
  shareRatioToneClass,
  torrentFeaturedBadgeClass,
  torrentPinnedBadgeClass,
  torrentPromotionBadgeClass
} from '~/utils/ptVisual'

const { siteName } = useSiteBranding()

const { t, locale } = useI18n()
const localePath = useLocalePath()
const { isLoggedIn, user, hasPermission } = useAuth()
const siteApi = useSite()
const catalogApi = useCatalogTorrents()
const forumApi = useForum()

const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))
const announcements = ref<SiteAnnouncement[]>([])
const announcementsPending = ref(false)
const announcementError = ref('')
const readingAnnouncementId = ref(0)
const announcementModalOpen = ref(false)
const selectedAnnouncement = ref<SiteAnnouncement | null>(null)
const torrents = ref<TorrentHotItem[]>([])
const torrentsPending = ref(false)
const torrentsError = ref('')
const dashboardTopics = ref<ForumTopicHotItem[]>([])
const topicsPending = ref(false)
const topicsError = ref('')
const claimableTaskCount = ref(0)

const vipActive = computed(() => isVipActive(user.value?.user.vipUntil))
const latestAnnouncement = computed(() => announcements.value.find(item => !item.isRead) || announcements.value[0] || null)

onMounted(() => {
  if (isLoggedIn.value) {
    void loadMemberDashboard()
  }
})

watch(isLoggedIn, (value) => {
  if (value) {
    void loadMemberDashboard()
    return
  }
  announcements.value = []
  torrents.value = []
  dashboardTopics.value = []
  announcementError.value = ''
  torrentsError.value = ''
  topicsError.value = ''
})

const guestStats = computed(() => [
  { label: t('home.guest.stats.privacy'), value: t('home.guest.stats.privacyValue') },
  { label: t('home.guest.stats.ratio'), value: t('home.guest.stats.ratioValue') },
  { label: t('home.guest.stats.community'), value: t('home.guest.stats.communityValue') }
])

const guestFeatures = computed(() => [
  {
    title: t('home.guest.featureItems.catalog.title'),
    description: t('home.guest.featureItems.catalog.description'),
    icon: 'i-lucide-library',
    iconClass: 'bg-primary-100 text-primary-700 dark:bg-primary-950 dark:text-primary-300'
  },
  {
    title: t('home.guest.featureItems.tracker.title'),
    description: t('home.guest.featureItems.tracker.description'),
    icon: 'i-lucide-radio-tower',
    iconClass: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300'
  },
  {
    title: t('home.guest.featureItems.ratio.title'),
    description: t('home.guest.featureItems.ratio.description'),
    icon: 'i-lucide-scale',
    iconClass: 'bg-amber-100 text-amber-700 dark:bg-amber-950 dark:text-amber-300'
  },
  {
    title: t('home.guest.featureItems.forum.title'),
    description: t('home.guest.featureItems.forum.description'),
    icon: 'i-lucide-messages-square',
    iconClass: 'bg-cyan-100 text-cyan-700 dark:bg-cyan-950 dark:text-cyan-300'
  },
  {
    title: t('home.guest.featureItems.subtitle.title'),
    description: t('home.guest.featureItems.subtitle.description'),
    icon: 'i-lucide-captions',
    iconClass: 'bg-indigo-100 text-indigo-700 dark:bg-indigo-950 dark:text-indigo-300'
  },
  {
    title: t('home.guest.featureItems.account.title'),
    description: t('home.guest.featureItems.account.description'),
    icon: 'i-lucide-user-check',
    iconClass: 'bg-rose-100 text-rose-700 dark:bg-rose-950 dark:text-rose-300'
  }
])

const guestFlow = computed(() => [
  {
    title: t('home.guest.flow.items.invite.title'),
    description: t('home.guest.flow.items.invite.description')
  },
  {
    title: t('home.guest.flow.items.discover.title'),
    description: t('home.guest.flow.items.discover.description')
  },
  {
    title: t('home.guest.flow.items.seed.title'),
    description: t('home.guest.flow.items.seed.description')
  },
  {
    title: t('home.guest.flow.items.discuss.title'),
    description: t('home.guest.flow.items.discuss.description')
  }
])

const guestFaqs = computed(() => [
  {
    question: t('home.guest.faq.items.invite.question'),
    answer: t('home.guest.faq.items.invite.answer')
  },
  {
    question: t('home.guest.faq.items.ratio.question'),
    answer: t('home.guest.faq.items.ratio.answer')
  },
  {
    question: t('home.guest.faq.items.passkey.question'),
    answer: t('home.guest.faq.items.passkey.answer')
  },
  {
    question: t('home.guest.faq.items.forum.question'),
    answer: t('home.guest.faq.items.forum.answer')
  }
])

const memberActions = computed(() => [
  {
    title: t('home.member.actions.catalog.title'),
    description: t('home.member.actions.catalog.description'),
    to: '/catalog/torrents',
    icon: 'i-lucide-library',
    iconClass: 'bg-primary-100 text-primary-700 dark:bg-primary-950 dark:text-primary-300'
  },
  {
    title: t('home.member.actions.upload.title'),
    description: t('home.member.actions.upload.description'),
    to: '/catalog/torrents/upload',
    icon: 'i-lucide-upload',
    iconClass: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300'
  },
  {
    title: t('home.member.actions.forum.title'),
    description: t('home.member.actions.forum.description'),
    to: '/forum',
    icon: 'i-lucide-messages-square',
    iconClass: 'bg-cyan-100 text-cyan-700 dark:bg-cyan-950 dark:text-cyan-300'
  },
  {
    title: t('home.member.actions.profile.title'),
    description: t('home.member.actions.profile.description'),
    to: '/iam/users/me',
    icon: 'i-lucide-user-round',
    iconClass: 'bg-amber-100 text-amber-700 dark:bg-amber-950 dark:text-amber-300'
  }
])

const memberStatCards = computed(() => {
  const stats = user.value?.stat

  return [
    {
      key: 'uploaded',
      label: t('home.member.stats.uploaded'),
      value: formatBytes(stats?.uploaded),
      icon: 'i-lucide-upload',
      iconClass: 'bg-emerald-50 text-emerald-600 dark:bg-emerald-500/15 dark:text-emerald-300',
      valueClass: 'text-emerald-700 dark:text-emerald-300'
    },
    {
      key: 'downloaded',
      label: t('home.member.stats.downloaded'),
      value: formatBytes(stats?.downloaded),
      icon: 'i-lucide-download',
      iconClass: 'bg-sky-50 text-sky-600 dark:bg-sky-500/15 dark:text-sky-300',
      valueClass: 'text-sky-700 dark:text-sky-300'
    },
    {
      key: 'ratio',
      label: t('home.member.stats.ratio'),
      value: formatRatio(stats?.shareRatio),
      icon: 'i-lucide-scale',
      iconClass: 'bg-teal-50 text-teal-600 dark:bg-teal-500/15 dark:text-teal-300',
      valueClass: shareRatioToneClass(stats?.shareRatio, stats?.downloaded)
    },
    {
      key: 'bonus',
      label: t('home.member.stats.bonus'),
      value: numberFormatter.value.format(Number(stats?.bonus || 0)),
      icon: 'i-lucide-coins',
      iconClass: 'bg-amber-50 text-amber-600 dark:bg-amber-500/15 dark:text-amber-300',
      valueClass: 'text-amber-700 dark:text-amber-300'
    }
  ]
})

const selectedAnnouncementContent = computed(() => renderAnnouncementContent(selectedAnnouncement.value?.content || ''))
const selectedAnnouncementDescription = computed(() => {
  const item = selectedAnnouncement.value
  if (!item) return ''
  return formatDateTime(item.publishedAt || item.createdAt, locale.value)
})
const unreadAnnouncementCount = computed(() => announcements.value.filter(item => !item.isRead).length)

async function loadMemberDashboard() {
  await Promise.allSettled([
    loadAnnouncements(),
    loadTorrentDashboard(),
    loadForumDashboard(),
    loadClaimableTasks()
  ])
}

async function loadClaimableTasks() {
  try {
    const data = await siteApi.listTasks()
    claimableTaskCount.value = (data.list || []).filter(task => task.userTask?.status === 1).length
  } catch {
    claimableTaskCount.value = 0
  }
}

async function loadAnnouncements() {
  announcementsPending.value = true
  announcementError.value = ''
  try {
    const data = await siteApi.listAnnouncements({ page: 1, size: 5 })
    announcements.value = data.list || []
  } catch (error) {
    announcements.value = []
    announcementError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    announcementsPending.value = false
  }
}

async function markAnnouncementRead(item: SiteAnnouncement) {
  if (item.isRead) return

  readingAnnouncementId.value = item.id
  try {
    await siteApi.markAnnouncementRead(item.id)
    item.isRead = true
  } finally {
    readingAnnouncementId.value = 0
  }
}

function openAnnouncement(item: SiteAnnouncement) {
  selectedAnnouncement.value = item
  announcementModalOpen.value = true
  if (!item.isRead) {
    void markAnnouncementRead(item)
  }
}

function setAnnouncementModalOpen(value: boolean) {
  announcementModalOpen.value = value
}

async function loadTorrentDashboard() {
  torrentsPending.value = true
  torrentsError.value = ''
  try {
    const torrentData = await catalogApi.listHotTorrents(5)
    torrents.value = torrentData.list || []
  } catch (error) {
    torrents.value = []
    torrentsError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    torrentsPending.value = false
  }
}

async function loadForumDashboard() {
  topicsPending.value = true
  topicsError.value = ''
  try {
    const data = await forumApi.listHotTopics(5)
    dashboardTopics.value = data.list || []
  } catch (error) {
    dashboardTopics.value = []
    topicsError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    topicsPending.value = false
  }
}

function renderAnnouncementContent(content: string) {
  return renderUserMarkdown(content || '').trim()
}

function torrentCategoryName(torrent: TorrentHotItem) {
  const category = torrent.category
  return category ? localizeI18nName(category.name, locale.value, category.slug || `#${category.id}`) : `#${torrent.categoryId}`
}

function topicNodeName(topic: ForumTopicHotItem) {
  return localizeI18nName(topic.node?.nameI18n, locale.value, topic.node?.slug || `#${topic.node?.id || ''}`)
}

function torrentMetrics(torrent: TorrentHotItem) {
  return [
    {
      key: 'snatched',
      label: t('home.member.metrics.snatched'),
      value: Number(torrent.snatched || 0),
      icon: 'i-lucide-check',
      class: 'text-neutral-500 dark:text-neutral-400'
    },
    {
      key: 'seeders',
      label: t('home.member.metrics.seeders'),
      value: Number(torrent.seeders || 0),
      icon: 'i-lucide-upload',
      class: 'text-emerald-600 dark:text-emerald-400'
    },
    {
      key: 'leechers',
      label: t('home.member.metrics.leechers'),
      value: Number(torrent.leechers || 0),
      icon: 'i-lucide-download',
      class: 'text-primary-600 dark:text-primary-400'
    }
  ]
}

function hotTorrentBadges(torrent: TorrentHotItem) {
  const badges: Array<{ key: string; label: string; class: string }> = []
  if (torrent.isPinned) {
    badges.push({
      key: 'pinned',
      label: t('catalog.torrents.status.pinned'),
      class: torrentPinnedBadgeClass()
    })
  }
  if (torrent.isFeatured) {
    badges.push({
      key: 'featured',
      label: t('catalog.torrents.status.featured'),
      class: torrentFeaturedBadgeClass()
    })
  }
  const spState = Number(torrent.spState || 0)
  if (spState >= 1 && spState <= 6) {
    const expireAt = torrent.spExpireAt ? new Date(torrent.spExpireAt.replace(' ', 'T')) : null
    if (!expireAt || Number.isNaN(expireAt.getTime()) || expireAt.getTime() > Date.now()) {
      badges.push({
        key: `sp-${spState}`,
        label: t(`catalog.torrents.status.promotion.${spState}`),
        class: torrentPromotionBadgeClass(spState)
      })
    }
  }
  return badges
}

function topicLastActivityAt(topic: ForumTopicHotItem) {
  return Number(topic.replyCount || 0) > 0 && topic.lastReplyAt ? topic.lastReplyAt : topic.createdAt
}

function formatRatio(value?: number | null) {
  const ratio = Number(value || 0)
  return Number.isFinite(ratio) ? ratio.toFixed(2) : '-'
}

useSeoMeta({
  title: t('home.metaTitle'),
  description: () => t('home.metaDescription', { siteName: siteName.value })
})
</script>

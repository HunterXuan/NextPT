<template>
  <div
    class="app-community-canvas relative flex min-h-screen flex-col text-neutral-950 antialiased dark:text-white"
    :class="{ 'app-has-bg': hasBackground }"
    :data-site-bg-surface="hasBackground ? siteBgSurface : undefined"
    style="--app-sticky-top: 5rem;"
  >
    <AppSiteBackground />
    <!-- Mobile Drawer Backdrop -->
    <div
      v-if="mobileMenuOpen"
      class="fixed inset-0 z-40 bg-neutral-950/35 backdrop-blur-xs lg:hidden"
      @click="mobileMenuOpen = false"
    />

    <!-- Mobile Navigation Drawer (1:1 Mirror of Desktop Primary Navbar) -->
    <aside
      class="fixed inset-y-0 left-0 z-50 flex w-72 max-w-[86vw] flex-col border-r border-neutral-200 bg-white/98 shadow-xl backdrop-blur transition-transform duration-200 lg:hidden dark:border-neutral-800 dark:bg-neutral-950/98"
      :class="mobileMenuOpen ? 'translate-x-0' : '-translate-x-full'"
    >
      <div class="flex h-15 shrink-0 items-center justify-between border-b border-neutral-200/80 px-4 dark:border-neutral-800">
        <NuxtLink :to="localePath('/')" class="flex min-w-0 items-center gap-2.5" @click="mobileMenuOpen = false">
          <AppLogo small />
          <span class="truncate text-sm font-semibold text-neutral-950 dark:text-white">{{ siteName }}</span>
        </NuxtLink>
        <UButton
          color="neutral"
          variant="ghost"
          size="sm"
          icon="i-lucide-x"
          :aria-label="$t('common.close')"
          @click="() => { mobileMenuOpen = false }"
        />
      </div>

      <nav class="min-h-0 flex-1 space-y-1 overflow-y-auto px-3 py-4" aria-label="Main">
        <NuxtLink
          :to="localePath('/')"
          class="flex min-h-9.5 items-center gap-2.5 rounded-lg px-3 text-sm font-medium transition-colors"
          :class="isHomeActive ? 'app-selected' : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-900 dark:hover:text-white'"
          :aria-current="isHomeActive ? 'page' : undefined"
          @click="mobileMenuOpen = false"
        >
          <UIcon name="i-lucide-house" class="size-4 shrink-0" />
          <span class="truncate">{{ $t('nav.home') }}</span>
        </NuxtLink>

        <!-- Expandable Resources Tree (Matches Desktop Hover Dropdown) -->
        <div>
          <button
            type="button"
            class="flex min-h-9.5 w-full items-center justify-between gap-2 rounded-lg px-3 text-sm font-medium transition-colors"
            :class="isResourcesNavActive ? 'app-selected' : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-900 dark:hover:text-white'"
            :aria-expanded="mobileResourcesOpen"
            @click="mobileResourcesOpen = !mobileResourcesOpen"
          >
            <span class="flex min-w-0 items-center gap-2.5">
              <UIcon name="i-lucide-library" class="size-4 shrink-0" />
              <span class="truncate">{{ $t('nav.catalog') }}</span>
            </span>
            <UIcon
              name="i-lucide-chevron-down"
              class="size-4 shrink-0 opacity-70 transition-transform duration-150"
              :class="mobileResourcesOpen ? 'rotate-180' : ''"
            />
          </button>

          <div
            v-show="mobileResourcesOpen"
            class="mt-1 ml-5 space-y-0.5 border-l border-neutral-200/85 pl-2.5 dark:border-neutral-800"
          >
            <NuxtLink
              v-for="item in resourcesNavItems"
              :key="item.to"
              :to="localePath(item.to)"
              class="flex min-h-9 items-center gap-2.5 rounded-lg px-2.5 text-sm font-medium transition-colors"
              :class="item.active ? 'app-selected' : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-900 dark:hover:text-white'"
              :aria-current="item.active ? 'page' : undefined"
              @click="mobileMenuOpen = false"
            >
              <UIcon :name="item.icon" class="size-4 shrink-0" />
              <span class="truncate">{{ item.label }}</span>
            </NuxtLink>
          </div>
        </div>

        <NuxtLink
          v-for="item in trailingNavItems"
          :key="item.to"
          :to="localePath(item.to)"
          class="flex min-h-9.5 items-center gap-2.5 rounded-lg px-3 text-sm font-medium transition-colors"
          :class="item.active ? 'app-selected' : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-900 dark:hover:text-white'"
          :aria-current="item.active ? 'page' : undefined"
          @click="mobileMenuOpen = false"
        >
          <UIcon :name="item.icon" class="size-4 shrink-0" />
          <span class="truncate">{{ item.label }}</span>
        </NuxtLink>
      </nav>

      <div v-if="hasPermission(Permission.CatalogTorrentCreate)" class="shrink-0 border-t border-neutral-200/80 p-3 sm:hidden dark:border-neutral-800">
        <UButton
          color="primary"
          variant="soft"
          block
          icon="i-lucide-upload"
          :to="localePath('/catalog/torrents/upload')"
          @click="() => { mobileMenuOpen = false }"
        >
          {{ $t('nav.uploadTorrent') }}
        </UButton>
      </div>
    </aside>

    <!-- Top Community Navigation Bar -->
    <header
      class="app-glass-header sticky top-0 z-30 border-b border-neutral-200/80 dark:border-neutral-800/85"
      :class="hasBackground ? '' : 'bg-white/85 backdrop-blur-md dark:bg-neutral-950/82'"
    >
      <div class="mx-auto flex h-15 w-full max-w-7xl items-center justify-between gap-3 px-3 sm:px-4 lg:px-6">
        <!-- Left: Brand + Primary Community Nav -->
        <div class="flex min-w-0 items-center gap-2 lg:gap-3">
          <UButton
            class="lg:hidden"
            color="neutral"
            variant="ghost"
            size="sm"
            icon="i-lucide-menu"
            :aria-label="siteName"
            @click="() => { mobileMenuOpen = true }"
          />

          <UTooltip :text="siteName" :content="{ side: 'bottom', sideOffset: 8 }" :delay-duration="400">
            <NuxtLink
              :to="localePath('/')"
              class="inline-flex shrink-0 items-center rounded-lg transition-opacity hover:opacity-85 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
              :aria-label="siteName"
            >
              <AppLogo small />
            </NuxtLink>
          </UTooltip>

          <span class="hidden h-4 w-px bg-neutral-200/80 lg:block dark:bg-neutral-800" aria-hidden="true" />

          <nav class="hidden items-center gap-1 lg:flex" aria-label="Main">
            <NuxtLink
              :to="localePath('/')"
              class="inline-flex h-8.5 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium transition-colors"
              :class="isHomeActive
                ? 'app-selected'
                : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
              :aria-current="isHomeActive ? 'page' : undefined"
            >
              <UIcon name="i-lucide-house" class="size-4 shrink-0" />
              <span class="whitespace-nowrap">{{ $t('nav.home') }}</span>
            </NuxtLink>

            <UPopover
              v-model:open="resourcesMenuOpen"
              mode="hover"
              :open-delay="60"
              :close-delay="180"
              :content="{ side: 'bottom', align: 'start', sideOffset: 6 }"
              :ui="{ content: 'w-40 p-1.5' }"
            >
              <NuxtLink
                :to="localePath('/catalog/torrents')"
                class="inline-flex h-8.5 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium transition-colors"
                :class="isResourcesNavActive
                  ? 'app-selected'
                  : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
                :aria-current="isResourcesNavActive ? 'page' : undefined"
                @click="resourcesMenuOpen = false"
              >
                <UIcon name="i-lucide-library" class="size-4 shrink-0" />
                <span class="whitespace-nowrap">{{ $t('nav.catalog') }}</span>
                <UIcon name="i-lucide-chevron-down" class="size-3.5 opacity-70 transition-transform duration-150" :class="resourcesMenuOpen ? 'rotate-180' : ''" />
              </NuxtLink>

              <template #content>
                <div class="space-y-0.5">
                  <NuxtLink
                    v-for="item in resourcesNavItems"
                    :key="item.to"
                    :to="localePath(item.to)"
                    class="flex items-center gap-2 rounded-md px-2.5 py-2 text-sm font-medium transition-colors"
                    :class="item.active
                      ? 'app-selected'
                      : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
                    @click="resourcesMenuOpen = false"
                  >
                    <UIcon :name="item.icon" class="size-4 shrink-0" />
                    <span class="truncate">{{ item.label }}</span>
                  </NuxtLink>
                </div>
              </template>
            </UPopover>

            <NuxtLink
              v-for="item in trailingNavItems"
              :key="item.to"
              :to="localePath(item.to)"
              class="inline-flex h-8.5 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium transition-colors"
              :class="item.active
                ? 'app-selected'
                : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
              :aria-current="item.active ? 'page' : undefined"
            >
              <UIcon :name="item.icon" class="size-4 shrink-0" />
              <span class="whitespace-nowrap">{{ item.label }}</span>
            </NuxtLink>
          </nav>
        </div>

        <!-- Right: Clean Global Actions + User Card Popover -->
        <div class="flex shrink-0 items-center gap-1.5 sm:gap-2">
          <UButton
            v-if="hasPermission(Permission.CatalogTorrentCreate)"
            class="hidden sm:inline-flex"
            color="primary"
            variant="soft"
            size="sm"
            icon="i-lucide-upload"
            :to="localePath('/catalog/torrents/upload')"
          >
            <span class="hidden xl:inline">{{ $t('nav.uploadTorrent') }}</span>
          </UButton>

          <UTooltip :text="$t('site.messages.title')" :content="{ side: 'bottom', sideOffset: 8 }" :delay-duration="500">
            <UButton
              v-if="hasPermission(Permission.SiteMessageRead)"
              class="relative"
              color="neutral"
              variant="ghost"
              size="sm"
              icon="i-lucide-bell"
              :aria-label="$t('site.messages.title')"
              :to="localePath('/site/messages')"
            >
              <span
                v-if="unreadMessageCount > 0"
                class="absolute -right-0.5 -top-0.5 flex min-w-4 items-center justify-center rounded-full bg-rose-500 px-1 text-[10px] font-semibold leading-4 text-white"
              >
                {{ unreadMessageCount > 99 ? '99+' : unreadMessageCount }}
              </span>
            </UButton>
          </UTooltip>

          <UTooltip :text="$t('site.chat.title')" :content="{ side: 'bottom', sideOffset: 8 }" :delay-duration="500">
            <UButton
              v-if="hasPermission(Permission.SiteChatMessageRead)"
              class="relative"
              color="neutral"
              variant="ghost"
              size="sm"
              icon="i-lucide-message-circle-more"
              :aria-label="$t('site.chat.title')"
              @click="() => { chatOpen = true }"
            >
              <span
                v-if="unreadChatCount > 0"
                class="absolute -right-0.5 -top-0.5 flex min-w-4 items-center justify-center rounded-full bg-rose-500 px-1 text-[10px] font-semibold leading-4 text-white"
              >
                {{ unreadChatCount > 99 ? '99+' : unreadChatCount }}
              </span>
            </UButton>
          </UTooltip>

          <UDropdownMenu :items="languageItems" :content="{ align: 'end' }">
            <UButton
              color="neutral"
              variant="ghost"
              size="sm"
              icon="i-lucide-languages"
              :aria-label="$t('common.switchLanguage')"
            />
          </UDropdownMenu>

          <AppThemeToggle />

          <!-- User Avatar Card Popover (Identity + 2x2 PT Stats + Account Menu) -->
          <UPopover
            v-model:open="userMenuOpen"
            :content="{ side: 'bottom', align: 'end', sideOffset: 8 }"
            :ui="{ content: 'w-72 max-w-[calc(100vw-1rem)] overflow-hidden p-0' }"
          >
            <button
              type="button"
              class="ml-0.5 flex items-center gap-2 rounded-full border border-neutral-200/80 bg-white/80 py-1 pl-1 pr-2.5 text-left transition hover:border-primary/35 hover:bg-white disabled:cursor-wait disabled:opacity-70 dark:border-neutral-800 dark:bg-neutral-900/80 dark:hover:border-primary/40 dark:hover:bg-neutral-900"
              :aria-label="user?.user.username || siteName"
              :disabled="loggingOut"
            >
              <IamUserAvatar :user="shellUser" :alt="user?.user.username || siteName" size="xs" />
              <span class="hidden max-w-24 truncate text-xs font-semibold sm:inline" :class="roleNameTextClass(user?.role, vipActive)">
                {{ user?.user.username || siteName }}
              </span>
              <UIcon name="i-lucide-chevron-down" class="hidden size-3.5 text-neutral-400 transition-transform duration-150 sm:inline" :class="userMenuOpen ? 'rotate-180' : ''" />
            </button>

            <template #content>
              <div class="divide-y divide-neutral-200/80 dark:divide-neutral-800/80">
                <!-- Profile & 2x2 PT Stats Header -->
                <div v-if="user" class="bg-neutral-50/75 p-3.5 dark:bg-neutral-900/60">
                  <NuxtLink
                    :to="localePath('/iam/users/me')"
                    class="group flex items-center gap-2.5"
                    @click="userMenuOpen = false"
                  >
                    <IamUserAvatar :user="shellUser" :alt="user.user.username" size="md" />
                    <div class="min-w-0 flex-1">
                      <div class="flex flex-wrap items-center gap-1.5">
                        <p class="truncate text-sm font-semibold group-hover:underline" :class="roleNameTextClass(user.role, vipActive)">
                          {{ user.user.username }}
                        </p>
                        <UBadge v-if="user.role.name" :color="roleBadgeColor(user.role)" variant="soft" size="xs">{{ user.role.name }}</UBadge>
                        <UBadge v-if="vipActive" color="warning" variant="soft" size="xs">VIP</UBadge>
                      </div>
                      <p class="mt-0.5 truncate text-xs text-neutral-500 dark:text-neutral-400">#{{ user.user.id }}</p>
                    </div>
                  </NuxtLink>

                  <div class="mt-3 grid grid-cols-2 gap-1.5 text-xs">
                    <NuxtLink
                      v-for="tile in userStatTiles"
                      :key="tile.key"
                      :to="localePath(tile.to)"
                      class="flex items-center justify-between rounded-lg border border-neutral-200/80 bg-white px-2.5 py-1.5 transition hover:border-primary/35 dark:border-neutral-800 dark:bg-neutral-950/70 dark:hover:border-primary/40"
                      @click="userMenuOpen = false"
                    >
                      <span class="text-neutral-500 dark:text-neutral-400">{{ tile.label }}</span>
                      <span class="font-semibold tabular-nums" :class="tile.valueClass">{{ tile.value }}</span>
                    </NuxtLink>
                  </div>
                </div>

                <!-- Account Links -->
                <div class="p-1.5">
                  <NuxtLink
                    v-for="item in accountNavItems"
                    :key="item.to"
                    :to="localePath(item.to)"
                    class="flex items-center gap-2.5 rounded-md px-2.5 py-2 text-sm font-medium transition-colors"
                    :class="item.active
                      ? 'app-selected'
                      : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
                    @click="userMenuOpen = false"
                  >
                    <UIcon :name="item.icon" class="size-4 shrink-0" />
                    <span class="truncate">{{ item.label }}</span>
                  </NuxtLink>
                </div>

                <!-- Bookmarks & Staff Mailbox -->
                <div class="p-1.5">
                  <NuxtLink
                    v-for="item in bookmarkNavItems"
                    :key="item.to"
                    :to="localePath(item.to)"
                    class="flex items-center gap-2.5 rounded-md px-2.5 py-2 text-sm font-medium transition-colors"
                    :class="item.active
                      ? 'app-selected'
                      : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
                    @click="userMenuOpen = false"
                  >
                    <UIcon :name="item.icon" class="size-4 shrink-0" />
                    <span class="truncate">{{ item.label }}</span>
                  </NuxtLink>
                </div>

                <!-- Admin (Staff Only) & Logout -->
                <div class="p-1.5">
                  <NuxtLink
                    v-if="isStaff"
                    :to="localePath('/admin')"
                    class="flex items-center gap-2.5 rounded-md px-2.5 py-2 text-sm font-medium text-neutral-600 transition-colors hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white"
                    @click="userMenuOpen = false"
                  >
                    <UIcon name="i-lucide-shield-check" class="size-4 shrink-0 text-primary" />
                    <span class="truncate">{{ $t('nav.admin') }}</span>
                  </NuxtLink>
                  <button
                    type="button"
                    class="flex w-full items-center gap-2.5 rounded-md px-2.5 py-2 text-left text-sm font-medium text-neutral-600 transition-colors hover:bg-neutral-100/80 hover:text-neutral-950 disabled:cursor-wait disabled:opacity-60 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white"
                    :disabled="loggingOut"
                    @click="handleLogout"
                  >
                    <UIcon name="i-lucide-log-out" class="size-4 shrink-0" />
                    <span>{{ $t('auth.logout') }}</span>
                  </button>
                </div>
              </div>
            </template>
          </UPopover>
        </div>
      </div>
    </header>

    <!-- Main Centered Community Content -->
    <main class="app-community-main relative z-10 mx-auto w-full max-w-7xl min-w-0 flex-1">
      <slot />
    </main>

    <AppFooter compact class="relative z-10" />

    <SiteChatPanel
      v-if="hasPermission(Permission.SiteChatMessageRead)"
      v-model:open="chatOpen"
      :can-send="hasPermission(Permission.SiteChatMessageCreate)"
      @update:unread-count="unreadChatCount = $event"
    />

    <AppImageLightbox />
  </div>
</template>

<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui'
import AppImageLightbox from '~/components/app/ImageLightbox.vue'
import { formatBytes } from '~/utils/format'
import { normalizeLocaleCode } from '~/utils/locale'
import { isVipActive, roleBadgeColor, roleNameTextClass, shareRatioToneClass } from '~/utils/ptVisual'

interface NavLinkItem {
  label: string
  to: string
  icon: string
  active: boolean
}

const { t, locale, locales, setLocale } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const { user, isStaff, hasPermission, logout } = useAuth()
const { siteName } = useSiteBranding()
const { hasBackground, surface: siteBgSurface, restore: restoreSiteBackground, loadSiteBackground, resetSiteBackgroundState } = useSiteBackground()
const siteApi = useSite()

const mobileMenuOpen = ref(false)
const mobileResourcesOpen = ref(true)
const resourcesMenuOpen = ref(false)
const userMenuOpen = ref(false)
const loggingOut = ref(false)
const unreadMessageCount = ref(0)
const chatOpen = ref(false)
const unreadChatCount = ref(0)

const numberFormatter = computed(() => new Intl.NumberFormat(locale.value, { maximumFractionDigits: 0 }))
const vipActive = computed(() => isVipActive(user.value?.user.vipUntil))
const formattedBonus = computed(() => numberFormatter.value.format(Number(user.value?.stat.bonus || 0)))
const formattedRatio = computed(() => {
  const stat = user.value?.stat
  if (!stat) return '-'
  if (stat.downloaded === 0 && stat.uploaded > 0) return '∞'
  const ratio = Number(stat.shareRatio || 0)
  return Number.isFinite(ratio) ? ratio.toFixed(2) : '-'
})

const shellUser = computed(() => user.value
  ? {
      id: user.value.user.id,
      username: user.value.user.username,
      avatar: user.value.profile.avatar
    }
  : null
)

const userStatTiles = computed(() => [
  {
    key: 'uploaded',
    label: t('home.member.stats.uploaded'),
    value: formatBytes(user.value?.stat.uploaded),
    valueClass: 'text-emerald-600 dark:text-emerald-400',
    to: '/iam/users/me/activity'
  },
  {
    key: 'downloaded',
    label: t('home.member.stats.downloaded'),
    value: formatBytes(user.value?.stat.downloaded),
    valueClass: 'text-sky-600 dark:text-sky-400',
    to: '/iam/users/me/activity'
  },
  {
    key: 'ratio',
    label: t('home.member.stats.ratio'),
    value: formattedRatio.value,
    valueClass: shareRatioToneClass(user.value?.stat.shareRatio, user.value?.stat.downloaded),
    to: '/iam/users/me'
  },
  {
    key: 'bonus',
    label: t('home.member.stats.bonus'),
    value: formattedBonus.value,
    valueClass: 'text-amber-600 dark:text-amber-400',
    to: '/iam/users/me/bonus'
  }
])

onMounted(() => {
  restoreSiteBackground()
  void loadSiteBackground()
  void loadUnreadMessageCount()
  if (import.meta.client) {
    window.addEventListener('nextpt:messages-read', handleMessagesRead)
    window.addEventListener('nextpt:open-chat', handleOpenChat)
  }
})

onBeforeUnmount(() => {
  if (import.meta.client) {
    window.removeEventListener('nextpt:messages-read', handleMessagesRead)
    window.removeEventListener('nextpt:open-chat', handleOpenChat)
  }
})

watch(() => route.fullPath, () => {
  mobileMenuOpen.value = false
  resourcesMenuOpen.value = false
  userMenuOpen.value = false
  void loadUnreadMessageCount()
})

function isActive(path: string) {
  const localized = localePath(path)
  if (localized === '/') return route.path === localized
  return route.path === localized || route.path.startsWith(`${localized}/`)
}

function isExactActive(path: string) {
  return route.path === localePath(path)
}

function isForumHomeActive() {
  const forumPath = localePath('/forum')
  return route.path === forumPath
    || route.path.startsWith(`${forumPath}/topics/`)
    || route.path.startsWith(`${forumPath}/nodes/`)
}

function isCatalogTorrentsActive() {
  const torrentsPath = localePath('/catalog/torrents')
  return route.path === torrentsPath || route.path.startsWith(`${torrentsPath}/`)
}

const isHomeActive = computed(() => route.path === localePath('/'))

// Single source of truth shared between Desktop TopNav/UserPopover and Mobile Drawer
const resourcesNavItems = computed<NavLinkItem[]>(() => [
  { label: t('catalog.torrents.title'), to: '/catalog/torrents', icon: 'i-lucide-library', active: isCatalogTorrentsActive() },
  { label: t('catalog.requests.navLabel'), to: '/catalog/requests', icon: 'i-lucide-hand-helping', active: isActive('/catalog/requests') },
  { label: t('nav.subtitles'), to: '/catalog/subtitles', icon: 'i-lucide-captions', active: isActive('/catalog/subtitles') }
])

const isResourcesNavActive = computed(() => resourcesNavItems.value.some(item => item.active))

const trailingNavItems = computed<NavLinkItem[]>(() => [
  { label: t('nav.forum'), to: '/forum', icon: 'i-lucide-messages-square', active: isForumHomeActive() },
  { label: t('site.tasks.title'), to: '/site/tasks', icon: 'i-lucide-list-checks', active: isActive('/site/tasks') },
  { label: t('user.shop.title'), to: '/economy/shop', icon: 'i-lucide-store', active: isActive('/economy/shop') }
])

const accountNavItems = computed<NavLinkItem[]>(() => [
  { label: t('user.nav.overview'), to: '/iam/users/me', icon: 'i-lucide-user-round', active: isExactActive('/iam/users/me') },
  { label: t('user.nav.activity'), to: '/iam/users/me/activity', icon: 'i-lucide-chart-line', active: isActive('/iam/users/me/activity') },
  { label: t('user.nav.bonus'), to: '/iam/users/me/bonus', icon: 'i-lucide-coins', active: isActive('/iam/users/me/bonus') },
  { label: t('user.nav.settings'), to: '/iam/users/me/settings', icon: 'i-lucide-settings', active: isActive('/iam/users/me/settings') }
])

const bookmarkNavItems = computed<NavLinkItem[]>(() => [
  { label: t('catalog.bookmarks.title'), to: '/catalog/bookmarks', icon: 'i-lucide-bookmark', active: isActive('/catalog/bookmarks') },
  { label: t('forum.sidebar.bookmarks'), to: '/forum/bookmarks', icon: 'i-lucide-book-marked', active: isActive('/forum/bookmarks') },
  { label: t('mod.staffMessages.title'), to: '/mod/staff-messages', icon: 'i-lucide-mail-question', active: isActive('/mod/staff-messages') }
])

const languageItems = computed<DropdownMenuItem[][]>(() => [
  (locales.value as Array<{ code: string; name: string }>).map(item => ({
    label: item.name,
    onSelect: () => {
      void handleLanguageSwitch(item.code)
    }
  }))
])

async function handleLanguageSwitch(code: string) {
  const supportedCodes = locales.value.map(item => item.code)
  const normalized = normalizeLocaleCode(code, supportedCodes, supportedCodes[0] || locale.value)
  if (locale.value === normalized) return
  await setLocale(normalized)
}

async function handleLogout() {
  mobileMenuOpen.value = false
  userMenuOpen.value = false
  loggingOut.value = true
  try {
    await logout()
    resetSiteBackgroundState()
    await navigateTo(localePath('/'))
  } finally {
    loggingOut.value = false
  }
}

async function loadUnreadMessageCount() {
  if (!hasPermission(Permission.SiteMessageRead)) {
    unreadMessageCount.value = 0
    return
  }
  try {
    unreadMessageCount.value = await siteApi.unreadMessageCount()
  } catch {
    unreadMessageCount.value = 0
  }
}

function handleMessagesRead() {
  void loadUnreadMessageCount()
}

function handleOpenChat() {
  chatOpen.value = true
}
</script>

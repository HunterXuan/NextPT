<template>
  <section class="app-card overflow-hidden">
    <!-- Clean Table Header (List View) -->
    <div
      v-if="viewMode === 'list'"
      class="hidden items-center gap-2 border-b border-neutral-200 bg-neutral-100/75 px-3.5 py-2.5 text-xs font-semibold text-neutral-600 lg:grid dark:border-neutral-800 dark:bg-neutral-950/70 dark:text-neutral-400"
      :class="gridColsClass"
    >
      <span>{{ $t('catalog.torrents.table.torrent') }}</span>
      <template v-for="col in sortableHeaderColumns" :key="col.key">
        <button
          v-if="isSortable"
          type="button"
          class="group inline-flex items-center justify-center gap-0.5 whitespace-nowrap rounded px-1 py-0.5 transition-colors hover:bg-neutral-200/70 hover:text-neutral-950 disabled:cursor-not-allowed disabled:opacity-60 dark:hover:bg-neutral-800/80 dark:hover:text-white"
          :class="[col.tabular ? 'tabular-nums' : '', sortDirection(col) ? 'text-primary' : '']"
          :disabled="pending"
          @click="toggleColumnSort(col)"
        >
          <span>{{ col.label }}</span>
          <UIcon
            :name="sortIcon(col)"
            class="size-3 shrink-0 transition-opacity"
            :class="sortDirection(col) ? 'opacity-100' : 'opacity-40 group-hover:opacity-80'"
          />
        </button>
        <span v-else class="text-center" :class="col.tabular ? 'tabular-nums' : ''">{{ col.label }}</span>
      </template>
      <span class="text-center">{{ $t('catalog.torrents.table.uploader') }}</span>
      <span class="text-center">{{ $t('catalog.torrents.table.actions') }}</span>
    </div>

    <!-- Loading Skeleton: List -->
    <div v-if="pending && torrents.length === 0 && viewMode === 'list'" class="divide-y divide-neutral-200/75 dark:divide-neutral-800/80">
      <div
        v-for="index in 8"
        :key="index"
        class="grid gap-2 px-3.5 py-3 lg:items-center"
        :class="gridColsClass"
      >
        <div class="flex items-center gap-3">
          <div class="h-[68px] w-[46px] shrink-0 animate-pulse rounded-md bg-neutral-100 dark:bg-neutral-800/70" />
          <div class="min-w-0 flex-1 space-y-2">
            <div class="h-4 w-32 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800/70" />
            <div class="h-4 w-4/5 animate-pulse rounded bg-neutral-200 dark:bg-neutral-800" />
            <div class="h-3 w-2/5 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800/70" />
          </div>
        </div>
        <div class="h-4 w-14 animate-pulse rounded bg-neutral-100 lg:justify-self-end dark:bg-neutral-800/70" />
        <div class="h-4 w-7 animate-pulse rounded bg-neutral-100 lg:justify-self-end dark:bg-neutral-800/70" />
        <div class="h-4 w-7 animate-pulse rounded bg-neutral-100 lg:justify-self-end dark:bg-neutral-800/70" />
        <div class="h-4 w-7 animate-pulse rounded bg-neutral-100 lg:justify-self-end dark:bg-neutral-800/70" />
        <div class="h-4 w-16 animate-pulse rounded bg-neutral-100 lg:justify-self-end dark:bg-neutral-800/70" />
        <div class="h-4 w-16 animate-pulse rounded bg-neutral-100 lg:justify-self-center dark:bg-neutral-800/70" />
        <div
          class="h-7 animate-pulse rounded-md bg-neutral-100 lg:justify-self-center dark:bg-neutral-800/70"
          :class="actionColWidth === 'wide' ? 'w-14' : 'w-7'"
        />
      </div>
    </div>

    <!-- Loading Skeleton: Poster Grid -->
    <div
      v-else-if="pending && torrents.length === 0 && viewMode === 'poster'"
      class="grid grid-cols-2 gap-3.5 p-3.5 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5"
    >
      <div
        v-for="index in 10"
        :key="index"
        class="overflow-hidden rounded-lg border border-neutral-200/80 bg-white dark:border-neutral-800 dark:bg-neutral-950/60"
      >
        <div class="aspect-[2/3] w-full animate-pulse bg-neutral-100 dark:bg-neutral-800/70" />
        <div class="space-y-2 p-2.5">
          <div class="h-4 w-5/6 animate-pulse rounded bg-neutral-200 dark:bg-neutral-800" />
          <div class="h-3 w-3/5 animate-pulse rounded bg-neutral-100 dark:bg-neutral-800/70" />
        </div>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="errorMessage" class="flex flex-col items-center justify-center px-4 py-16 text-center">
      <UIcon name="i-lucide-circle-alert" class="size-9 text-red-500" />
      <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ errorMessage }}</p>
      <UButton class="mt-4" color="neutral" variant="outline" size="sm" icon="i-lucide-refresh-cw" @click="$emit('retry')">
        {{ $t('common.retry') }}
      </UButton>
    </div>

    <!-- Empty State -->
    <div v-else-if="torrents.length === 0" class="flex flex-col items-center justify-center px-4 py-16 text-center">
      <UIcon :name="emptyIcon" class="size-9 text-neutral-400" />
      <p class="mt-3 text-sm font-medium text-neutral-950 dark:text-white">{{ emptyTitle }}</p>
      <p class="mt-1 max-w-md text-sm text-neutral-500 dark:text-neutral-400">{{ emptyDescription }}</p>
      <div v-if="$slots['empty-action']" class="mt-4">
        <slot name="empty-action" />
      </div>
    </div>

    <!-- Poster Wall View -->
    <div
      v-else-if="viewMode === 'poster'"
      class="grid grid-cols-2 gap-3.5 p-3.5 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5"
      :class="pending ? 'opacity-60 transition-opacity' : ''"
    >
      <article
        v-for="torrent in torrents"
        :key="torrent.id"
        class="group flex min-w-0 flex-col overflow-hidden rounded-lg border border-neutral-200/80 bg-white transition duration-200 hover:-translate-y-0.5 hover:border-primary/45 hover:shadow-md dark:border-neutral-800/90 dark:bg-neutral-950/70"
        :class="torrent.isPinned ? 'ring-1 ring-primary/35' : ''"
      >
        <div class="relative">
          <NuxtLink :to="localePath(`/catalog/torrents/${torrent.id}`)" class="block focus-visible:outline-2 focus-visible:outline-primary">
            <CatalogTorrentCover
              :src="torrent.coverUrl"
              :alt="torrent.name || `#${torrent.id}`"
              :category-label="categoryName(torrent.categoryId)"
              size="md"
              container-class="aspect-[2/3] w-full"
              img-class="transition-transform duration-300 ease-out group-hover:scale-[1.04]"
            >
              <!-- Top Corner Badges: clean category (left) + rating (right) only -->
              <div class="pointer-events-none absolute inset-x-0 top-0 z-10 flex items-start justify-between gap-1.5 p-2">
                <span class="inline-flex h-5 max-w-24 items-center gap-1 rounded-md bg-neutral-950/72 px-1.5 text-[10px] font-medium leading-none text-white shadow-xs">
                  <span class="size-1.5 shrink-0 rounded-full" :class="categoryDotClass(torrent.categoryId)" />
                  <span class="truncate">{{ categoryName(torrent.categoryId) }}</span>
                </span>
                <span
                  v-if="Number(torrent.rating || 0) > 0"
                  class="inline-flex h-5 shrink-0 items-center gap-0.5 rounded-md bg-neutral-950/75 px-1.5 text-[10px] font-semibold tabular-nums text-amber-300"
                >
                  <UIcon name="i-lucide-star" class="size-2.5 fill-amber-300 text-amber-300" />
                  {{ Number(torrent.rating).toFixed(1) }}
                </span>
              </div>

              <!-- Bottom Size Pill Overlay -->
              <div class="pointer-events-none absolute inset-x-0 bottom-0 flex items-end justify-between bg-gradient-to-t from-neutral-950/80 via-neutral-950/25 to-transparent px-2.5 pb-2 pt-7">
                <span class="rounded bg-neutral-950/65 px-1.5 py-0.5 text-[10px] font-semibold tabular-nums text-white/95">
                  {{ formatBytes(torrent.size) }}
                </span>
              </div>
            </CatalogTorrentCover>
          </NuxtLink>

          <div
            v-if="$slots['desktop-actions']"
            class="absolute bottom-2 right-2 z-10 flex items-center gap-1 rounded-md bg-white/95 p-0.5 shadow-sm ring-1 ring-black/10 opacity-100 transition sm:opacity-0 sm:group-hover:opacity-100 sm:focus-within:opacity-100 dark:bg-neutral-900/95 dark:ring-white/15"
          >
            <slot name="desktop-actions" :torrent="torrent" />
          </div>
        </div>

        <div class="flex min-w-0 flex-1 flex-col p-2.5">
          <div v-if="torrent.isPinned || nonPinnedStatusBadges(torrent).length > 0" class="mb-1 flex flex-wrap items-center gap-1">
            <UTooltip v-if="torrent.isPinned" :text="$t('catalog.torrents.status.pinned')" :delay-duration="200">
              <span class="inline-flex size-4.5 shrink-0 items-center justify-center rounded-full bg-amber-100 text-amber-600 ring-1 ring-amber-300/80 dark:bg-amber-950/70 dark:text-amber-300 dark:ring-amber-700/70">
                <UIcon name="i-lucide-pin" class="size-2.5" />
              </span>
            </UTooltip>
            <span
              v-for="badge in nonPinnedStatusBadges(torrent).slice(0, 2)"
              :key="badge.key"
              class="inline-flex h-4.5 items-center rounded-full px-1.5 text-[10px] font-semibold leading-none"
              :class="badge.class"
              :title="badge.title"
            >
              {{ badge.label }}
            </span>
          </div>
          <NuxtLink
            :to="localePath(`/catalog/torrents/${torrent.id}`)"
            class="line-clamp-2 break-words text-[13px] font-semibold leading-[1.35] text-neutral-950 hover:text-primary-700 dark:text-white dark:hover:text-primary-300"
            :title="torrent.name || `#${torrent.id}`"
          >
            {{ torrent.name || `#${torrent.id}` }}
          </NuxtLink>
          <p
            v-if="torrent.subTitle"
            class="mt-1 truncate text-[11px] text-neutral-500 dark:text-neutral-400"
            :title="torrent.subTitle"
          >
            {{ torrent.subTitle }}
          </p>

          <div class="mt-auto flex items-center justify-between gap-2 pt-2 text-[11px] tabular-nums">
            <div class="flex items-center gap-2">
              <span class="inline-flex items-center gap-0.5 font-semibold" :class="seederTextClass(torrent.seeders)" :title="$t('catalog.torrents.table.seeders')">
                <UIcon name="i-lucide-upload" class="size-3" />
                {{ numberFormatter.format(torrent.seeders) }}
              </span>
              <span class="inline-flex items-center gap-0.5 font-medium" :class="leecherTextClass(torrent.leechers)" :title="$t('catalog.torrents.table.leechers')">
                <UIcon name="i-lucide-download" class="size-3" />
                {{ numberFormatter.format(torrent.leechers) }}
              </span>
              <span class="inline-flex items-center gap-0.5" :class="snatchedTextClass(torrent.snatched)" :title="$t('catalog.torrents.table.completed')">
                <UIcon name="i-lucide-check" class="size-3" />
                {{ numberFormatter.format(torrent.snatched) }}
              </span>
            </div>
            <span class="truncate text-neutral-400 dark:text-neutral-500" :title="formatDateTime(torrent.createdAt, locale)">
              {{ formatRelativeDateTime(torrent.createdAt, locale) }}
            </span>
          </div>
        </div>
      </article>
    </div>

    <!-- Clean List Table View (Badges on Row 1 -> Title on Row 2 -> Subtitle on Row 3) -->
    <div
      v-else
      class="divide-y divide-neutral-200/90 dark:divide-neutral-800"
      :class="pending ? 'opacity-60 transition-opacity' : ''"
    >
      <article
        v-for="torrent in torrents"
        :key="torrent.id"
        class="group grid gap-3 px-3.5 py-3 transition-colors hover:bg-primary/[0.06] lg:items-center lg:gap-2 dark:hover:bg-primary/[0.10]"
        :class="[
          gridColsClass,
          torrent.isPinned
            ? 'app-pinned-row border-l-[3px] border-l-amber-400 pl-[11px] dark:border-l-amber-500'
            : 'even:bg-neutral-100/55 dark:even:bg-neutral-800/30'
        ]"
      >
        <div class="min-w-0">
          <div class="flex min-w-0 items-start gap-3.5">
            <!-- Thumbnail + Hover Poster Preview -->
            <UPopover
              v-if="torrent.coverUrl"
              mode="hover"
              :open-delay="180"
              :close-delay="80"
              :content="{ side: 'right', align: 'center', sideOffset: 12 }"
            >
              <NuxtLink
                :to="localePath(`/catalog/torrents/${torrent.id}`)"
                class="block shrink-0 rounded-md focus-visible:outline-2 focus-visible:outline-primary"
                :aria-label="torrent.name || `#${torrent.id}`"
              >
                <CatalogTorrentCover
                  :src="torrent.coverUrl"
                  :alt="torrent.name || `#${torrent.id}`"
                  :category-label="categoryName(torrent.categoryId)"
                  size="xs"
                  container-class="h-[68px] w-[46px] rounded-md shadow-2xs ring-1 ring-neutral-200/90 transition group-hover:ring-primary/50 dark:ring-neutral-800"
                  img-class="transition-transform duration-200 group-hover:scale-[1.04]"
                />
              </NuxtLink>
              <template #content>
                <div class="w-52 overflow-hidden rounded-lg border border-neutral-200 bg-white shadow-xl dark:border-neutral-800 dark:bg-neutral-900">
                  <CatalogTorrentCover
                    :src="torrent.coverUrl"
                    :alt="torrent.name || `#${torrent.id}`"
                    :category-label="categoryName(torrent.categoryId)"
                    size="md"
                    container-class="aspect-[2/3] w-full"
                  >
                    <span
                      v-if="Number(torrent.rating || 0) > 0"
                      class="absolute right-2 top-2 inline-flex h-5 items-center gap-0.5 rounded-md bg-neutral-950/75 px-1.5 text-[11px] font-semibold tabular-nums text-amber-300"
                    >
                      <UIcon name="i-lucide-star" class="size-3 fill-amber-300 text-amber-300" />
                      {{ Number(torrent.rating).toFixed(1) }}
                    </span>
                  </CatalogTorrentCover>
                  <div class="p-2.5">
                    <p class="line-clamp-2 break-words text-xs font-semibold leading-4 text-neutral-950 dark:text-white">
                      {{ torrent.name || `#${torrent.id}` }}
                    </p>
                    <p v-if="torrent.subTitle" class="mt-0.5 truncate text-[11px] text-neutral-500 dark:text-neutral-400">
                      {{ torrent.subTitle }}
                    </p>
                    <p class="mt-1 truncate text-[11px] tabular-nums text-neutral-400 dark:text-neutral-500">
                      {{ formatBytes(torrent.size) }} · {{ numberFormatter.format(torrent.seeders) }} {{ $t('catalog.torrents.table.seeders') }}
                    </p>
                  </div>
                </div>
              </template>
            </UPopover>
            <NuxtLink
              v-else
              :to="localePath(`/catalog/torrents/${torrent.id}`)"
              class="block shrink-0 rounded-md focus-visible:outline-2 focus-visible:outline-primary"
              :aria-label="torrent.name || `#${torrent.id}`"
            >
              <CatalogTorrentCover
                :category-label="categoryName(torrent.categoryId)"
                size="xs"
                container-class="h-[68px] w-[46px] rounded-md shadow-2xs ring-1 ring-neutral-200/90 dark:ring-neutral-800"
              />
            </NuxtLink>

            <!-- Row 1: Category / Rating / Promotion / Tags -> Row 2: Title -> Row 3: Subtitle -->
            <div class="flex min-w-0 flex-1 items-start justify-between gap-3">
              <div class="min-w-0 flex-1">
                <div class="flex min-w-0 flex-wrap items-center gap-1.5">
                  <UTooltip v-if="torrent.isPinned" :text="$t('catalog.torrents.status.pinned')" :delay-duration="200">
                    <span class="inline-flex size-5 shrink-0 items-center justify-center rounded-full bg-amber-100 text-amber-600 ring-1 ring-amber-300/80 dark:bg-amber-950/70 dark:text-amber-300 dark:ring-amber-700/70">
                      <UIcon name="i-lucide-pin" class="size-3" />
                    </span>
                  </UTooltip>
                  <span class="inline-flex h-5 max-w-28 shrink-0 items-center gap-1 rounded-full border border-neutral-200/90 bg-neutral-50/90 px-2 text-[10px] font-medium text-neutral-600 dark:border-neutral-700/80 dark:bg-neutral-800/80 dark:text-neutral-300">
                    <span class="size-1.5 shrink-0 rounded-full" :class="categoryDotClass(torrent.categoryId)" />
                    <span class="truncate">{{ categoryName(torrent.categoryId) }}</span>
                  </span>
                  <span
                    v-if="Number(torrent.rating || 0) > 0"
                    class="inline-flex h-5 shrink-0 items-center gap-0.5 rounded-full bg-amber-50 px-1.5 text-[10px] font-semibold tabular-nums text-amber-700 ring-1 ring-amber-200/80 dark:bg-amber-950/50 dark:text-amber-300 dark:ring-amber-800/70"
                  >
                    <UIcon name="i-lucide-star" class="size-2.5 fill-amber-500 text-amber-500 dark:fill-amber-300 dark:text-amber-300" />
                    {{ Number(torrent.rating).toFixed(1) }}
                  </span>
                  <span
                    v-for="badge in nonPinnedStatusBadges(torrent)"
                    :key="badge.key"
                    class="inline-flex h-5 shrink-0 items-center rounded-full px-2 text-[10px] font-semibold leading-none"
                    :class="badge.class"
                    :title="badge.title"
                  >
                    {{ badge.label }}
                  </span>
                  <template v-if="showTags && torrent.tags?.length">
                    <span
                      v-for="tag in torrent.tags.slice(0, 4)"
                      :key="tag.id"
                      class="inline-flex h-5 max-w-28 shrink-0 items-center truncate rounded border px-1.5 text-[10px] font-medium"
                      :class="tagGroupPillClass(tag.groupId)"
                    >
                      {{ tagName(tag) }}
                    </span>
                    <span v-if="torrent.tags.length > 4" class="inline-flex h-5 items-center text-[10px] text-neutral-400">+{{ torrent.tags.length - 4 }}</span>
                  </template>
                </div>

                <h2 class="mt-1 min-w-0 text-sm font-semibold leading-5">
                  <NuxtLink
                    :to="localePath(`/catalog/torrents/${torrent.id}`)"
                    class="block truncate text-neutral-950 transition-colors hover:text-primary-700 dark:text-white dark:hover:text-primary-300"
                  >
                    {{ torrent.name || `#${torrent.id}` }}
                  </NuxtLink>
                </h2>

                <p v-if="torrent.subTitle" class="mt-0.5 truncate text-xs text-neutral-500 dark:text-neutral-400">
                  {{ torrent.subTitle }}
                </p>
              </div>

              <div class="flex shrink-0 items-center gap-1 lg:hidden">
                <slot name="mobile-actions" :torrent="torrent" />
              </div>
            </div>
          </div>

          <div class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-neutral-500 lg:hidden dark:text-neutral-400">
            <IamUserPopover
              v-if="!torrent.anonymous && torrent.owner?.id"
              :user="torrent.owner"
              :fallback="ownerInfo(torrent).full"
            />
            <span v-else-if="torrent.anonymous && torrent.owner?.id" class="inline-flex items-center gap-1">
              <span>{{ $t('catalog.torrents.anonymous') }}</span>
              <span class="text-neutral-400 dark:text-neutral-500">(<IamUserPopover :user="torrent.owner" class="inline text-neutral-600 dark:text-neutral-300" />)</span>
            </span>
            <span v-else>{{ ownerInfo(torrent).full }}</span>
            <span :title="formatDateTime(torrent.createdAt, locale)">{{ formatRelativeDateTime(torrent.createdAt, locale) }}</span>
          </div>
        </div>

        <div class="hidden text-center text-xs font-medium tabular-nums text-neutral-700 lg:block dark:text-neutral-200">
          {{ formatBytes(torrent.size) }}
        </div>

        <div class="hidden justify-center lg:flex">
          <UTooltip v-if="torrent.myTransferState === 'seeding'" :text="$t('catalog.torrents.transferState.seeding')" :delay-duration="200">
            <span class="app-transfer-seeding inline-flex min-w-7 items-center justify-center rounded-md px-2 py-0.5 text-sm font-semibold tabular-nums text-emerald-700 dark:text-emerald-300">
              {{ numberFormatter.format(torrent.seeders) }}
            </span>
          </UTooltip>
          <span v-else class="text-sm font-semibold tabular-nums" :class="seederTextClass(torrent.seeders)">
            {{ numberFormatter.format(torrent.seeders) }}
          </span>
        </div>
        <div class="hidden justify-center lg:flex">
          <UTooltip v-if="torrent.myTransferState === 'leeching'" :text="$t('catalog.torrents.transferState.leeching')" :delay-duration="200">
            <span class="app-transfer-leeching inline-flex min-w-7 items-center justify-center rounded-md px-2 py-0.5 text-sm font-semibold tabular-nums text-sky-700 dark:text-sky-300">
              {{ numberFormatter.format(torrent.leechers) }}
            </span>
          </UTooltip>
          <UTooltip v-else-if="torrent.myTransferState === 'incompleted'" :text="$t('catalog.torrents.transferState.incompleted')" :delay-duration="200">
            <span class="inline-flex min-w-7 items-center justify-center rounded-md bg-neutral-200/65 px-2 py-0.5 text-sm font-semibold tabular-nums text-neutral-600 dark:bg-neutral-800 dark:text-neutral-300">
              {{ numberFormatter.format(torrent.leechers) }}
            </span>
          </UTooltip>
          <span v-else class="text-sm font-semibold tabular-nums" :class="leecherTextClass(torrent.leechers)">
            {{ numberFormatter.format(torrent.leechers) }}
          </span>
        </div>
        <div class="hidden justify-center lg:flex">
          <UTooltip v-if="torrent.myTransferState === 'completed'" :text="$t('catalog.torrents.transferState.completed')" :delay-duration="200">
            <span class="inline-flex min-w-7 items-center justify-center rounded-md bg-teal-500/14 px-2 py-0.5 text-sm font-semibold tabular-nums text-teal-700 dark:bg-teal-400/18 dark:text-teal-300">
              {{ numberFormatter.format(torrent.snatched) }}
            </span>
          </UTooltip>
          <span v-else class="text-sm font-medium tabular-nums" :class="snatchedTextClass(torrent.snatched)">
            {{ numberFormatter.format(torrent.snatched) }}
          </span>
        </div>
        <p class="hidden text-center text-xs text-neutral-500 lg:block dark:text-neutral-400" :title="formatDateTime(torrent.createdAt, locale)">
          {{ formatRelativeDateTime(torrent.createdAt, locale) }}
        </p>
        <div class="hidden min-w-0 text-center lg:block" :title="ownerInfo(torrent).full">
          <IamUserPopover
            v-if="!torrent.anonymous && torrent.owner?.id"
            :user="torrent.owner"
            :fallback="ownerInfo(torrent).primary"
            class="truncate text-xs leading-5 text-neutral-600 dark:text-neutral-300"
          />
          <template v-else-if="torrent.anonymous && torrent.owner?.id">
            <p class="truncate text-xs leading-5 text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.anonymous') }}</p>
            <p class="truncate text-[11px] leading-4 text-neutral-500 dark:text-neutral-400">
              (<IamUserPopover
                :user="torrent.owner"
                :fallback="torrent.owner.username || `#${torrent.owner.id}`"
                class="inline text-[11px] leading-4 text-neutral-500 hover:text-primary dark:text-neutral-400 dark:hover:text-primary-300"
              />)
            </p>
          </template>
          <p v-else class="truncate text-xs leading-5 text-neutral-600 dark:text-neutral-300">{{ ownerInfo(torrent).primary }}</p>
        </div>
        <div class="hidden justify-center gap-1 lg:flex">
          <slot name="desktop-actions" :torrent="torrent" />
        </div>

        <div class="grid grid-cols-4 gap-2 rounded-md bg-neutral-50 px-3 py-2 text-xs tabular-nums lg:hidden dark:bg-neutral-950">
          <div>
            <p class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.table.size') }}</p>
            <p class="mt-1 font-medium text-neutral-950 dark:text-white">{{ formatBytes(torrent.size) }}</p>
          </div>
          <div>
            <p class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.table.seeders') }}</p>
            <p class="mt-1 font-semibold" :class="seederTextClass(torrent.seeders)">{{ numberFormatter.format(torrent.seeders) }}</p>
          </div>
          <div>
            <p class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.table.leechers') }}</p>
            <p class="mt-1 font-semibold" :class="leecherTextClass(torrent.leechers)">{{ numberFormatter.format(torrent.leechers) }}</p>
          </div>
          <div>
            <p class="text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.table.completed') }}</p>
            <p class="mt-1 font-semibold" :class="snatchedTextClass(torrent.snatched)">{{ numberFormatter.format(torrent.snatched) }}</p>
          </div>
        </div>
      </article>
    </div>

    <div
      v-if="$slots.footer"
      class="border-t border-neutral-200/80 px-4 py-3 dark:border-neutral-800/80"
    >
      <slot name="footer" />
    </div>
  </section>
</template>

<script setup lang="ts">
import CatalogTorrentCover from '~/components/catalog/TorrentCover.vue'
import type { CatalogTagItem, TorrentListItem } from '~/composables/useCatalogTorrents'
import { buildTorrentStatusBadges, formatTorrentOwner } from '~/utils/catalogPresentation'
import { formatBytes, formatDateTime, formatRelativeDateTime, localizeI18nName } from '~/utils/format'
import { categoryDotClass, tagGroupPillClass } from '~/utils/ptVisual'

export type TorrentTableViewMode = 'list' | 'poster'

const props = withDefaults(defineProps<{
  torrents: TorrentListItem[]
  categoryNameMap: Map<number, string>
  pending: boolean
  errorMessage: string
  viewMode?: TorrentTableViewMode
  actionColWidth?: 'narrow' | 'wide'
  emptyIcon?: string
  emptyTitle: string
  emptyDescription: string
  showTags?: boolean
  sort?: string
}>(), {
  viewMode: 'list',
  actionColWidth: 'narrow',
  emptyIcon: 'i-lucide-inbox',
  showTags: true,
  sort: ''
})

const emit = defineEmits<{
  retry: []
  sortChange: [sort: string]
}>()

interface SortableHeaderColumn {
  key: string
  label: string
  desc: string
  asc: string
  tabular?: boolean
}

const { t, locale } = useI18n()
const localePath = useLocalePath()
const numberFormatter = computed(() => new Intl.NumberFormat(locale.value))

const isSortable = computed(() => Boolean(props.sort))

const sortableHeaderColumns = computed<SortableHeaderColumn[]>(() => [
  { key: 'size', label: t('catalog.torrents.table.size'), desc: 'size_desc', asc: 'size_asc' },
  { key: 'seeders', label: t('catalog.torrents.table.seeders'), desc: 'seeders', asc: 'seeders_asc', tabular: true },
  { key: 'leechers', label: t('catalog.torrents.table.leechers'), desc: 'leechers', asc: 'leechers_asc', tabular: true },
  { key: 'completed', label: t('catalog.torrents.table.completed'), desc: 'completed', asc: 'completed_asc', tabular: true },
  { key: 'createdAt', label: t('catalog.torrents.table.createdAt'), desc: 'newest', asc: 'oldest' }
])

function sortDirection(col: SortableHeaderColumn): 'desc' | 'asc' | null {
  if (props.sort === col.desc) return 'desc'
  if (props.sort === col.asc) return 'asc'
  return null
}

function sortIcon(col: SortableHeaderColumn): string {
  const dir = sortDirection(col)
  if (dir === 'desc') return 'i-lucide-arrow-down'
  if (dir === 'asc') return 'i-lucide-arrow-up'
  return 'i-lucide-chevrons-up-down'
}

function toggleColumnSort(col: SortableHeaderColumn) {
  if (!isSortable.value || props.pending) return
  if (props.sort === col.desc) {
    emit('sortChange', col.asc)
  } else if (props.sort === col.asc) {
    emit('sortChange', 'newest')
  } else {
    emit('sortChange', col.desc)
  }
}

const gridColsClass = computed(() => (
  props.actionColWidth === 'wide'
    ? 'lg:grid-cols-[minmax(0,1fr)_88px_60px_60px_60px_92px_100px_64px]'
    : 'lg:grid-cols-[minmax(0,1fr)_88px_60px_60px_60px_92px_100px_34px]'
))

function categoryName(categoryId: number) {
  return props.categoryNameMap.get(categoryId) || t('catalog.torrents.unknownCategory')
}

function tagName(tag: CatalogTagItem) {
  return localizeI18nName(tag.name, locale.value, tag.value)
}

function statusBadges(torrent: TorrentListItem) {
  return buildTorrentStatusBadges(torrent, locale.value, t)
}

function nonPinnedStatusBadges(torrent: TorrentListItem) {
  return statusBadges(torrent).filter(badge => badge.key !== 'pinned')
}

function ownerInfo(torrent: TorrentListItem) {
  return formatTorrentOwner(torrent, t)
}

function seederTextClass(count: number) {
  return Number(count || 0) > 0
    ? 'text-emerald-600 dark:text-emerald-400'
    : 'text-neutral-400 dark:text-neutral-500'
}

function leecherTextClass(count: number) {
  return Number(count || 0) > 0
    ? 'text-sky-600 dark:text-sky-400'
    : 'text-neutral-400 dark:text-neutral-500'
}

function snatchedTextClass(count: number) {
  return Number(count || 0) > 0
    ? 'text-neutral-700 dark:text-neutral-200'
    : 'text-neutral-400 dark:text-neutral-500'
}
</script>

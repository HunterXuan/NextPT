<template>
  <section id="torrent-metadata" class="app-card scroll-mt-24 overflow-hidden">
    <div class="flex flex-wrap items-center justify-between gap-3 px-4 py-3" :class="metadata.data ? 'border-b border-neutral-200/80 dark:border-neutral-800' : ''">
      <div class="flex items-center gap-2">
        <UIcon name="i-lucide-clapperboard" class="size-4 text-primary" />
        <h2 class="shrink-0 text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('catalog.torrents.metadata.title') }}</h2>
      </div>
      <div v-if="sources.length" class="min-w-0 flex-1 overflow-x-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
        <div class="ml-auto flex min-w-max items-center justify-end gap-1.5">
          <UTooltip v-for="source in sources" :key="source.provider" :text="source.label">
            <NuxtLink
              :to="source.url"
              target="_blank"
              rel="noopener noreferrer"
              class="group inline-flex h-6 shrink-0 items-center overflow-hidden rounded-full border border-neutral-200 bg-white text-xs transition hover:border-neutral-300 dark:border-neutral-700 dark:bg-neutral-900 dark:hover:border-neutral-600"
            >
              <span :class="['inline-flex self-stretch items-center px-2 font-semibold', providerPillClass(source.provider)]">{{ source.label }}</span>
              <span class="inline-flex self-stretch items-center border-l border-neutral-200 px-2 font-semibold tabular-nums text-neutral-950 dark:border-neutral-700 dark:text-white">
                {{ source.rating ? source.rating.toFixed(1) : '-' }}
              </span>
            </NuxtLink>
          </UTooltip>
        </div>
      </div>
    </div>

    <div v-if="metadata.data" class="p-4">
      <div class="min-w-0">
        <div class="flex flex-wrap items-baseline gap-x-2 gap-y-1">
          <h3 class="break-words text-base font-semibold text-neutral-950 dark:text-white">{{ metadata.data.title }}</h3>
          <span v-if="metadata.data.year" class="text-xs font-medium tabular-nums text-neutral-500 dark:text-neutral-400">{{ metadata.data.year }}</span>
          <span
            v-if="metadata.data.originalTitle && metadata.data.originalTitle !== metadata.data.title"
            class="text-xs text-neutral-500 dark:text-neutral-400"
          >
            {{ metadata.data.originalTitle }}
          </span>
        </div>

        <div v-if="metadata.data.genres?.length" class="mt-2.5 flex flex-wrap gap-1.5">
          <UBadge v-for="genre in metadata.data.genres" :key="genre" color="neutral" variant="soft" size="sm">{{ genre }}</UBadge>
        </div>

        <p v-if="metadata.data.overview" class="mt-3 text-sm leading-6 text-neutral-600 dark:text-neutral-300">{{ metadata.data.overview }}</p>
        <p v-else class="mt-3 text-sm text-neutral-500 dark:text-neutral-400">{{ $t('catalog.torrents.metadata.noOverview') }}</p>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { TorrentMetadataOut } from '~/composables/useCatalogTorrents'

const props = defineProps<{
  metadata: TorrentMetadataOut
}>()

const { t } = useI18n()

const sources = computed(() => {
  const binding = props.metadata.binding
  const ratings = new Map((props.metadata.sources || []).map((source) => [source.provider, source.rating]))
  const items: Array<{ provider: string, label: string, url: string, rating: number }> = []
  if (binding.tmdbId && binding.tmdbType) items.push({ provider: 'tmdb', label: providerLabel('tmdb'), url: `https://www.themoviedb.org/${binding.tmdbType}/${binding.tmdbId}`, rating: ratings.get('tmdb') || binding.tmdbRating || 0 })
  if (binding.imdbId) items.push({ provider: 'imdb', label: providerLabel('imdb'), url: `https://www.imdb.com/title/${binding.imdbId}/`, rating: ratings.get('imdb') || binding.imdbRating || 0 })
  if (binding.doubanId) items.push({ provider: 'douban', label: providerLabel('douban'), url: `https://movie.douban.com/subject/${binding.doubanId}/`, rating: ratings.get('douban') || binding.doubanRating || 0 })
  if (binding.bangumiId) items.push({ provider: 'bangumi', label: providerLabel('bangumi'), url: `https://bgm.tv/subject/${binding.bangumiId}`, rating: ratings.get('bangumi') || binding.bangumiRating || 0 })
  return items
})

function providerLabel(provider: string) {
  if (provider === 'imdb') return 'IMDb'
  if (provider === 'tmdb' || provider === 'douban' || provider === 'bangumi') {
    return t(`catalog.torrents.metadata.providers.${provider}`)
  }
  return provider
}

function providerPillClass(provider: string) {
  if (provider === 'tmdb') return 'bg-cyan-50 text-cyan-700 dark:bg-cyan-950/50 dark:text-cyan-300'
  if (provider === 'imdb') return 'bg-amber-50 text-amber-700 dark:bg-amber-950/50 dark:text-amber-300'
  if (provider === 'douban') return 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/50 dark:text-emerald-300'
  if (provider === 'bangumi') return 'bg-rose-50 text-rose-700 dark:bg-rose-950/50 dark:text-rose-300'
  return 'bg-neutral-50 text-neutral-600 dark:bg-neutral-800 dark:text-neutral-300'
}
</script>

<template>
  <div>
    <!-- Guest Hero: Restrained Editorial Split (No SaaS Clichés) -->
    <section class="py-14 sm:py-20 lg:py-24">
      <div class="mx-auto grid max-w-7xl items-center gap-10 px-4 sm:px-6 lg:grid-cols-[minmax(0,1.08fr)_minmax(0,0.92fr)] lg:gap-12 lg:px-8">
        <div class="min-w-0">
          <p class="text-xs font-medium tracking-wider text-primary">
            {{ $t('home.guest.eyebrow') }}
          </p>

          <h1 class="mt-4 text-4xl font-semibold leading-[1.24] text-neutral-950 sm:text-5xl sm:leading-[1.22] lg:text-[3.25rem] dark:text-white">
            <span class="block">{{ $t('home.guest.title') }}</span>
            <span class="mt-1 block">{{ $t('home.guest.titleAccent') }}</span>
          </h1>

          <p class="mt-5 max-w-lg text-base leading-7 text-neutral-600 sm:leading-8 dark:text-neutral-400">
            {{ $t('home.guest.description') }}
          </p>

          <div class="mt-8 flex flex-wrap items-center gap-3">
            <UButton
              color="primary"
              size="lg"
              icon="i-lucide-user-plus"
              class="rounded-lg px-6"
              :to="localePath('/register')"
            >
              {{ $t('home.guest.primaryAction') }}
            </UButton>
            <UButton
              color="neutral"
              variant="outline"
              size="lg"
              icon="i-lucide-log-in"
              class="rounded-lg bg-white/85 px-6 dark:bg-neutral-900/70"
              :to="localePath('/login')"
            >
              {{ $t('home.guest.secondaryAction') }}
            </UButton>
          </div>
        </div>

        <dl class="divide-y divide-neutral-300/65 border-y border-neutral-300/65 dark:divide-neutral-800 dark:border-neutral-800">
          <div
            v-for="(item, index) in guestStats"
            :key="item.label"
            class="grid grid-cols-[1.5rem_minmax(0,1fr)] items-baseline gap-x-3 py-5"
          >
            <span class="font-mono text-xs font-semibold text-primary/75 tabular-nums">
              {{ String(index + 1).padStart(2, '0') }}
            </span>
            <div class="min-w-0">
              <div class="flex flex-wrap items-baseline gap-x-2.5 gap-y-0.5">
                <dt class="text-sm font-semibold text-neutral-950 dark:text-white">{{ item.value }}</dt>
                <span class="text-xs text-neutral-400 dark:text-neutral-500">{{ item.label }}</span>
              </div>
              <dd class="mt-1.5 text-sm leading-6 text-neutral-600 dark:text-neutral-400">
                {{ item.note }}
              </dd>
            </div>
          </div>
        </dl>
      </div>
    </section>

    <!-- Features Section -->
    <section class="border-t border-neutral-200/70 bg-white/75 py-14 lg:py-16 dark:border-neutral-800/75 dark:bg-neutral-950/60">
      <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <div class="max-w-2xl">
          <p class="text-xs font-semibold tracking-wide text-primary">{{ $t('home.guest.features.eyebrow') }}</p>
          <h2 class="mt-2 text-2xl font-semibold text-neutral-950 sm:text-3xl dark:text-white">{{ $t('home.guest.features.title') }}</h2>
          <p class="mt-3 text-sm leading-6 text-neutral-600 dark:text-neutral-400">{{ $t('home.guest.features.description') }}</p>
        </div>

        <div class="mt-8 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          <article v-for="feature in guestFeatures" :key="feature.title" class="app-card app-card-interactive p-5">
            <span class="flex size-10 items-center justify-center rounded-xl" :class="feature.iconClass">
              <UIcon :name="feature.icon" class="size-5" />
            </span>
            <h3 class="mt-4 text-base font-semibold text-neutral-950 dark:text-white">{{ feature.title }}</h3>
            <p class="mt-2 text-sm leading-6 text-neutral-600 dark:text-neutral-300">{{ feature.description }}</p>
          </article>
        </div>
      </div>
    </section>

    <!-- How It Works: 4-Step Horizontal Flow -->
    <section class="border-y border-neutral-200/70 py-14 lg:py-16 dark:border-neutral-800/75">
      <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <div class="max-w-2xl">
          <p class="text-xs font-semibold tracking-wide text-primary">{{ $t('home.guest.flow.eyebrow') }}</p>
          <h2 class="mt-2 text-2xl font-semibold text-neutral-950 sm:text-3xl dark:text-white">{{ $t('home.guest.flow.title') }}</h2>
          <p class="mt-3 text-sm leading-6 text-neutral-600 dark:text-neutral-400">{{ $t('home.guest.flow.description') }}</p>
        </div>

        <div class="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <article v-for="(step, index) in guestFlow" :key="step.title" class="app-card p-5">
            <div class="flex items-center justify-between gap-2">
              <span class="app-selected inline-flex size-8 items-center justify-center rounded-lg border border-primary/20 text-xs font-semibold tabular-nums">
                {{ String(index + 1).padStart(2, '0') }}
              </span>
              <UIcon :name="step.icon" class="size-4.5 text-neutral-400 dark:text-neutral-500" />
            </div>
            <h3 class="mt-4 text-base font-semibold text-neutral-950 dark:text-white">{{ step.title }}</h3>
            <p class="mt-2 text-sm leading-6 text-neutral-600 dark:text-neutral-300">{{ step.description }}</p>
          </article>
        </div>
      </div>
    </section>

    <!-- FAQ + Sticky CTA -->
    <section class="bg-white/75 py-14 lg:py-16 dark:bg-neutral-950/60">
      <div class="mx-auto grid max-w-7xl items-start gap-8 px-4 sm:px-6 lg:grid-cols-[minmax(0,1fr)_380px] lg:gap-10 lg:px-8">
        <div>
          <p class="text-xs font-semibold tracking-wide text-primary">{{ $t('home.guest.faq.eyebrow') }}</p>
          <h2 class="mt-2 text-2xl font-semibold text-neutral-950 sm:text-3xl dark:text-white">{{ $t('home.guest.faq.title') }}</h2>
          <div class="app-card mt-6 divide-y divide-neutral-200/80 overflow-hidden dark:divide-neutral-800/80">
            <details v-for="item in guestFaqs" :key="item.question" class="group">
              <summary class="flex cursor-pointer list-none items-center justify-between gap-4 px-5 py-4 text-sm font-semibold text-neutral-950 transition-colors hover:bg-neutral-50/75 dark:text-white dark:hover:bg-neutral-900/50">
                <span>{{ item.question }}</span>
                <UIcon name="i-lucide-chevron-down" class="size-4 shrink-0 text-neutral-400 transition-transform duration-200 group-open:rotate-180 group-open:text-primary" />
              </summary>
              <p class="px-5 pb-4 text-sm leading-6 text-neutral-600 dark:text-neutral-300">{{ item.answer }}</p>
            </details>
          </div>
        </div>

        <aside class="app-banner p-6 lg:sticky lg:top-24">
          <span class="app-selected inline-flex size-10 items-center justify-center rounded-xl border border-primary/20">
            <UIcon name="i-lucide-ticket-plus" class="size-5" />
          </span>
          <h2 class="mt-4 text-xl font-semibold text-neutral-950 dark:text-white">{{ $t('home.guest.cta.title') }}</h2>
          <p class="mt-2.5 text-sm leading-6 text-neutral-600 dark:text-neutral-300">{{ $t('home.guest.cta.description') }}</p>
          <div class="mt-6 grid gap-2.5">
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
  </div>
</template>

<script setup lang="ts">
const { t } = useI18n()
const localePath = useLocalePath()

const guestStats = computed(() => [
  {
    label: t('home.guest.stats.privacy'),
    value: t('home.guest.stats.privacyValue'),
    note: t('home.guest.stats.privacyNote')
  },
  {
    label: t('home.guest.stats.ratio'),
    value: t('home.guest.stats.ratioValue'),
    note: t('home.guest.stats.ratioNote')
  },
  {
    label: t('home.guest.stats.community'),
    value: t('home.guest.stats.communityValue'),
    note: t('home.guest.stats.communityNote')
  }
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
    icon: 'i-lucide-ticket',
    title: t('home.guest.flow.items.invite.title'),
    description: t('home.guest.flow.items.invite.description')
  },
  {
    icon: 'i-lucide-search',
    title: t('home.guest.flow.items.discover.title'),
    description: t('home.guest.flow.items.discover.description')
  },
  {
    icon: 'i-lucide-hard-drive-upload',
    title: t('home.guest.flow.items.seed.title'),
    description: t('home.guest.flow.items.seed.description')
  },
  {
    icon: 'i-lucide-messages-square',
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
</script>

export const SEGMENTED_TRACK_CLASS = 'inline-flex w-fit max-w-full items-center gap-0.5 rounded-lg border border-neutral-200/80 bg-neutral-50/90 p-0.5 dark:border-neutral-800 dark:bg-neutral-950/70'

export const SEGMENTED_BANNER_TRACK_CLASS = 'inline-flex w-fit max-w-full items-center gap-0.5 rounded-lg border border-neutral-200/80 bg-white/85 p-0.5 dark:border-neutral-800 dark:bg-neutral-950/60'

export function segmentedItemClass(active: boolean) {
  return [
    'inline-flex h-[26px] shrink-0 items-center justify-center gap-1.5 whitespace-nowrap rounded-md px-2.5 text-xs font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-60',
    active
      ? 'app-selected'
      : 'text-neutral-600 hover:bg-neutral-100/90 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white'
  ].join(' ')
}

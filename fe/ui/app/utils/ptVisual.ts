const categoryDots = [
  'bg-teal-500',
  'bg-sky-500',
  'bg-indigo-500',
  'bg-rose-400',
  'bg-amber-500',
  'bg-violet-500',
  'bg-emerald-500',
  'bg-cyan-500'
] as const

const tagGroupPills = [
  'border-sky-200/80 bg-sky-50 text-sky-700 dark:border-sky-500/25 dark:bg-sky-500/12 dark:text-sky-300',
  'border-violet-200/80 bg-violet-50 text-violet-700 dark:border-violet-500/25 dark:bg-violet-500/12 dark:text-violet-300',
  'border-amber-200/80 bg-amber-50 text-amber-700 dark:border-amber-500/25 dark:bg-amber-500/12 dark:text-amber-300',
  'border-teal-200/80 bg-teal-50 text-teal-700 dark:border-teal-500/25 dark:bg-teal-500/12 dark:text-teal-300',
  'border-rose-200/80 bg-rose-50 text-rose-700 dark:border-rose-500/25 dark:bg-rose-500/12 dark:text-rose-300',
  'border-emerald-200/80 bg-emerald-50 text-emerald-700 dark:border-emerald-500/25 dark:bg-emerald-500/12 dark:text-emerald-300'
] as const

function stableHashIndex(value: number | string | null | undefined, length: number) {
  if (length <= 0) return 0
  const numeric = Number(value)
  if (Number.isFinite(numeric) && String(value ?? '').trim() !== '') {
    return Math.abs(Math.trunc(numeric)) % length
  }
  const text = String(value || '')
  let hash = 0
  for (const char of text) {
    hash = (hash * 31 + char.charCodeAt(0)) >>> 0
  }
  return hash % length
}

export function categoryDotClass(key: number | string | null | undefined) {
  return categoryDots[stableHashIndex(key, categoryDots.length)]
}

export function tagGroupPillClass(groupId: number | string | null | undefined) {
  return tagGroupPills[stableHashIndex(groupId, tagGroupPills.length)]
}

export function torrentPromotionBadgeClass(spState?: number | null) {
  const key = Number(spState || 0)
  // 1: Free, 2: 2x, 3: 2x Free, 4: 50%, 5: 2x 50%, 6: 30%
  if (key === 3) {
    return 'border border-amber-200/90 bg-amber-50 text-amber-700 dark:border-amber-500/30 dark:bg-amber-500/15 dark:text-amber-300'
  }
  if (key === 1) {
    return 'border border-emerald-200/80 bg-emerald-50 text-emerald-700 dark:border-emerald-500/25 dark:bg-emerald-500/14 dark:text-emerald-300'
  }
  if (key === 2) {
    return 'border border-indigo-200/80 bg-indigo-50 text-indigo-700 dark:border-indigo-500/25 dark:bg-indigo-500/14 dark:text-indigo-300'
  }
  if (key === 5) {
    return 'border border-teal-200/80 bg-teal-50 text-teal-700 dark:border-teal-500/25 dark:bg-teal-500/14 dark:text-teal-300'
  }
  if (key === 6) {
    return 'border border-violet-200/80 bg-violet-50 text-violet-700 dark:border-violet-500/25 dark:bg-violet-500/14 dark:text-violet-300'
  }
  return 'border border-sky-200/80 bg-sky-50 text-sky-700 dark:border-sky-500/25 dark:bg-sky-500/14 dark:text-sky-300'
}

export function torrentPinnedBadgeClass() {
  return 'border border-amber-200/90 bg-amber-50 text-amber-700 dark:border-amber-500/30 dark:bg-amber-500/14 dark:text-amber-300'
}

export function torrentFeaturedBadgeClass() {
  return 'border border-primary-200/80 bg-primary-50 text-primary-700 dark:border-primary-500/30 dark:bg-primary-500/14 dark:text-primary-300'
}

export function forumReplyBadgeClass(replyCount?: number | null) {
  const count = Number(replyCount || 0)
  if (count >= 30) {
    return 'border border-orange-200/80 bg-orange-50 text-orange-700 hover:bg-orange-100/80 dark:border-orange-500/25 dark:bg-orange-500/14 dark:text-orange-300 dark:hover:bg-orange-500/22'
  }
  if (count >= 10) {
    return 'app-selected border border-primary/20 hover:opacity-90'
  }
  return 'border border-transparent bg-neutral-100/90 text-neutral-600 hover:bg-primary-50 hover:text-primary-700 dark:bg-neutral-800/80 dark:text-neutral-300 dark:hover:bg-primary-950/60 dark:hover:text-primary-200'
}

export function isVipActive(vipUntil?: string | null) {
  if (!vipUntil) return false
  const date = new Date(vipUntil.includes('T') ? vipUntil : vipUntil.replace(' ', 'T'))
  return !Number.isNaN(date.getTime()) && date.getTime() > Date.now()
}

export function roleBadgeColor(role?: { isStaff?: boolean; level?: number } | null): 'error' | 'primary' | 'success' | 'info' | 'neutral' {
  if (role?.isStaff) return 'error'
  const level = Number(role?.level || 0)
  if (level >= 6) return 'primary'
  if (level >= 4) return 'info'
  if (level >= 2) return 'success'
  return 'neutral'
}

export function roleNameTextClass(role?: { isStaff?: boolean; level?: number } | null, vipActive = false) {
  if (role?.isStaff) return 'text-rose-600 dark:text-rose-300'
  if (vipActive) return 'text-amber-700 dark:text-amber-300'
  const level = Number(role?.level || 0)
  if (level >= 6) return 'text-indigo-600 dark:text-indigo-300'
  if (level >= 4) return 'text-teal-700 dark:text-teal-300'
  return 'text-neutral-950 dark:text-white'
}

export function shareRatioToneClass(ratio?: number | null, downloaded?: number | null) {
  if (!downloaded || downloaded <= 0) return 'text-emerald-600 dark:text-emerald-400'
  const value = Number(ratio || 0)
  if (value >= 2) return 'text-emerald-600 dark:text-emerald-400'
  if (value >= 1) return 'text-teal-700 dark:text-teal-300'
  if (value >= 0.5) return 'text-amber-600 dark:text-amber-400'
  return 'text-rose-600 dark:text-rose-400'
}

export function calculateAnnouncementReadSeconds(content?: string | null) {
  const plain = String(content || '')
    .replace(/<[^>]+>/g, ' ')
    .replace(/!\[[^\]]*\]\([^)]*\)/g, ' ')
    .replace(/\[([^\]]+)\]\([^)]*\)/g, '$1')
    .replace(/[#>*`~_-]+/g, ' ')
    .replace(/\s+/g, '')
    .trim()
  const length = Array.from(plain).length
  if (length === 0) return 3
  return Math.min(20, Math.max(3, Math.ceil(length / 60)))
}

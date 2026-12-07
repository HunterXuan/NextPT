import { formatDateTime, parseDateTime } from '~/utils/format'
import {
  torrentFeaturedBadgeClass,
  torrentPinnedBadgeClass,
  torrentPromotionBadgeClass
} from '~/utils/ptVisual'

export interface TorrentStatusBadge {
  key: string
  label: string
  class: string
  title: string
}

type Translator = (key: string, params?: Record<string, unknown>) => string

export const SUBTITLE_LANGUAGE_OPTIONS = [
  { value: 'zh-CN', label: '简体中文' },
  { value: 'zh-TW', label: '繁體中文' },
  { value: 'en-US', label: 'English' },
  { value: 'ja-JP', label: '日本語' },
  { value: 'ko-KR', label: '한국어' },
  { value: 'other', label: 'Other' }
] as const

const SUBTITLE_LANGUAGE_MAP = new Map<string, string>(
  SUBTITLE_LANGUAGE_OPTIONS.map(option => [option.value, option.label])
)

export function subtitleLanguageLabel(language?: string | null) {
  if (!language) return '-'
  return SUBTITLE_LANGUAGE_MAP.get(language) || language
}

export function isPromotionActive(torrent: { spState?: number | null; spExpireAt?: string | null }) {
  if (!torrent.spState) return false
  if (!torrent.spExpireAt) return true

  const expireAt = parseDateTime(torrent.spExpireAt)
  return !expireAt || expireAt.getTime() > Date.now()
}

export function torrentPromotionLabel(spState: number | null | undefined, t: Translator) {
  const key = Number(spState || 0)
  return key >= 1 && key <= 6 ? t(`catalog.torrents.status.promotion.${key}`) : ''
}

export function buildTorrentStatusBadges(
  torrent: {
    isPinned?: boolean
    isFeatured?: boolean
    spState?: number | null
    spExpireAt?: string | null
  },
  locale: string,
  t: Translator
): TorrentStatusBadge[] {
  const badges: TorrentStatusBadge[] = []
  if (torrent.isPinned) {
    badges.push({
      key: 'pinned',
      label: t('catalog.torrents.status.pinned'),
      class: torrentPinnedBadgeClass(),
      title: t('catalog.torrents.status.pinned')
    })
  }
  if (torrent.isFeatured) {
    badges.push({
      key: 'featured',
      label: t('catalog.torrents.status.featured'),
      class: torrentFeaturedBadgeClass(),
      title: t('catalog.torrents.status.featured')
    })
  }

  const promotionLabel = torrentPromotionLabel(torrent.spState, t)
  if (promotionLabel && isPromotionActive(torrent)) {
    badges.push({
      key: `sp-${torrent.spState}`,
      label: promotionLabel,
      class: torrentPromotionBadgeClass(torrent.spState),
      title: torrent.spExpireAt
        ? t('catalog.torrents.status.expiresAt', { time: formatDateTime(torrent.spExpireAt, locale) })
        : promotionLabel
    })
  }
  return badges
}

export function formatTorrentOwner(
  source: { anonymous?: boolean; owner?: { id?: number; username?: string } | null },
  t: Translator
) {
  const ownerId = Number(source.owner?.id || 0)
  const rawName = source.owner?.username || (ownerId > 0 ? `#${ownerId}` : '')
  if (source.anonymous) {
    return {
      full: ownerId > 0 ? t('catalog.torrents.anonymousOwner', { name: rawName }) : t('catalog.torrents.anonymous'),
      primary: t('catalog.torrents.anonymous'),
      secondary: ownerId > 0 ? `(${rawName})` : ''
    }
  }
  const primary = ownerId > 0 ? rawName : '-'
  return {
    full: primary,
    primary,
    secondary: ''
  }
}

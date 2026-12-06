import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  calculateAnnouncementReadSeconds,
  categoryDotClass,
  forumReplyBadgeClass,
  isVipActive,
  roleBadgeColor,
  roleNameTextClass,
  shareRatioToneClass,
  tagGroupPillClass,
  torrentPromotionBadgeClass
} from '../app/utils/ptVisual.ts'

test('promotion states map to distinct restrained visual classes', () => {
  const free = torrentPromotionBadgeClass(1)
  const twoX = torrentPromotionBadgeClass(2)
  const twoXFree = torrentPromotionBadgeClass(3)
  const half = torrentPromotionBadgeClass(4)
  const twoXHalf = torrentPromotionBadgeClass(5)
  const thirty = torrentPromotionBadgeClass(6)
  assert.equal(new Set([free, twoX, twoXFree, half, twoXHalf, thirty]).size, 6)
  assert.ok(twoXFree.includes('amber'))
  assert.ok(free.includes('emerald'))
})

test('category dots and tag group pills hash deterministically', () => {
  assert.equal(categoryDotClass(1), categoryDotClass('1'))
  assert.equal(tagGroupPillClass(3), tagGroupPillClass(3))
  assert.ok(categoryDotClass('movies').startsWith('bg-'))
})

test('forum reply badge distinguishes cold, active, and hot topics', () => {
  const cold = forumReplyBadgeClass(2)
  const warm = forumReplyBadgeClass(12)
  const hot = forumReplyBadgeClass(42)
  assert.notEqual(cold, warm)
  assert.notEqual(warm, hot)
  assert.ok(hot.includes('orange'))
})

test('VIP, role, and share ratio visual helpers handle edge cases', () => {
  assert.equal(isVipActive(null), false)
  assert.equal(isVipActive('2000-01-01 00:00:00'), false)
  assert.equal(isVipActive(new Date(Date.now() + 86400_000).toISOString()), true)
  assert.equal(roleBadgeColor({ isStaff: true, level: 10 }), 'error')
  assert.ok(roleNameTextClass({ isStaff: false, level: 1 }, true).includes('amber'))
  assert.ok(shareRatioToneClass(3.2, 1024).includes('emerald'))
  assert.ok(shareRatioToneClass(0.3, 1024).includes('rose'))
})

test('announcement reading countdown scales cleanly with content length', () => {
  assert.equal(calculateAnnouncementReadSeconds(''), 3)
  assert.equal(calculateAnnouncementReadSeconds('短公告内容'), 3)
  assert.equal(calculateAnnouncementReadSeconds('字'.repeat(300)), 5)
  assert.equal(calculateAnnouncementReadSeconds('字'.repeat(3000)), 20)
})

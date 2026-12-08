import { describe, expect, it } from 'vitest'
import { ago, krw, kstDateTime, runStatusLabel } from '../app/utils/format'

describe('format', () => {
  it('UTC 시각을 한국 시간으로 표시', () => {
    expect(kstDateTime('2026-12-08T12:30:00Z')).toBe('2026-12-08 21:30')
    expect(kstDateTime('2026-12-08T15:05:00Z')).toBe('2026-12-09 00:05')
    expect(kstDateTime(null)).toBe('-')
    expect(kstDateTime('nope')).toBe('-')
  })

  it('경과 시간', () => {
    const now = Date.parse('2026-12-08T12:00:00Z')
    expect(ago('2026-12-08T11:59:40Z', now)).toBe('방금')
    expect(ago('2026-12-08T11:30:00Z', now)).toBe('30분 전')
    expect(ago('2026-12-08T09:00:00Z', now)).toBe('3시간 전')
    expect(ago('2026-12-04T12:00:00Z', now)).toBe('4일 전')
    expect(ago(undefined, now)).toBe('-')
  })

  it('엔화는 100엔 기준, 달러는 1달러 기준', () => {
    expect(krw('JPY', 9.3051)).toBe('100엔 = 930.51원')
    expect(krw('USD', 1388.5)).toBe('1달러 = 1,388.5원')
  })

  it('수집 상태 이름', () => {
    expect(runStatusLabel('ok')).toBe('새 환율 저장')
    expect(runStatusLabel('error')).toBe('실패')
    expect(runStatusLabel('x')).toBe('x')
  })
})

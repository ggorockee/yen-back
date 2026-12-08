/** 서버 시각(UTC ISO) → 한국 시간 "2026-12-08 21:30" */
export function kstDateTime(iso?: string | null): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '-'
  const k = new Date(d.getTime() + 9 * 3600 * 1000)
  const p = (n: number) => String(n).padStart(2, '0')
  return `${k.getUTCFullYear()}-${p(k.getUTCMonth() + 1)}-${p(k.getUTCDate())} ${p(k.getUTCHours())}:${p(k.getUTCMinutes())}`
}

/** 지금부터 얼마 전인지 ("3분 전", "2시간 전", "4일 전") */
export function ago(iso?: string | null, now: number = Date.now()): string {
  if (!iso) return '-'
  const t = new Date(iso).getTime()
  if (Number.isNaN(t)) return '-'
  const min = Math.max(0, Math.floor((now - t) / 60000))
  if (min < 1) return '방금'
  if (min < 60) return `${min}분 전`
  const h = Math.floor(min / 60)
  if (h < 48) return `${h}시간 전`
  return `${Math.floor(h / 24)}일 전`
}

/** 1단위당 원화 → 화면 표기. 엔화는 100엔 기준으로 보여 준다 (고시 단위와 같게). */
export function krw(currency: string, perUnit: number): string {
  const unit = currency === 'JPY' ? 100 : 1
  const v = perUnit * unit
  const name = currency === 'JPY' ? '엔' : currency === 'USD' ? '달러' : ` ${currency}`
  return `${unit}${name} = ${v.toLocaleString('ko-KR', { maximumFractionDigits: 2 })}원`
}

/** 수집 결과 상태 → 한국어 */
export function runStatusLabel(status: string): string {
  switch (status) {
    case 'ok': return '새 환율 저장'
    case 'empty': return '새 고시 없음'
    case 'error': return '실패'
  }
  return status
}

import type { FetchError } from 'ofetch'

/** Go API 호출. 세션 쿠키(ybk_admin)를 함께 보낸다. */
export function useApi() {
  const config = useRuntimeConfig()
  const base = config.public.apiBase as string

  const api = $fetch.create({
    baseURL: base,
    credentials: 'include',
    async onResponseError({ request, response }) {
      // 세션 확인(/me)은 미들웨어가 직접 처리하므로 여기서 이동하지 않는다
      if (response.status !== 401 || String(request).endsWith('/admin/v1/me')) return
      useAuth().user.value = null
      if (useRouter().currentRoute.value.path !== '/login') await navigateTo('/login')
    }
  })

  return { api, base }
}

/** 서버 오류 메시지를 사람이 읽을 문장으로 */
export function apiErrorMessage(e: unknown): string {
  const err = e as FetchError<{ error?: string }>
  const status = err?.response?.status
  const msg = err?.data?.error
  switch (status) {
    case 401: return '로그인이 필요합니다.'
    case 403: return '관리자 권한이 없는 계정입니다.'
    case 429: return '로그인 시도가 너무 많습니다. 1분 뒤 다시 시도해 주세요.'
    case 502: return `수출입은행 환율 수집에 실패했습니다: ${msg ?? ''}`
    case 503: return '서버에 연결할 수 없습니다.'
  }
  return msg ?? '요청을 처리하지 못했습니다.'
}

<script setup lang="ts">
// 돌려받엔 서버 상태: 환율·수집 기록·근처 지점 검색 사용량·면세 제도 값·매장 목록.
// 서버에 DB가 없어 수집 기록은 서버가 마지막으로 시작된 뒤의 것만 보인다.
interface Rate { krw_per_unit: number, raw: string, unit: number }
interface Run { at: string, status: 'ok' | 'empty' | 'error' | string, message: string }
interface Status {
  server: { version: string, commit: string, started_at: string, store: string }
  rates: { available: boolean, base_date?: string, fetched_at?: string, stale: boolean, source?: string, rates?: Record<string, Rate> }
  collector: { interval_minutes: number, runs: Run[] }
  places: { enabled: boolean, calls_today: number, daily_limit: number }
  rules: {
    version: string
    effective_from: string
    min_purchase_excl_tax_yen: number
    customs_deadline_days: number
    standard_tax_rate_pct: number
    reduced_tax_rate_pct: number
    korea_duty_free_usd: number
    notice: string
    sources: { title: string, url: string }[]
  }
  stores: { version: string, note: string, count: number }
}

const { api } = useApi()
const toast = useToast()
const config = useRuntimeConfig()

const { data: status, status: loadState, error: loadError, refresh } = await useAsyncData('status', () => api<Status>('/admin/v1/status'), { server: false })
const collecting = ref(false)

async function collect() {
  collecting.value = true
  try {
    const res = await api<{ status: string, base_date?: string, calls: number }>('/admin/v1/rates/collect', { method: 'POST' })
    toast.add({
      title: res.status === 'updated' ? `새 환율을 저장했습니다 (기준일 ${res.base_date})` : '새로 고시된 환율이 없습니다',
      description: `수출입은행 호출 ${res.calls}회`,
      color: res.status === 'updated' ? 'success' : 'info'
    })
    await refresh()
  } catch (e) {
    toast.add({ title: '수집하지 못했습니다', description: apiErrorMessage(e), color: 'error' })
  } finally {
    collecting.value = false
  }
}

const placesRatio = computed(() => {
  const p = status.value?.places
  return p && p.daily_limit > 0 ? Math.min(100, Math.round((p.calls_today / p.daily_limit) * 100)) : 0
})
const placesColor = computed(() => placesRatio.value >= 100 ? 'error' : placesRatio.value >= 80 ? 'warning' : 'primary')
const lastSuccess = computed(() => status.value?.collector.runs.find(r => r.status !== 'error'))
const runColor = (s: string) => s === 'ok' ? 'success' : s === 'error' ? 'error' : 'neutral'
</script>

<template>
  <UContainer class="flex flex-col gap-4 py-4 sm:gap-6 sm:py-8">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-2xl font-bold">
          서버 상태
        </h1>
        <p class="text-sm text-muted">
          돌려받엔 API(yen-back.woohalabs.com) · 추이와 알림은
          <ULink
            :to="config.public.grafanaUrl as string"
            target="_blank"
            class="text-primary"
          >Grafana 대시보드</ULink>
        </p>
      </div>
      <UButton
        icon="i-lucide-refresh-cw"
        color="neutral"
        variant="outline"
        label="새로 보기"
        :loading="loadState === 'pending'"
        @click="() => refresh()"
      />
    </div>

    <UAlert
      v-if="loadError"
      color="error"
      variant="subtle"
      :title="apiErrorMessage(loadError)"
    />

    <template v-if="status">
      <div class="grid gap-4 md:grid-cols-3">
        <!-- 환율 -->
        <UCard>
          <template #header>
            <div class="flex items-center justify-between gap-2">
              <span class="font-semibold">환율</span>
              <UBadge
                v-if="status.rates.available"
                :color="status.rates.stale ? 'warning' : 'success'"
                variant="subtle"
                :label="status.rates.stale ? '오래됨 (4일 초과)' : '정상'"
              />
              <UBadge
                v-else
                color="error"
                variant="subtle"
                label="없음"
              />
            </div>
          </template>
          <div
            v-if="status.rates.available"
            class="flex flex-col gap-1"
          >
            <p
              v-for="(r, code) in status.rates.rates"
              :key="code"
              class="text-lg font-semibold"
            >
              {{ krw(String(code), r.krw_per_unit) }}
            </p>
            <p class="text-sm text-muted">
              기준일 {{ status.rates.base_date }} · 받은 시각 {{ kstDateTime(status.rates.fetched_at) }}
            </p>
          </div>
          <p
            v-else
            class="text-sm text-muted"
          >
            아직 받은 환율이 없습니다. 아래 "지금 수집"을 눌러 보세요.
          </p>
          <template #footer>
            <UButton
              icon="i-lucide-download"
              label="지금 수집"
              :loading="collecting"
              @click="collect"
            />
          </template>
        </UCard>

        <!-- 근처 지점 검색 -->
        <UCard>
          <template #header>
            <div class="flex items-center justify-between gap-2">
              <span class="font-semibold">근처 지점 검색 (Google Places)</span>
              <UBadge
                :color="status.places.enabled ? 'success' : 'neutral'"
                variant="subtle"
                :label="status.places.enabled ? '켜짐' : '꺼짐 (키 없음)'"
              />
            </div>
          </template>
          <p class="text-lg font-semibold">
            오늘 {{ status.places.calls_today }} / {{ status.places.daily_limit }}회
          </p>
          <UProgress
            :model-value="placesRatio"
            :color="placesColor"
            class="mt-2"
          />
          <p class="mt-2 text-sm text-muted">
            과금 호출 수 (한국 시간 0시에 초기화). 상한에 닿으면 그날은 검색만 꺼지고 앱의 나머지 기능은 그대로입니다.
          </p>
        </UCard>

        <!-- 서버 -->
        <UCard>
          <template #header>
            <span class="font-semibold">서버</span>
          </template>
          <dl class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1 text-sm [&_dd]:break-all">
            <dt class="text-muted whitespace-nowrap">
              버전
            </dt>
            <dd>{{ status.server.version }} ({{ status.server.commit }})</dd>
            <dt class="text-muted whitespace-nowrap">
              시작
            </dt>
            <dd>{{ kstDateTime(status.server.started_at) }} ({{ ago(status.server.started_at) }})</dd>
            <dt class="text-muted whitespace-nowrap">
              저장소
            </dt>
            <dd>{{ status.server.store === 'memory' ? '메모리 (재시작하면 환율을 다시 받음)' : status.server.store }}</dd>
            <dt class="text-muted whitespace-nowrap">
              자동 수집
            </dt>
            <dd>{{ status.collector.interval_minutes ? `${status.collector.interval_minutes}분마다` : '꺼짐' }}</dd>
          </dl>
        </UCard>
      </div>

      <!-- 수집 기록 -->
      <UCard>
        <template #header>
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span class="font-semibold">최근 환율 수집 (서버 시작 뒤, 최신순 20건)</span>
            <span class="text-sm text-muted">마지막 정상 실행 {{ lastSuccess ? ago(lastSuccess.at) : '-' }}</span>
          </div>
        </template>
        <p
          v-if="!status.collector.runs.length"
          class="text-sm text-muted"
        >
          서버가 시작된 뒤 아직 수집 기록이 없습니다.
        </p>
        <ul
          v-else
          class="divide-y divide-default"
        >
          <li
            v-for="r in status.collector.runs"
            :key="r.at + r.message"
            class="flex flex-wrap items-center gap-3 py-2 text-sm"
          >
            <span class="w-36 text-muted">{{ kstDateTime(r.at) }}</span>
            <UBadge
              :color="runColor(r.status)"
              variant="subtle"
              :label="runStatusLabel(r.status)"
            />
            <span class="break-all">{{ r.message }}</span>
          </li>
        </ul>
      </UCard>

      <div class="grid gap-4 md:grid-cols-2">
        <!-- 면세 제도 -->
        <UCard>
          <template #header>
            <div class="flex items-center justify-between gap-2">
              <span class="font-semibold">면세 제도 값 (앱이 받는 값)</span>
              <span class="text-sm text-muted">버전 {{ status.rules.version }}</span>
            </div>
          </template>
          <dl class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1 text-sm [&_dd]:break-all">
            <dt class="text-muted whitespace-nowrap">
              시행일
            </dt>
            <dd>{{ status.rules.effective_from }}</dd>
            <dt class="text-muted whitespace-nowrap">
              최소 구매액
            </dt>
            <dd>{{ status.rules.min_purchase_excl_tax_yen.toLocaleString('ko-KR') }}엔 (세금 제외, 같은 매장·같은 날)</dd>
            <dt class="text-muted whitespace-nowrap">
              세관 확인 기한
            </dt>
            <dd>구매일부터 {{ status.rules.customs_deadline_days }}일</dd>
            <dt class="text-muted whitespace-nowrap">
              소비세율
            </dt>
            <dd>{{ status.rules.standard_tax_rate_pct }}% (식품 {{ status.rules.reduced_tax_rate_pct }}%)</dd>
            <dt class="text-muted whitespace-nowrap">
              한국 면세 한도
            </dt>
            <dd>{{ status.rules.korea_duty_free_usd }}달러</dd>
            <dt class="text-muted whitespace-nowrap">
              앱 공지
            </dt>
            <dd>{{ status.rules.notice || '없음' }}</dd>
          </dl>
          <template #footer>
            <p class="text-xs text-muted">
              값은 서버 코드(server/internal/rules)에 있어 바꾸려면 서버 배포가 필요합니다. 출처:
              <template
                v-for="(s, i) in status.rules.sources"
                :key="s.url"
              >
                <ULink
                  :to="s.url"
                  target="_blank"
                  class="text-primary"
                >{{ s.title }}</ULink><span v-if="i < status.rules.sources.length - 1"> · </span>
              </template>
            </p>
          </template>
        </UCard>

        <!-- 매장 목록 -->
        <UCard>
          <template #header>
            <span class="font-semibold">면세 매장 목록</span>
          </template>
          <p class="text-lg font-semibold">
            {{ status.stores.count }}개 체인
          </p>
          <p class="text-sm text-muted">
            버전 {{ status.stores.version }}<span v-if="status.stores.note"> · {{ status.stores.note }}</span>
          </p>
          <p class="mt-2 text-xs text-muted">
            서버 코드(server/internal/stores/stores.json)에 있어 바꾸려면 서버 배포가 필요합니다.
          </p>
        </UCard>
      </div>
    </template>
  </UContainer>
</template>

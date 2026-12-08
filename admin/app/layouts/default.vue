<script setup lang="ts">
const { user, logout } = useAuth()
const config = useRuntimeConfig()
const route = useRoute()

const nav = computed(() => [
  { label: '상태', icon: 'i-lucide-gauge', to: '/', active: route.path === '/' },
  { label: '모니터링 (Grafana)', icon: 'i-lucide-activity', to: config.public.grafanaUrl as string, target: '_blank' }
])
</script>

<template>
  <div class="min-h-screen">
    <UHeader
      v-if="user"
      mode="slideover"
      :menu="{ side: 'left', title: '메뉴' }"
    >
      <template #left>
        <NuxtLink
          to="/"
          class="flex items-center gap-2 font-bold"
        >
          <img
            src="/favicon.png"
            alt=""
            class="size-7 rounded-md"
          >
          돌려받엔 관리자
        </NuxtLink>
      </template>
      <UNavigationMenu
        :items="nav"
        class="hidden lg:flex"
      />
      <template #right>
        <span class="hidden text-sm text-muted lg:inline">{{ user.email }}</span>
        <UButton
          color="neutral"
          variant="ghost"
          icon="i-lucide-log-out"
          label="로그아웃"
          class="hidden lg:inline-flex"
          @click="logout"
        />
      </template>
      <!-- 휴대폰·태블릿(lg 미만): 오른쪽 위 메뉴 버튼으로 여는 메뉴 -->
      <template #body>
        <UNavigationMenu
          :items="nav"
          orientation="vertical"
          class="-mx-2.5"
        />
        <div class="mt-4 border-t border-default pt-4">
          <div class="mb-2 truncate text-xs text-muted">
            {{ user.email }}
          </div>
          <UButton
            block
            color="neutral"
            variant="outline"
            icon="i-lucide-log-out"
            label="로그아웃"
            @click="logout"
          />
        </div>
      </template>
    </UHeader>
    <UMain>
      <slot />
    </UMain>
  </div>
</template>

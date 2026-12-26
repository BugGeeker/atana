<template>
  <header class="header">
    <button
      class="menu-btn"
      type="button"
      aria-controls="side-panel"
      :aria-expanded="ui.sidebarOpen"
      aria-label="打开导航"
      title="打开导航"
      @click="ui.sidebarOpen = !ui.sidebarOpen"
    >
      <Icon name="list" :size="18" />
    </button>

    <h1 class="brand">
      <RouterLink class="home" to="/dashboard" title="Atana 首页">
        <span class="mark">ATANA</span>
        <span class="name">影片管理</span>
      </RouterLink>
    </h1>

    <div class="search-wrap">
      <Icon class="search-icon" name="search" :size="16" />
      <input
        ref="searchInput"
        v-model="search"
        class="search"
        type="search"
        placeholder="搜索片名、原始片名或影片代码…"
        aria-label="搜索影片"
        @keydown.enter="goSearch"
      />
      <kbd class="kbd" title="按 / 快速聚焦搜索">/</kbd>
    </div>

    <div class="account">
      <div class="who" :title="auth.user?.username">
        <span class="avatar" aria-hidden="true">{{ initial }}</span>
        <span class="text">
          <b>{{ auth.user?.display_name || auth.user?.username }}</b>
          <small>{{ auth.isAdmin ? '管理员' : '普通用户' }}</small>
        </span>
      </div>
      <button class="logout" type="button" title="退出登录" aria-label="退出登录" @click="logout">
        <Icon name="logout" :size="16" />
      </button>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import Icon from './Icon.vue'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'

const auth = useAuthStore()
const ui = useUiStore()
const route = useRoute()
const router = useRouter()
const searchInput = ref<HTMLInputElement | null>(null)
const search = ref('')

const initial = computed(() =>
  (auth.user?.display_name || auth.user?.username || 'A').slice(0, 1).toUpperCase(),
)

watch(
  () => route.query.query,
  (value) => {
    if (typeof value === 'string' && route.path === '/movies') search.value = value
  },
  { immediate: true },
)

function goSearch() {
  const query = search.value.trim()
  router.push({ path: '/movies', query: query ? { query } : {} })
}

function logout() {
  auth.logout()
  ui.pushToast('已退出登录')
  router.push('/login')
}

function onGlobalKeydown(event: KeyboardEvent) {
  const target = event.target as HTMLElement | null
  const typing = target && ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName)
  if (event.key === '/' && !typing) {
    event.preventDefault()
    searchInput.value?.focus()
  }
}

onMounted(() => document.addEventListener('keydown', onGlobalKeydown))
onBeforeUnmount(() => document.removeEventListener('keydown', onGlobalKeydown))
</script>

<style scoped lang="scss">
.header {
  position: sticky;
  z-index: 10;
  top: 0;
  display: flex;
  height: var(--header-h);
  align-items: center;
  gap: 12px;
  padding: 0 20px 0 0;
  border-bottom: 1px solid var(--line);
  background: rgba(15, 16, 19, 0.86);
  backdrop-filter: blur(12px);
}

.header .brand {
  display: flex;
  width: var(--side-w);
  flex: 0 0 auto;
  align-items: center;
  align-self: stretch;
  justify-content: center;
  gap: 8px;
  margin: 0 8px 0 0;
  border-right: 1px solid var(--line);
  background: var(--panel);
  font-size: var(--text-xl);
  font-weight: 700;
  letter-spacing: 0.04em;
  white-space: nowrap;
}

.header .home {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin: 0 -10px;
  padding: 6px 10px;
  border-radius: 10px;
  transition: background-color 0.15s;

  &:hover {
    background: var(--control);
  }
}

.header .mark {
  padding: 3px 7px 2px;
  border-radius: 7px;
  background: linear-gradient(135deg, rgb(255, 92, 122), rgb(255, 143, 107));
  color: #fff;
  font-size: var(--text-sm);
  font-weight: 800;
  letter-spacing: 0.08em;
}

.header .search-wrap {
  position: relative;
  display: flex;
  max-width: 520px;
  min-width: 140px;
  flex: 1 1 0%;
  align-items: center;
}

.header .search-icon {
  position: absolute;
  left: 14px;
  color: var(--muted);
  pointer-events: none;
}

.header .search {
  width: 100%;
  height: 38px;
  padding: 0 44px 0 38px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: var(--panel);
  color: var(--text);
  font-size: var(--text-base);
  text-overflow: ellipsis;
  outline: none;
  transition: border-color 0.15s;

  &:focus {
    border-color: var(--accent);
  }

  &::-webkit-search-cancel-button {
    display: none;
  }
}

.header .kbd {
  position: absolute;
  right: 12px;
  display: grid;
  min-width: 20px;
  height: 20px;
  place-items: center;
  padding: 0 5px;
  border: 1px solid var(--line-strong);
  border-radius: 5px;
  color: var(--muted);
  font: 600 var(--text-2xs) / 1 var(--font-mono);
  pointer-events: none;
}

.header .account {
  display: flex;
  margin-left: auto;
  flex: 0 0 auto;
  align-items: center;
  gap: 8px;
}

.header .who {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 4px 12px 4px 5px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: var(--panel);
}

.header .avatar {
  display: grid;
  width: 28px;
  height: 28px;
  place-items: center;
  border-radius: 50%;
  background: var(--accent-soft);
  color: var(--accent);
  font-size: var(--text-xs);
  font-weight: 700;
}

.header .who .text {
  display: grid;
  line-height: 1.25;

  b {
    font-size: var(--text-sm);
    font-weight: 600;
  }

  small {
    color: var(--muted);
    font-size: var(--text-2xs);
  }
}

.header .logout {
  display: grid;
  width: 38px;
  height: 38px;
  place-items: center;
  padding: 0;
  border: 1px solid var(--line);
  border-radius: 50%;
  background: var(--panel);
  color: var(--muted);
  cursor: pointer;
  transition:
    border-color 0.15s,
    color 0.15s,
    scale 0.1s ease-out;

  &:hover {
    border-color: rgba(255, 123, 123, 0.5);
    color: var(--danger);
  }

  &:active {
    scale: 0.95;
  }
}

.header .menu-btn {
  display: none;
  height: 38px;
  padding: 0 14px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: var(--panel);
  cursor: pointer;
}

@media (width <= 1180px) {
  .header .who .text {
    display: none;
  }

  .header .who {
    padding: 4px;
  }
}

@media (hover: none), (width <= 1024px) {
  .header .kbd {
    display: none;
  }

  .header .search {
    padding-right: 14px;
  }
}

@media (width <= 760px) {
  .header {
    flex-wrap: wrap;
    gap: 8px 6px;
    height: auto;
    padding: 8px 12px 10px;
  }

  .header .menu-btn {
    display: grid;
    width: 44px;
    height: 44px;
    place-items: center;
    padding: 0;
  }

  .header .brand {
    width: auto;
    height: 44px;
    margin: 0;
    border: 0;
    background: transparent;
    font-size: var(--text-lg);
  }

  .header .brand .name {
    display: none;
  }

  .header .account {
    margin-left: auto;
  }

  .header .logout {
    width: 44px;
    height: 44px;
  }

  .header .search-wrap {
    order: 1;
    max-width: none;
    flex: 1 1 100%;
  }

  .header .search {
    height: 44px;
    padding-left: 36px;
    font-size: var(--text-base);
  }
}
</style>

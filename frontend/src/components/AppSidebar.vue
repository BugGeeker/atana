<template>
  <div
    class="scrim"
    :class="{ open: ui.sidebarOpen }"
    aria-hidden="true"
    @click="ui.sidebarOpen = false"
  />

  <aside id="side-panel" class="side" :class="{ open: ui.sidebarOpen }">
    <div class="sheet-head">
      <b>导航</b>
      <button class="close" type="button" aria-label="关闭" @click="ui.sidebarOpen = false">
        <Icon name="close" :size="18" />
      </button>
    </div>

    <nav class="nav" aria-label="主导航">
      <RouterLink
        v-for="item in primaryItems"
        :key="item.to"
        class="nav-item"
        :class="{ on: isActive(item.to) }"
        :to="item.to"
        active-class="on"
        @click="ui.sidebarOpen = false"
      >
        <span class="mark" aria-hidden="true">
          <Icon :name="item.icon" :size="17" :filled="item.icon === 'heart' && isActive(item.to)" />
        </span>
        <span class="label">{{ item.label }}</span>
        <span v-if="item.count !== undefined" class="count">{{ item.count }}</span>
      </RouterLink>

      <div class="nav-heading-row">
        <div class="nav-heading">媒体库</div>
        <GkButton
          v-if="auth.isAdmin"
          type="button"
          shape="circle"
          class="library-add"
          aria-label="添加媒体库"
          title="添加媒体库"
          @click="libraryDialogOpen = true"
        >
          <Icon name="plus" :size="15" />
        </GkButton>
      </div>
      <RouterLink
        v-for="library in libraries"
        :key="library.id"
        class="nav-item library-item"
        :class="{
          on: route.path === '/library' && route.query.library_id === String(library.id),
        }"
        :to="{ path: '/library', query: { library_id: library.id } }"
        @click="ui.sidebarOpen = false"
      >
        <span class="mark" aria-hidden="true">
          <Icon :name="library.media_type === 'tv' ? 'tv' : 'movie'" :size="17" />
        </span>
        <span class="label">{{ library.name }}</span>
        <span class="count">{{ libraryCounts.get(library.id) ?? '—' }}</span>
      </RouterLink>
      <div class="nav-heading-row">
        <div class="nav-heading">分类</div>
      </div>
      <RouterLink
        v-for="item in summaryItems"
        :key="item.label"
        class="nav-item library-item"
        :class="{ on: isSummaryActive(item) }"
        :to="item.to"
        @click="ui.sidebarOpen = false"
      >
        <span class="mark" aria-hidden="true">
          <Icon :name="item.icon" :size="17" />
        </span>
        <span class="label">{{ item.label }}</span>
        <span class="count">{{ item.count ?? '—' }}</span>
      </RouterLink>
      <div v-if="adminItems.length" class="nav-divider" />
      <RouterLink
        v-for="item in adminItems"
        :key="item.to"
        class="nav-item secondary-item"
        :class="{ on: isActive(item.to) }"
        :to="item.to"
        @click="ui.sidebarOpen = false"
      >
        <span class="mark" aria-hidden="true"><Icon :name="item.icon" :size="16" /></span>
        <span class="label">{{ item.label }}</span>
      </RouterLink>
    </nav>

    <LibraryDialog
      :open="libraryDialogOpen"
      @close="libraryDialogOpen = false"
      @saved="refreshLibraries"
    />

    <div class="side-foot">
      <div class="foot-title">系统状态</div>
      <div v-if="health" class="status-list">
        <span class="status-item">
          <i class="dot ok" />
          数据库 · {{ health.db }}
        </span>
        <span class="status-item">
          <i class="dot ok" />
          缓存 · {{ health.cache }}
        </span>
        <span class="status-item">
          <i class="dot ok" />
          队列 · {{ health.queue }}
        </span>
      </div>
      <div v-else class="status-list">
        <span class="status-item">
          <i class="dot" />
          正在连接服务…
        </span>
      </div>
      <small class="version">Atana v1.0</small>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import GkButton from './geek-ui/GkButton.vue'
import Icon from './Icon.vue'
import LibraryDialog from './LibraryDialog.vue'
import { collectionsApi, librariesApi, systemApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Health, Library, MediaStatsSummary } from '../types'

const auth = useAuthStore()
const ui = useUiStore()
const route = useRoute()
const health = ref<Health | null>(null)
const libraries = ref<Library[]>([])
const summary = ref<MediaStatsSummary | null>(null)
const collectionCount = ref<number | null>(null)
const libraryDialogOpen = ref(false)

// 详情页等子路由也保持对应主菜单高亮。
function isActive(target: string) {
  if (target === '/favorites') return route.path === '/favorites'
  if (target === '/movies' && route.path === '/favorites') return false
  return route.path === target || route.path.startsWith(`${target}/`)
}

const primaryItems = computed(() => [
  { to: '/dashboard', label: '首页', icon: 'home' },
  { to: '/favorites', label: '收藏', icon: 'heart', count: summary.value?.favorites ?? '—' },
  {
    to: '/collections',
    label: '合集',
    icon: 'collection',
    count: collectionCount.value ?? '—',
  },
])

const summaryItems = computed(() => [
  {
    label: '全部',
    to: { path: '/movies', query: { media_type: 'all' } },
    icon: 'grid',
    count: summary.value?.all,
  },
  {
    label: '电影',
    to: { path: '/movies', query: { media_type: 'movie' } },
    icon: 'movie',
    count: summary.value?.movies,
  },
  { label: '电视剧', to: { path: '/series' }, icon: 'tv', count: summary.value?.tv },
  {
    label: '其他',
    to: { path: '/movies', query: { media_type: 'other' } },
    icon: 'folder',
    count: summary.value?.other,
  },
])

function isSummaryActive(item: (typeof summaryItems.value)[number]) {
  if (item.to.path === '/series') {
    return (
      !route.query.library_id && (route.path === '/series' || route.path.startsWith('/series/'))
    )
  }
  if (route.path !== item.to.path) return false
  return route.query.media_type === item.to.query?.media_type
}
const libraryCounts = computed(
  () => new Map((summary.value?.libraries ?? []).map((item) => [item.id, item.count])),
)

const adminItems = computed(() =>
  auth.isAdmin
    ? [
        { to: '/storages', label: '存储位置', icon: 'folderBox' },
        { to: '/scrape-sources', label: '刮削源', icon: 'sparkles' },
        { to: '/subtitle-sources', label: '字幕源', icon: 'subtitles' },
        { to: '/translate', label: '翻译服务', icon: 'translate' },
        { to: '/users', label: '用户管理', icon: 'user' },
      ]
    : [],
)

async function refreshLibraries() {
  try {
    const result = await librariesApi.list()
    libraries.value = result.items
  } catch {
    // 创建成功后的导航列表刷新失败不影响已完成操作。
  }
}

onMounted(async () => {
  const [healthResult, libraryResult, summaryResult, collectionsResult] = await Promise.allSettled([
    systemApi.health(),
    librariesApi.list(),
    systemApi.statsSummary(),
    collectionsApi.list(),
  ])
  if (healthResult.status === 'fulfilled') health.value = healthResult.value
  if (libraryResult.status === 'fulfilled') libraries.value = libraryResult.value.items
  if (summaryResult.status === 'fulfilled') summary.value = summaryResult.value
  if (collectionsResult.status === 'fulfilled')
    collectionCount.value = collectionsResult.value.total
})
</script>

<style scoped lang="scss">
.side {
  position: sticky;
  top: var(--header-h);
  display: flex;
  height: calc(100vh - var(--header-h));
  flex-direction: column;
  border-right: 1px solid var(--line);
  background: var(--panel);
}

.side .sheet-head,
.scrim {
  display: none;
}

.side .nav {
  display: flex;
  flex: 1 1 0%;
  flex-direction: column;
  gap: 2px;
  padding: 12px 12px 16px;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
}

.media-summary {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px;
  margin: 8px 4px 4px;
}
.summary-item {
  display: flex;
  min-width: 0;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 7px 9px;
  border: 1px solid var(--line);
  border-radius: 8px;
  color: var(--muted);
  font-size: var(--text-2xs);
  b {
    color: var(--text);
    font-variant-numeric: tabular-nums;
    font-weight: 600;
  }
}

.nav-heading-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 20px 8px 4px 12px;
}

.nav-heading {
  color: var(--muted);
  font-size: var(--text-xs);
  font-weight: 500;
}

.library-add {
  width: 28px;
  min-height: 28px;
  height: 28px;
  flex: 0 0 28px;
  padding: 0;
  color: var(--muted);

  &:hover {
    color: var(--accent);
  }
}

.nav-divider {
  height: 1px;
  flex: 0 0 auto;
  margin: 12px 8px;
  background: var(--line);
}

.side .nav-item {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 10px;
  min-height: 40px;
  padding: 4px 12px 4px 10px;
  border-radius: 9px;
  color: var(--text);
  font-size: var(--text-sm);
  transition:
    background-color 0.12s,
    color 0.12s;

  &:hover {
    background: var(--control);
  }

  &:focus-visible {
    outline-offset: -2px;
  }
}

.side .nav-item .mark {
  display: inline-grid;
  width: 18px;
  height: 24px;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 0;
  background: transparent;
  color: var(--muted);
  transition:
    background-color 0.12s,
    color 0.12s;
}

.side .nav-item .label {
  flex: 1 1 0%;
  font-weight: 500;
}

.count {
  min-width: 2ch;
  color: inherit;
  font-size: var(--text-xs);
  font-variant-numeric: tabular-nums;
  text-align: right;
}

.secondary-item {
  min-height: 36px !important;
  color: var(--muted) !important;
  font-size: var(--text-xs) !important;
}

.side .nav-item .chev {
  color: var(--muted);
  opacity: 0;
  transition: opacity 0.12s;
}

.side .nav-item:hover .chev {
  opacity: 0.6;
}

.side .nav-item.on {
  background: var(--accent-soft);
  color: var(--accent);
  font-weight: 600;

  .mark {
    background: transparent;
    color: var(--accent);
  }

  .chev {
    opacity: 1;
    color: var(--accent);
  }
}

.side-foot {
  display: grid;
  gap: 8px;
  padding: 14px 16px 18px;
  border-top: 1px solid var(--line);
}

.foot-title {
  color: var(--muted);
  font-size: var(--text-2xs);
  font-weight: 600;
  letter-spacing: 0.05em;
}

.status-list {
  display: grid;
  gap: 6px;
  color: var(--muted);
  font-size: var(--text-xs);
}

.status-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: rgb(74, 77, 89);
  flex: 0 0 auto;

  &.ok {
    background: var(--success);
    box-shadow: 0 0 0 3px var(--success-soft);
  }
}

.version {
  margin-top: 4px;
  color: rgb(90, 93, 104);
  font-size: var(--text-2xs);
  letter-spacing: 0.04em;
}

@media (width <= 760px) {
  .side {
    position: fixed;
    z-index: 41;
    inset: 0 auto 0 0;
    width: min(84vw, 320px);
    height: 100vh;
    height: 100dvh;
    padding-bottom: env(safe-area-inset-bottom);
    border: 0;
    border-radius: 0 16px 16px 0;
    visibility: hidden;
    transform: translateX(-100%);
    transition:
      transform 0.28s cubic-bezier(0.2, 0.8, 0.2, 1),
      visibility 0.28s;
    box-shadow: 12px 0 40px rgba(0, 0, 0, 0.5);
  }

  .side.open {
    visibility: visible;
    transform: translateX(0);
    transition: transform 0.28s cubic-bezier(0.2, 0.8, 0.2, 1);
  }

  .scrim {
    position: fixed;
    z-index: 40;
    inset: 0;
    display: block;
    background: rgba(0, 0, 0, 0.55);
    opacity: 0;
    pointer-events: none;
    transition: opacity 0.2s;
  }

  .scrim.open {
    opacity: 1;
    pointer-events: auto;
  }

  .side .sheet-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 8px 8px 0 18px;

    b {
      font-size: var(--text-lg);
    }
  }

  .side .close {
    display: grid;
    width: 44px;
    height: 44px;
    place-items: center;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: transparent;
    cursor: pointer;

    &:hover {
      background: var(--control);
    }
  }

  .side .nav-item {
    min-height: 46px;
  }

  .side-foot {
    padding-bottom: 22px;
  }
}
</style>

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
        v-for="item in items"
        :key="item.to"
        class="nav-item"
        :class="{ on: isActive(item.to) }"
        :to="item.to"
        active-class="on"
        @click="ui.sidebarOpen = false"
      >
        <span class="mark" aria-hidden="true">
          <Icon :name="item.icon" :size="16" />
        </span>
        <span class="label">{{ item.label }}</span>
        <Icon class="chev" name="chevronRight" :size="13" />
      </RouterLink>
    </nav>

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
import Icon from './Icon.vue'
import { systemApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Health } from '../types'

const auth = useAuthStore()
const ui = useUiStore()
const route = useRoute()
const health = ref<Health | null>(null)

// 详情页等子路由也保持对应主菜单高亮。
function isActive(target: string) {
  return route.path === target || route.path.startsWith(`${target}/`)
}

const items = computed(() => {
  const base = [
    { to: '/dashboard', label: '概览', icon: 'dashboard' },
    { to: '/movies', label: '影片', icon: 'film' },
    { to: '/series', label: '剧集', icon: 'monitor' },
    { to: '/collections', label: '合集', icon: 'collection' },
    { to: '/actors', label: '演员', icon: 'users' },
    { to: '/categories', label: '分类', icon: 'tag' },
    { to: '/libraries', label: '媒体库', icon: 'layers' },
  ]
  if (!auth.isAdmin) return base
  return [
    ...base,
    { to: '/storages', label: '存储位置', icon: 'drive' },
    { to: '/scrape-sources', label: '刮削源', icon: 'sparkles' },
    { to: '/subtitle-sources', label: '字幕源', icon: 'subtitles' },
    { to: '/translate', label: '翻译服务', icon: 'translate' },
    { to: '/users', label: '用户管理', icon: 'user' },
  ]
})

onMounted(async () => {
  try {
    health.value = await systemApi.health()
  } catch {
    health.value = null
  }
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
  padding: 12px 8px 16px;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
}

.side .nav-item {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 11px;
  min-height: 42px;
  padding: 4px 10px 4px 6px;
  border-radius: 10px;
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
  width: 32px;
  height: 32px;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 9px;
  background: var(--chip);
  color: var(--muted);
  transition:
    background-color 0.12s,
    color 0.12s;
}

.side .nav-item .label {
  flex: 1 1 0%;
  font-weight: 500;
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
    background: var(--accent);
    color: var(--on-accent);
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

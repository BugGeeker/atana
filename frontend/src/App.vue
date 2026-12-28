<template>
  <div class="atana-app">
    <IconSprite />
    <RouterView v-if="blank" />
    <template v-else>
      <AppHeader />
      <div class="atana-layout">
        <AppSidebar />
        <main
          class="atana-main"
          :class="{ 'atana-main-detail': isDetailPage, 'atana-main-wide': isMovies }"
        >
          <RouterView />
        </main>
      </div>
    </template>
    <div
      ref="toastPopover"
      class="toast-popover"
      :class="{ show: Boolean(ui.toast) }"
      role="status"
      aria-live="polite"
    >
      <span class="toast-dot" aria-hidden="true" />
      <span>{{ ui.toast }}</span>
    </div>
    <ConfirmDialog />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterView, useRoute } from 'vue-router'
import AppHeader from './components/AppHeader.vue'
import AppSidebar from './components/AppSidebar.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
import IconSprite from './components/IconSprite.vue'
import { useUiStore } from './stores/ui'

const route = useRoute()
const ui = useUiStore()
const toastPopover = ref<HTMLElement | null>(null)

const blank = computed(() => route.meta.blank === true)
const isDetailPage = computed(
  () =>
    route.name === 'movie-detail' ||
    route.name === 'episode-detail' ||
    route.name === 'collection-detail' ||
    route.name === 'series-detail',
)
const isMovies = computed(() => route.name === 'movies')

watch(
  () => ui.toast,
  (message) => {
    const element = toastPopover.value
    if (!element) return
    if (message) {
      try {
        if (!element.matches(':popover-open')) element.showPopover?.()
      } catch {
        // 不支持 Popover API 的浏览器回退到 class 显隐
      }
      element.classList.add('show')
    } else {
      element.classList.remove('show')
      try {
        if (element.matches(':popover-open')) element.hidePopover?.()
      } catch {
        // 忽略
      }
    }
  },
)

watch(
  () => route.fullPath,
  () => {
    ui.sidebarOpen = false
  },
)
</script>

<style lang="scss">
.atana-layout {
  display: grid;
  grid-template-columns: var(--side-w) minmax(0, 1fr);
  align-items: start;
  min-height: calc(100vh - var(--header-h));
}

.atana-main {
  width: 100%;
  max-width: 1680px;
  min-width: 0;
  margin: 0 auto;
  padding: 20px 22px 48px;
}

.atana-main.atana-main-detail {
  max-width: none;
  margin: 0;
  padding: 0;
}

.atana-main.atana-main-wide {
  max-width: none;
}

.atana-app > .toast-popover {
  position: fixed;
  z-index: 100;
  top: calc(var(--header-h) + 12px);
  left: 50%;
  display: flex;
  max-width: min(560px, calc(100vw - 32px));
  align-items: center;
  gap: 8px;
  margin: 0;
  padding: 9px 16px;
  border: 1px solid var(--line-strong);
  border-radius: 999px;
  background: var(--float);
  color: var(--text);
  font-size: var(--text-sm);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  box-shadow: 0 10px 34px rgba(0, 0, 0, 0.45);
  opacity: 0;
  pointer-events: none;
  translate: -50% -8px;
  transition:
    opacity 0.18s,
    translate 0.22s cubic-bezier(0.2, 0.8, 0.2, 1);

  &::backdrop {
    background: transparent;
  }

  &.show {
    opacity: 1;
    translate: -50% 0;
  }
}

.toast-dot {
  width: 8px;
  height: 8px;
  flex: 0 0 auto;
  border-radius: 50%;
  background: var(--accent);
}

@media (width <= 760px) {
  .atana-layout {
    grid-template-columns: minmax(0, 1fr);
    min-height: calc(100vh - 112px);
  }

  .atana-main {
    padding: 14px 12px 40px;
  }

  .atana-main.atana-main-detail {
    padding: 0;
  }

  .atana-app > .toast-popover {
    top: 108px;
  }
}
</style>

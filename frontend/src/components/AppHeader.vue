<template>
  <header class="header" :class="{ 'on-detail': showBack, 'is-scrolled': scrolled }">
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

    <button
      v-if="showBack"
      type="button"
      class="header-back"
      title="返回"
      aria-label="返回"
      @click="goBack"
    >
      <Icon name="chevronLeft" :size="16" />
      <span>返回</span>
    </button>

    <div class="header-right">
      <div ref="searchWrap" class="search-wrap" :class="{ open: searchOpen }">
        <button
          v-if="!searchOpen"
          type="button"
          class="icon-btn"
          aria-label="搜索影片"
          title="搜索影片（/ 或 Ctrl+K）"
          @click="openSearch"
        >
          <Icon name="search" :size="17" />
        </button>
        <div v-else class="search-box">
          <Icon class="search-icon" name="search" :size="16" />
          <input
            ref="searchInput"
            v-model="search"
            class="search"
            type="search"
            placeholder="搜索片名、原始片名或番号…"
            aria-label="搜索影片"
            @keydown.enter="goSearch"
            @keydown.esc="onSearchEsc"
            @blur="onSearchBlur"
          />
          <kbd class="kbd" title="按 / 或 Ctrl+K 聚焦搜索">/</kbd>
        </div>
      </div>

      <span
        class="task-btn-wrap"
        :class="{ busy: taskBusy }"
        :style="{ '--task-progress': String(taskProgress) }"
      >
        <button
          type="button"
          class="icon-btn"
          :class="{ on: taskOpen }"
          title="查看后台任务"
          aria-label="后台任务"
          @click="openTasks"
        >
          <Icon name="history" :size="17" />
        </button>
      </span>

      <div ref="userWrap" class="user-wrap">
        <button
          type="button"
          class="icon-btn"
          :class="{ on: userMenuOpen }"
          aria-label="用户菜单"
          aria-haspopup="menu"
          :aria-expanded="userMenuOpen"
          title="账户"
          @click="toggleUserMenu"
        >
          <Icon name="user" :size="17" />
        </button>
        <div v-if="userMenuOpen" class="user-menu" role="menu" @click.stop>
          <div class="user-meta">
            <span class="avatar" aria-hidden="true">{{ initial }}</span>
            <div class="user-meta-text">
              <b>{{ auth.user?.display_name || auth.user?.username }}</b>
              <small>{{ auth.isAdmin ? '管理员' : '普通用户' }} · {{ auth.user?.username }}</small>
            </div>
          </div>
          <div class="menu-sep" aria-hidden="true" />
          <button type="button" class="menu-item" role="menuitem" @click="openChangePassword">
            <Icon name="shield" :size="15" />
            修改密码
          </button>
          <button type="button" class="menu-item danger" role="menuitem" @click="logout">
            <Icon name="logout" :size="15" />
            退出登录
          </button>
        </div>
      </div>
    </div>

    <ChangePasswordDialog :open="passwordOpen" @close="passwordOpen = false" />

    <ModalDialog :open="taskOpen" title="后台任务" dialog-class="wide" @close="closeTasks">
      <div v-if="!taskItems.length" class="task-empty">暂无后台任务</div>
      <ul v-else class="task-list">
        <li
          v-for="entry in taskEntries"
          :key="entry.key"
          class="task-item"
          :class="[entry.status, { grouped: entry.grouped, expanded: isExpanded(entry.key) }]"
        >
          <button
            v-if="entry.grouped"
            type="button"
            class="task-row task-toggle"
            :aria-expanded="isExpanded(entry.key)"
            @click="toggleGroup(entry.key)"
          >
            <span class="task-dot" aria-hidden="true" />
            <span class="task-main">
              <b>{{ entry.title }}</b>
              <small v-if="entry.failed">{{ entry.failed }} 个单集失败</small>
            </span>
            <span class="task-status">{{ taskStatusLabel(entry.status) }}</span>
            <span class="task-time">{{ formatDateTime(entry.startedAt) }}</span>
            <Icon class="task-chevron" name="chevronDown" :size="13" />
          </button>
          <div v-else class="task-row">
            <span class="task-dot" aria-hidden="true" />
            <div class="task-main">
              <b>{{ entry.title }}</b>
              <small v-if="entry.message">{{ entry.message }}</small>
            </div>
            <span class="task-status">{{ taskStatusLabel(entry.status) }}</span>
            <span class="task-time">{{ formatDateTime(entry.startedAt) }}</span>
          </div>

          <ul v-if="entry.grouped && isExpanded(entry.key)" class="task-sub-list">
            <li
              v-for="task in entry.children"
              :key="task.id"
              class="task-sub-item"
              :class="task.status"
            >
              <span class="task-dot" aria-hidden="true" />
              <div class="task-main">
                <b>{{ task.subtitle || task.title }}</b>
                <small v-if="task.message">{{ task.message }}</small>
              </div>
              <span class="task-status">{{ taskStatusLabel(task.status) }}</span>
              <span class="task-time">{{ formatDateTime(task.started_at) }}</span>
            </li>
          </ul>
        </li>
      </ul>
      <template #footer>
        <button type="button" class="replica-btn" :disabled="taskLoading" @click="loadTasks">
          <Icon name="refresh" :size="13" />
          刷新
        </button>
        <button
          v-if="auth.isAdmin"
          type="button"
          class="replica-btn"
          :disabled="taskLoading"
          @click="clearTasks"
        >
          <Icon name="trash" :size="13" />
          清除已完成
        </button>
        <button type="button" class="replica-btn primary" @click="closeTasks">关闭</button>
      </template>
    </ModalDialog>
  </header>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import ChangePasswordDialog from './ChangePasswordDialog.vue'
import Icon from './Icon.vue'
import ModalDialog from './ModalDialog.vue'
import { systemApi } from '../services/api'
import { TOKEN_KEY } from '../services/http'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { BackgroundTask, TaskList } from '../types'
import { formatDateTime } from '../utils/format'

const auth = useAuthStore()
const ui = useUiStore()
const route = useRoute()
const router = useRouter()

const searchWrap = ref<HTMLElement | null>(null)
const userWrap = ref<HTMLElement | null>(null)
const searchInput = ref<HTMLInputElement | null>(null)
const search = ref('')
const searchOpen = ref(false)
const userMenuOpen = ref(false)
const passwordOpen = ref(false)
const scrolled = ref(false)
const taskOpen = ref(false)
const taskLoading = ref(false)
const taskItems = ref<BackgroundTask[]>([])
const taskActive = ref(0)

interface TaskEntry {
  key: string
  grouped: boolean
  title: string
  status: BackgroundTask['status']
  message: string
  startedAt: string
  done: number
  failed: number
  total: number
  children: BackgroundTask[]
}

const TASK_STATUS_RANK: Record<string, number> = { done: 0, failed: 1, queued: 2, running: 3 }

const expandedGroups = ref<Set<string>>(new Set())

// 同一剧集的单集刮削任务按 group_key 聚合为一条，并统计已完成数量。
const taskEntries = computed<TaskEntry[]>(() => {
  const entries: TaskEntry[] = []
  const groups = new Map<string, TaskEntry>()
  for (const task of taskItems.value) {
    const groupKey = task.group_key ?? ''
    if (!groupKey) {
      entries.push({
        key: `task:${task.id}`,
        grouped: false,
        title: task.title,
        status: task.status,
        message: task.message,
        startedAt: task.started_at,
        done: task.status === 'done' ? 1 : 0,
        failed: task.status === 'failed' ? 1 : 0,
        total: 1,
        children: [task],
      })
      continue
    }
    let entry = groups.get(groupKey)
    if (!entry) {
      entry = {
        key: groupKey,
        grouped: true,
        title: `刮削剧集 · ${task.group_title || task.title}`,
        status: task.status,
        message: '',
        startedAt: task.started_at,
        done: 0,
        failed: 0,
        total: 0,
        children: [],
      }
      groups.set(groupKey, entry)
      entries.push(entry)
    }
    entry.total += 1
    if (task.status === 'done') entry.done += 1
    if (task.status === 'failed') entry.failed += 1
    if (TASK_STATUS_RANK[task.status] > TASK_STATUS_RANK[entry.status]) entry.status = task.status
    entry.children.push(task)
  }
  for (const entry of groups.values()) {
    entry.title = `${entry.title}（${entry.done + entry.failed}/${entry.total}）`
    // 分组内按入队顺序展开，便于从第一集往上看刮削进度。
    entry.children.reverse()
  }
  return entries
})

// 有进行中/排队中的任务时高亮按钮，并用环形进度展示完成比例。
const taskBusy = computed(() => taskActive.value > 0)
const taskProgress = computed(() => {
  let finished = 0
  let total = 0
  for (const entry of taskEntries.value) {
    if (entry.status !== 'running' && entry.status !== 'queued') continue
    finished += entry.done + entry.failed
    total += entry.total
  }
  if (total <= 0) return 0
  return Math.round((finished / total) * 100)
})

function isExpanded(key: string) {
  return expandedGroups.value.has(key)
}

function toggleGroup(key: string) {
  if (expandedGroups.value.has(key)) expandedGroups.value.delete(key)
  else expandedGroups.value.add(key)
}

const initial = computed(() =>
  (auth.user?.display_name || auth.user?.username || 'A').slice(0, 1).toUpperCase(),
)

const showBack = computed(
  () =>
    route.name === 'movie-detail' ||
    route.name === 'episode-detail' ||
    route.name === 'collection-detail' ||
    route.name === 'series-detail',
)

function goBack() {
  if (window.history.state?.back) router.back()
  else void router.push('/movies')
}

watch(
  () => route.query.query,
  (value) => {
    if (typeof value === 'string' && route.path === '/movies') search.value = value
  },
  { immediate: true },
)

watch(
  () => route.fullPath,
  () => {
    userMenuOpen.value = false
  },
)

function openSearch() {
  userMenuOpen.value = false
  taskOpen.value = false
  searchOpen.value = true
  nextTick(() => {
    searchInput.value?.focus()
    searchInput.value?.select()
  })
}

let taskSource: EventSource | null = null

function applyTaskList(result: TaskList) {
  taskItems.value = result.items ?? []
  taskActive.value = result.active ?? 0
}

async function loadTasks() {
  if (taskLoading.value) return
  taskLoading.value = true
  try {
    applyTaskList(await systemApi.tasks())
  } catch {
    // 任务列表获取失败不影响页面其他功能
  } finally {
    taskLoading.value = false
  }
}

// 任务进度通过 SSE 实时推送，不再轮询。
function connectTaskStream() {
  if (taskSource) return
  const token = localStorage.getItem(TOKEN_KEY)
  const source = new EventSource(
    `/api/tasks/stream${token ? `?token=${encodeURIComponent(token)}` : ''}`,
  )
  source.addEventListener('tasks', (event) => {
    try {
      applyTaskList(JSON.parse((event as MessageEvent<string>).data) as TaskList)
    } catch {
      // 忽略无法解析的事件
    }
  })
  taskSource = source
}

function disconnectTaskStream() {
  taskSource?.close()
  taskSource = null
}

function openTasks() {
  userMenuOpen.value = false
  searchOpen.value = false
  taskOpen.value = true
  void loadTasks()
}

function closeTasks() {
  taskOpen.value = false
}

async function clearTasks() {
  try {
    const result = await systemApi.clearTasks()
    ui.pushToast(`已清除 ${result.removed} 条已完成任务`)
    await loadTasks()
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

function taskStatusLabel(status: string) {
  switch (status) {
    case 'running':
      return '进行中'
    case 'queued':
      return '排队中'
    case 'failed':
      return '失败'
    default:
      return '完成'
  }
}

function onSearchEsc() {
  searchOpen.value = false
}

function onSearchBlur() {
  // 输入框为空时失焦自动收回为搜索图标。
  window.setTimeout(() => {
    if (!searchOpen.value) return
    const active = document.activeElement
    if (active && searchWrap.value?.contains(active)) return
    if (!search.value.trim()) searchOpen.value = false
  }, 120)
}

function goSearch() {
  const query = search.value.trim()
  void router.push({ path: '/movies', query: query ? { query } : {} })
  searchOpen.value = false
}

function toggleUserMenu() {
  userMenuOpen.value = !userMenuOpen.value
  if (userMenuOpen.value) searchOpen.value = false
}

function openChangePassword() {
  userMenuOpen.value = false
  passwordOpen.value = true
}

function logout() {
  userMenuOpen.value = false
  auth.logout()
  ui.pushToast('已退出登录')
  void router.push('/login')
}

function onGlobalKeydown(event: KeyboardEvent) {
  const target = event.target as HTMLElement | null
  const typing = target && ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName)
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    openSearch()
    return
  }
  if (event.key === '/' && !typing) {
    event.preventDefault()
    openSearch()
    return
  }
  if (event.key === 'Escape') {
    if (userMenuOpen.value) userMenuOpen.value = false
    else if (searchOpen.value) searchOpen.value = false
  }
}

function onDocumentMouseDown(event: MouseEvent) {
  const target = event.target as Node | null
  if (!target) return
  if (userMenuOpen.value && userWrap.value && !userWrap.value.contains(target)) {
    userMenuOpen.value = false
  }
  if (searchOpen.value && searchWrap.value && !searchWrap.value.contains(target)) {
    if (!search.value.trim()) searchOpen.value = false
  }
}

function onWindowScroll() {
  scrolled.value = window.scrollY > 8
}

onMounted(() => {
  document.addEventListener('keydown', onGlobalKeydown)
  document.addEventListener('mousedown', onDocumentMouseDown)
  window.addEventListener('scroll', onWindowScroll, { passive: true })
  void loadTasks()
  connectTaskStream()
})

onBeforeUnmount(() => {
  disconnectTaskStream()
  document.removeEventListener('keydown', onGlobalKeydown)
  document.removeEventListener('mousedown', onDocumentMouseDown)
  window.removeEventListener('scroll', onWindowScroll)
})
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
  background: rgba(15, 16, 19, 0.86);
  backdrop-filter: blur(12px);
  transition: background-color 0.2s;

  &.on-detail {
    background: linear-gradient(180deg, rgba(15, 16, 19, 0.5) 0%, rgba(15, 16, 19, 0.16) 100%);
    backdrop-filter: none;
  }

  &.on-detail.is-scrolled {
    background: rgba(15, 16, 19, 0.9);
    backdrop-filter: blur(12px);
  }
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

.header-back {
  display: inline-flex;
  height: 38px;
  flex: 0 0 auto;
  align-items: center;
  gap: 4px;
  padding: 0 14px 0 9px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: var(--panel);
  color: var(--text);
  font-size: var(--text-sm);
  cursor: pointer;
  transition:
    border-color 0.15s,
    background-color 0.15s,
    scale 0.1s ease-out;

  &:hover {
    border-color: var(--line-strong);
    background: var(--control);
  }

  &:active {
    scale: 0.96;
  }
}

.header-right {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 8px;
  margin-left: auto;
}

.icon-btn {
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
    background-color 0.15s,
    scale 0.1s ease-out;

  &:hover {
    border-color: var(--line-strong);
    color: var(--text);
  }

  &:active {
    scale: 0.95;
  }

  &.on {
    border-color: var(--accent);
    background: var(--accent-soft);
    color: var(--accent);
  }
}

.search-wrap {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: flex-end;
}

.search-box {
  position: relative;
  display: flex;
  width: min(360px, 42vw);
  align-items: center;
  transform-origin: right center;
  animation: search-expand 0.16s ease-out;
}

@keyframes search-expand {
  from {
    opacity: 0.4;
    transform: scaleX(0.55);
  }

  to {
    opacity: 1;
    transform: none;
  }
}

.search-icon {
  position: absolute;
  left: 13px;
  color: var(--muted);
  pointer-events: none;
}

.search {
  width: 100%;
  height: 38px;
  padding: 0 40px 0 36px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: var(--panel);
  color: var(--text);
  font-size: var(--text-sm);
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

.kbd {
  position: absolute;
  right: 11px;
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

.user-wrap {
  position: relative;
}

.user-menu {
  position: absolute;
  z-index: 20;
  top: calc(100% + 10px);
  right: 0;
  width: 224px;
  padding: 8px;
  border: 1px solid var(--line-strong);
  border-radius: 14px;
  background: var(--float, var(--panel));
  box-shadow: 0 18px 40px rgba(0, 0, 0, 0.45);
  animation: menu-in 0.14s ease-out;
}

@keyframes menu-in {
  from {
    opacity: 0;
    translate: 0 -4px;
  }

  to {
    opacity: 1;
    translate: 0 0;
  }
}

.user-meta {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 8px 10px;
}

.avatar {
  display: grid;
  width: 32px;
  height: 32px;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 50%;
  background: var(--accent-soft);
  color: var(--accent);
  font-size: var(--text-xs);
  font-weight: 700;
}

.user-meta-text {
  display: grid;
  min-width: 0;
  gap: 2px;

  b {
    overflow: hidden;
    font-size: var(--text-sm);
    font-weight: 600;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  small {
    overflow: hidden;
    color: var(--muted);
    font-size: var(--text-2xs);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.menu-sep {
  height: 1px;
  margin: 2px 0 6px;
  background: var(--line);
}

.menu-item {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 9px;
  padding: 9px 10px;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: var(--text);
  font-size: var(--text-sm);
  text-align: left;
  cursor: pointer;
  transition:
    background-color 0.15s,
    color 0.15s;

  &:hover {
    background: var(--control);
  }

  &.danger:hover {
    background: var(--danger-soft);
    color: var(--danger);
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

@media (hover: none), (width <= 1024px) {
  .kbd {
    display: none;
  }

  .search {
    padding-right: 14px;
  }
}

@media (width <= 760px) {
  .header {
    gap: 6px;
    height: auto;
    padding: 8px 10px 10px;
  }

  .header .menu-btn {
    display: grid;
    width: 42px;
    height: 42px;
    place-items: center;
    padding: 0;
  }

  .header .brand {
    width: auto;
    height: 42px;
    margin: 0;
    border: 0;
    background: transparent;
    font-size: var(--text-lg);
  }

  .header .brand .name {
    display: none;
  }

  .header-back {
    height: 42px;
    padding: 0 12px 0 8px;
  }

  .header-right {
    gap: 6px;
  }

  .icon-btn {
    width: 42px;
    height: 42px;
  }

  .search-box {
    width: min(40vw, 200px);
  }

  .search {
    height: 42px;
  }

  .user-menu {
    width: min(224px, calc(100vw - 24px));
  }
}

.task-btn {
  display: inline-flex;
  height: 34px;
  align-items: center;
  gap: 6px;
  padding: 0 12px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: transparent;
  color: var(--muted);
  cursor: pointer;
  font-size: var(--text-sm);
  transition:
    border-color 0.15s,
    color 0.15s;

  &:hover,
  &.on {
    border-color: var(--line-strong);
    color: var(--text);
  }
}

.task-btn-wrap {
  position: relative;
  display: grid;
  width: 38px;
  height: 38px;
  place-items: center;
  border-radius: 50%;

  // 环形进度条：外圈按任务完成比例填充，未开始时只显示轨道。
  &::before {
    content: '';
    position: absolute;
    inset: -3px;
    border-radius: 50%;
    background: conic-gradient(
      var(--accent) calc(var(--task-progress, 0) * 1%),
      var(--line) calc(var(--task-progress, 0) * 1%)
    );
    mask: radial-gradient(farthest-side, transparent calc(100% - 3px), #000 calc(100% - 3px));
    -webkit-mask: radial-gradient(
      farthest-side,
      transparent calc(100% - 3px),
      #000 calc(100% - 3px)
    );
    opacity: 0;
    pointer-events: none;
    transition: opacity 0.2s ease-out;
  }

  &.busy::before {
    opacity: 1;
  }

  &.busy .icon-btn {
    border-color: var(--accent);
    color: var(--accent);
  }
}

.task-badge {
  min-width: 16px;
  height: 16px;
  padding: 0 4px;
  border-radius: 8px;
  background: var(--accent);
  color: #fff;
  font-size: 10px;
  font-weight: 600;
  line-height: 16px;
  text-align: center;
}

.task-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.task-item {
  border: 1px solid var(--line);
  border-radius: 10px;
  overflow: hidden;

  .task-row {
    display: flex;
    width: 100%;
    align-items: center;
    gap: 10px;
    padding: 10px 12px;
    border: 0;
    background: transparent;
    color: inherit;
    font: inherit;
    text-align: left;
  }

  .task-toggle {
    cursor: pointer;
    transition: background-color 0.15s;

    &:hover {
      background: var(--control);
    }
  }

  .task-dot {
    width: 8px;
    height: 8px;
    flex: 0 0 auto;
    border-radius: 50%;
    background: var(--muted);
  }

  &.running .task-dot {
    background: var(--warn);
    box-shadow: 0 0 0 3px var(--warn-soft);
  }

  &.done .task-dot {
    background: var(--success);
  }

  &.failed .task-dot {
    background: var(--danger);
  }

  .task-main {
    display: flex;
    min-width: 0;
    flex: 1 1 auto;
    flex-direction: column;
    gap: 2px;

    b {
      overflow: hidden;
      font-size: var(--text-sm);
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    small {
      color: var(--muted);
      font-size: var(--text-xs);
      overflow-wrap: anywhere;
    }
  }

  .task-status {
    flex: 0 0 auto;
    color: var(--muted);
    font-size: var(--text-xs);
  }

  .task-time {
    flex: 0 0 auto;
    color: var(--muted);
    font-size: var(--text-xs);
    font-variant-numeric: tabular-nums;
  }

  .task-chevron {
    flex: 0 0 auto;
    color: var(--muted);
    transition: rotate 0.15s;
  }

  &.expanded .task-chevron {
    rotate: 180deg;
  }
}

.task-sub-list {
  display: flex;
  margin: 0;
  padding: 2px 12px 8px 30px;
  flex-direction: column;
  border-top: 1px solid var(--line);
  list-style: none;
}

.task-sub-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 0;

  .task-dot {
    width: 6px;
    height: 6px;
    flex: 0 0 auto;
    border-radius: 50%;
    background: var(--muted);
  }

  &.running .task-dot {
    background: var(--warn);
  }

  &.done .task-dot {
    background: var(--success);
  }

  &.failed .task-dot {
    background: var(--danger);
  }

  .task-main {
    display: flex;
    min-width: 0;
    flex: 1 1 auto;
    align-items: baseline;
    gap: 8px;

    b {
      flex: 0 0 auto;
      font-size: var(--text-xs);
      font-variant-numeric: tabular-nums;
    }

    small {
      min-width: 0;
      color: var(--muted);
      font-size: var(--text-xs);
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }

  .task-status,
  .task-time {
    flex: 0 0 auto;
    color: var(--muted);
    font-size: var(--text-2xs);
  }

  .task-time {
    font-variant-numeric: tabular-nums;
  }
}

.task-empty {
  padding: 24px 0;
  color: var(--muted);
  font-size: var(--text-sm);
  text-align: center;
}
</style>

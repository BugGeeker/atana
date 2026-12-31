<template>
  <section class="page">
    <div class="toolbar">
      <form class="search" @submit.prevent="applySearch">
        <Icon name="search" :size="14" />
        <input v-model="keyword" class="input" type="search" placeholder="搜索剧名" />
        <GkButton type="submit" class="replica-btn small">搜索</GkButton>
      </form>
      <div class="bar-end">
        <span class="result"
          >共 <b>{{ total }}</b> 部剧集</span
        >
      </div>
    </div>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载剧集…</p>
    </div>

    <div v-else-if="error" class="error-state">
      <span><Icon name="alert" :size="24" /></span>
      <p>剧集加载失败</p>
      <small>{{ error }}</small>
      <GkButton type="button" class="replica-btn primary" @click="load">重试</GkButton>
    </div>

    <template v-else-if="items.length">
      <div class="series-grid">
        <article
          v-for="item in items"
          :key="item.id"
          class="series-card"
          @click="goDetail(item.id)"
        >
          <div class="cover">
            <div v-if="!item.cover" class="ph" aria-hidden="true">
              {{ avatarInitial(item.title) }}
            </div>
            <img
              v-else
              :src="mediaUrl(item.cover)"
              alt=""
              loading="lazy"
              referrerpolicy="no-referrer"
            />

            <div class="corner tl">
              <button
                class="tool fav"
                :class="{ on: item.favorite }"
                type="button"
                :title="item.favorite ? '取消收藏' : '收藏'"
                :aria-label="item.favorite ? '取消收藏' : '收藏'"
                :aria-pressed="item.favorite"
                :disabled="stateSaving.has(item.id)"
                @click.stop="toggleFavorite(item)"
              >
                <Icon name="heart" :size="15" :filled="item.favorite" />
              </button>
            </div>

            <div class="corner tr">
              <button
                class="tool watched"
                :class="{ on: item.watched }"
                type="button"
                :title="item.watched ? '取消已观看' : '标记为已观看'"
                :aria-label="item.watched ? '取消已观看' : '标记为已观看'"
                :aria-pressed="item.watched"
                :disabled="stateSaving.has(item.id)"
                @click.stop="toggleWatched(item)"
              >
                <Icon name="eye" :size="15" />
              </button>
            </div>

            <button
              class="play"
              type="button"
              title="查看剧集"
              aria-label="查看剧集"
              @click.stop="goDetail(item.id)"
            >
              <Icon name="playerPlayFilled" :size="28" filled />
            </button>

            <div class="corner bl">
              <span v-if="item.rating" class="pill score" :title="`评分 ${item.rating.toFixed(1)}`">
                <Icon name="star" :size="11" filled />
                {{ item.rating.toFixed(1) }}
              </span>
            </div>

            <div class="corner br">
              <button
                class="tool"
                type="button"
                title="更多"
                aria-label="更多"
                aria-haspopup="menu"
                :aria-expanded="moreTarget?.id === item.id"
                @click.stop="toggleMore(item, $event)"
              >
                <Icon name="dots" :size="16" />
              </button>
            </div>
          </div>
          <div class="body">
            <h3 class="title" :title="item.title">{{ item.title || '未命名剧集' }}</h3>
            <div class="sub">
              <span>{{ item.first_air_date ? item.first_air_date.slice(0, 4) : '未知年份' }}</span>
              <span v-if="item.episode_count">
                {{ item.season_count }} 季 · {{ item.episode_count }} 集
              </span>
            </div>
          </div>
        </article>
      </div>

      <div class="pagination">
        <GkButton
          type="button"
          class="replica-btn"
          :disabled="page <= 1 || loading"
          @click="goPage(page - 1)"
        >
          <Icon name="chevronLeft" :size="14" />
          上一页
        </GkButton>
        <span class="page-info">第 {{ page }} / {{ totalPages }} 页</span>
        <GkButton
          type="button"
          class="replica-btn"
          :disabled="page >= totalPages || loading"
          @click="goPage(page + 1)"
        >
          下一页
          <Icon name="chevronRight" :size="14" />
        </GkButton>
      </div>
    </template>

    <div v-else class="empty-state">
      <span><Icon name="collection" :size="26" /></span>
      <h3>还没有剧集</h3>
      <p>把媒体库类型设为「电视剧」并扫描目录，单集文件会按剧集自动归类。</p>
      <RouterLink class="replica-btn primary" to="/libraries">前往媒体库</RouterLink>
    </div>

    <Teleport to="body">
      <div
        v-if="moreTarget"
        ref="moreMenu"
        class="card-menu"
        role="menu"
        :style="menuStyle"
        @click.stop
      >
        <button class="card-menu-item" type="button" role="menuitem" @click="onMoreSelect">
          <Icon name="collection" :size="16" />
          <span>查看详情</span>
        </button>
      </div>
    </Teleport>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import Icon from '../components/Icon.vue'
import GkButton from '../components/geek-ui/GkButton.vue'
import { seriesApi } from '../services/api'
import { useUiStore } from '../stores/ui'
import type { Series } from '../types'
import { avatarInitial, mediaUrl } from '../utils/format'

const router = useRouter()
const route = useRoute()
const ui = useUiStore()
const pageSize = 24
const items = ref<Series[]>([])
const total = ref(0)
const page = ref(1)
const keyword = ref('')
const appliedKeyword = ref('')
const loading = ref(true)
const error = ref('')
const stateSaving = ref(new Set<number>())

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

async function load() {
  loading.value = true
  error.value = ''
  try {
    const params: Record<string, string | number> = { page: page.value, page_size: pageSize }
    if (appliedKeyword.value) params.query = appliedKeyword.value
    if (typeof route.query.library_id === 'string' && route.query.library_id) {
      params.library_id = route.query.library_id
    }
    const result = await seriesApi.list(params)
    items.value = result.items
    total.value = result.total
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

function replaceItem(updated: Series) {
  const index = items.value.findIndex((item) => item.id === updated.id)
  if (index >= 0) items.value[index] = updated
}

async function toggleWatched(item: Series) {
  if (stateSaving.value.has(item.id)) return
  const next = !item.watched
  stateSaving.value.add(item.id)
  try {
    replaceItem(await seriesApi.setWatched(item.id, next))
    ui.pushToast(next ? '已标记为已观看' : '已取消观看标记')
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    stateSaving.value.delete(item.id)
  }
}

async function toggleFavorite(item: Series) {
  if (stateSaving.value.has(item.id)) return
  const next = !item.favorite
  stateSaving.value.add(item.id)
  try {
    replaceItem(await seriesApi.setFavorite(item.id, next))
    ui.pushToast(next ? '已收藏剧集' : '已取消收藏')
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    stateSaving.value.delete(item.id)
  }
}

// 卡片 cover 会裁剪溢出内容，更多菜单挂到 body 上并用 fixed 定位。
const moreTarget = ref<Series | null>(null)
const moreBtn = ref<HTMLElement | null>(null)
const moreMenu = ref<HTMLElement | null>(null)
const menuStyle = ref<Record<string, string>>({})

async function toggleMore(item: Series, event: MouseEvent) {
  if (moreTarget.value?.id === item.id) {
    moreTarget.value = null
    return
  }
  moreBtn.value = event.currentTarget as HTMLElement
  moreTarget.value = item
  await nextTick()
  positionMenu()
}

function positionMenu() {
  const btn = moreBtn.value
  const menu = moreMenu.value
  if (!btn || !menu) return
  const rect = btn.getBoundingClientRect()
  const gap = 8
  const width = menu.offsetWidth
  const height = menu.offsetHeight
  const margin = 8
  let top = rect.bottom + gap
  if (top + height > window.innerHeight - margin && rect.top - gap - height > margin) {
    top = rect.top - gap - height
  }
  let left = rect.right - width
  left = Math.max(margin, Math.min(left, window.innerWidth - width - margin))
  menuStyle.value = { top: `${top}px`, left: `${left}px` }
}

function onMoreSelect() {
  const target = moreTarget.value
  moreTarget.value = null
  if (target) goDetail(target.id)
}

function onDocumentPointer(event: MouseEvent) {
  if (!moreTarget.value) return
  const target = event.target as Node
  if (moreMenu.value?.contains(target) || moreBtn.value?.contains(target)) return
  moreTarget.value = null
}

function onDocumentKey(event: KeyboardEvent) {
  if (event.key === 'Escape') moreTarget.value = null
}

function onResize() {
  if (moreTarget.value) positionMenu()
}

function applySearch() {
  appliedKeyword.value = keyword.value.trim()
  page.value = 1
  void load()
}

function goPage(target: number) {
  if (target < 1 || target > totalPages.value) return
  page.value = target
  void load()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function goDetail(id: number) {
  void router.push({ name: 'series-detail', params: { id } })
}

watch(
  () => route.query.library_id,
  () => {
    page.value = 1
    void load()
  },
)

onMounted(() => {
  document.addEventListener('mousedown', onDocumentPointer)
  document.addEventListener('keydown', onDocumentKey)
  window.addEventListener('resize', onResize)
  window.addEventListener('scroll', onResize, true)
  void load()
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onDocumentPointer)
  document.removeEventListener('keydown', onDocumentKey)
  window.removeEventListener('resize', onResize)
  window.removeEventListener('scroll', onResize, true)
})
</script>

<style scoped lang="scss">
@use '../styles/mixins' as *;

.search {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--muted);

  .input {
    width: 220px;
  }
}

.bar-end {
  display: flex;
  margin-left: auto;
  align-items: center;
  gap: 8px 14px;
  font-variant-numeric: tabular-nums;

  .result b {
    color: var(--text);
    font-weight: 600;
  }
}

.series-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 16px;
}

.series-card {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--card);
  cursor: pointer;
  transition: border-color 0.2s;

  &:hover {
    border-color: var(--line-strong);
  }
}

.series-card .cover {
  position: relative;
  aspect-ratio: 0.7 / 1;
  overflow: hidden;
  background: rgb(18, 19, 23);

  &::after {
    content: '';
    position: absolute;
    inset: 0;
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.06);
    pointer-events: none;
  }

  img {
    position: absolute;
    inset: 0;
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .ph {
    position: absolute;
    inset: 0;
    display: grid;
    place-items: center;
    color: rgb(44, 46, 55);
    font-size: 2.5rem;
    font-weight: 800;
  }
}

.series-card .corner {
  position: absolute;
  z-index: 1;
  display: flex;
  gap: 6px;
  align-items: center;

  &.tl {
    top: 8px;
    left: 8px;
    flex-direction: column;
    align-items: flex-start;
  }

  &.tr {
    top: 8px;
    right: 8px;
  }

  &.bl {
    bottom: 8px;
    left: 8px;
  }

  &.br {
    bottom: 8px;
    right: 8px;
  }
}

.series-card .pill {
  display: inline-flex;
  height: 22px;
  align-items: center;
  gap: 3px;
  padding: 0 8px;
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.72);
  color: #fff;
  font-size: var(--text-xs);
  font-variant-numeric: tabular-nums;
  font-weight: 600;
}

.series-card .score {
  color: var(--gold);
}

.series-card .tool {
  display: grid;
  width: 30px;
  height: 30px;
  place-items: center;
  padding: 0;
  border: 0;
  border-radius: 50%;
  background: rgba(0, 0, 0, 0.6);
  color: #fff;
  cursor: pointer;
  transition:
    transform 0.15s,
    opacity 0.15s,
    background 0.15s,
    color 0.15s;

  &:hover:not(:disabled) {
    background: rgba(0, 0, 0, 0.78);
    transform: scale(1.08);
  }

  &:active:not(:disabled) {
    transform: scale(0.94);
  }

  &:disabled {
    opacity: 0.6;
    cursor: default;
  }

  &.on {
    color: var(--accent);
    background: rgba(0, 0, 0, 0.72);
  }
}

.series-card .play {
  position: absolute;
  z-index: 1;
  top: 50%;
  left: 50%;
  display: grid;
  width: 56px;
  height: 56px;
  place-items: center;
  padding: 0;
  border: 0;
  border-radius: 50%;
  background: rgba(0, 0, 0, 0.58);
  color: #fff;
  cursor: pointer;
  transform: translate(-50%, -50%);
  transition:
    transform 0.15s,
    opacity 0.15s,
    background 0.15s;

  &:hover {
    background: rgba(0, 0, 0, 0.78);
    transform: translate(-50%, -50%) scale(1.08);
  }

  &:active {
    transform: translate(-50%, -50%) scale(0.96);
  }
}

@media (hover: hover) {
  .series-card .tool,
  .series-card .play {
    opacity: 0;
  }

  .series-card:hover .tool,
  .series-card:focus-within .tool,
  .series-card:hover .play,
  .series-card:focus-within .play,
  .series-card .tool.on {
    opacity: 1;
  }
}

.series-card .body {
  display: flex;
  flex: 1 1 0%;
  flex-direction: column;
  gap: 7px;
  padding: 12px;

  .title {
    display: -webkit-box;
    min-height: 2.9em;
    margin: 0;
    overflow: hidden;
    font-size: var(--text-base);
    font-weight: 600;
    line-height: 1.45;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
  }

  .sub {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 8px;
    color: var(--muted);
    font-size: var(--text-xs);
    font-variant-numeric: tabular-nums;
  }
}

.pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 14px;
  padding: 6px 0 4px;
}

.page-info {
  color: var(--muted);
  font-size: var(--text-sm);
  font-variant-numeric: tabular-nums;
}

@include mobile {
  .search .input {
    width: 140px;
  }

  .series-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 10px;
  }

  .series-card .cover {
    aspect-ratio: 0.75 / 1;
  }

  .series-card .tool {
    width: 34px;
    height: 34px;
  }

  .series-card .play {
    width: 64px;
    height: 64px;
  }

  .bar-end {
    margin-left: 0;
  }
}
</style>

<style lang="scss">
.card-menu {
  position: fixed;
  z-index: 120;
  display: flex;
  min-width: 160px;
  flex-direction: column;
  gap: 2px;
  padding: 6px;
  border: 1px solid var(--line-strong);
  border-radius: 12px;
  background: var(--float, var(--panel));
  box-shadow: 0 18px 40px rgb(0 0 0 / 45%);
}

.card-menu-item {
  display: flex;
  width: 100%;
  min-height: 36px;
  align-items: center;
  gap: 9px;
  padding: 7px 10px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--text);
  font-size: var(--text-sm);
  text-align: left;
  cursor: pointer;
  transition: background-color 0.15s;

  &:hover {
    background: var(--control);
  }
}
</style>

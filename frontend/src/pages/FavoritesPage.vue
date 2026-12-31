<template>
  <section class="page favorites-page">
    <div class="head">
      <nav class="tabs" aria-label="收藏类型">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          type="button"
          class="tab"
          :class="{ active: activeTab === tab.key }"
          :aria-selected="activeTab === tab.key"
          role="tab"
          @click="selectTab(tab.key)"
        >
          {{ tab.label }} <span>{{ counts[tab.key] }}</span>
        </button>
      </nav>
    </div>

    <div class="toolbar">
      <GkDropdownMenu :items="sortItems" placement="left" @select="onSortSelect">
        <template #trigger>
          <button
            type="button"
            class="tool"
            :class="{ on: sorting }"
            aria-haspopup="menu"
            :disabled="sorting"
          >
            {{ sortLabel }}
            <Icon name="chevronDown" :size="13" />
          </button>
        </template>
        <template #item="{ item }">
          <span>{{ item.label }}</span>
          <Icon v-if="isSortSelected(item.value)" name="check" :size="14" class="sort-check" />
        </template>
      </GkDropdownMenu>
    </div>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载收藏…</p>
    </div>
    <div v-else-if="error" class="error-state">
      <span><Icon name="alert" :size="24" /></span>
      <p>收藏加载失败</p>
      <small>{{ error }}</small>
      <GkButton type="button" class="replica-btn primary" @click="load()">重试</GkButton>
    </div>
    <template v-else>
      <div v-if="items.length" class="favorite-grid" :class="{ sorting }">
        <RouterLink
          v-for="item in items"
          :key="`${item.type}-${item.id}`"
          class="media-card"
          :to="itemRoute(item)"
        >
          <div class="poster">
            <img v-if="item.cover" :src="mediaUrl(item.cover)" :alt="item.title" loading="lazy" />
            <Icon v-else :name="itemIcon(item.type)" :size="28" />
            <span class="kind">{{ typeLabel(item.type) }}</span>
          </div>
          <div class="card-copy">
            <b>{{ item.title }}</b>
            <small>{{ item.subtitle }}</small>
          </div>
        </RouterLink>
      </div>
      <div v-else class="empty-state">
        <span><Icon name="heart" :size="26" /></span>
        <h3>{{ activeTab === 'all' ? '还没有收藏内容' : `还没有收藏${activeLabel}` }}</h3>
        <p>在详情页点击心形按钮，即可将内容加入收藏。</p>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import Icon from '../components/Icon.vue'
import GkButton from '../components/geek-ui/GkButton.vue'
import GkDropdownMenu, { type GkDropdownItem } from '../components/geek-ui/GkDropdownMenu.vue'
import { favoritesApi } from '../services/api'
import type { FavoriteItem, FavoriteType } from '../types'
import { mediaUrl } from '../utils/format'

const tabs = [
  { key: 'all', label: '全部' },
  { key: 'movie', label: '电影' },
  { key: 'series', label: '电视剧' },
  { key: 'episode', label: '剧集' },
  { key: 'actor', label: '演员' },
] as const

type TabKey = (typeof tabs)[number]['key']

const sortOptions = [
  { value: 'favorited', label: '收藏时间' },
  { value: 'type', label: '类型' },
  { value: 'name', label: '名称' },
] as const

type SortKey = (typeof sortOptions)[number]['value']

const activeTab = ref<TabKey>('all')
const sort = ref<SortKey>('favorited')
const order = ref<'asc' | 'desc'>('desc')
const items = ref<FavoriteItem[]>([])
const counts = ref<Record<TabKey, number>>({ all: 0, movie: 0, series: 0, episode: 0, actor: 0 })
const loading = ref(true)
const sorting = ref(false)
const error = ref('')

const activeLabel = computed(() => tabs.find((tab) => tab.key === activeTab.value)?.label || '')
const sortLabel = computed(
  () => sortOptions.find((option) => option.value === sort.value)?.label || '收藏时间',
)
const sortItems = computed<GkDropdownItem[]>(() => [
  ...sortOptions.map((option) => ({ label: option.label, value: `sort:${option.value}` })),
  { divider: true },
  { label: '升序', value: 'order:asc' },
  { label: '降序', value: 'order:desc' },
])

function isSortSelected(value: unknown) {
  if (typeof value !== 'string') return false
  return value === `sort:${sort.value}` || value === `order:${order.value}`
}

function selectTab(key: TabKey) {
  if (activeTab.value === key) return
  activeTab.value = key
  void load(false)
}

function onSortSelect(item: GkDropdownItem) {
  if (typeof item.value !== 'string') return
  const [key, value] = item.value.split(':')
  if (key === 'sort' && value) sort.value = value as SortKey
  else if (key === 'order' && (value === 'asc' || value === 'desc')) order.value = value
  else return
  void load(false)
}

function itemRoute(item: FavoriteItem) {
  if (item.type === 'actor') return { name: 'actor-detail', params: { id: item.id } }
  if (item.type === 'series') return { name: 'series-detail', params: { id: item.id } }
  if (item.type === 'episode') return { name: 'episode-detail', params: { id: item.id } }
  return { name: 'movie-detail', params: { id: item.id } }
}

function itemIcon(type: FavoriteType) {
  if (type === 'actor') return 'users'
  if (type === 'series') return 'monitor'
  return 'movie'
}

function typeLabel(type: FavoriteType) {
  if (type === 'actor') return '演员'
  if (type === 'series') return '电视剧'
  if (type === 'episode') return '剧集'
  return '电影'
}

async function load(showSpinner = true) {
  if (showSpinner) loading.value = true
  else sorting.value = true
  error.value = ''
  try {
    const result = await favoritesApi.list({
      sort: sort.value,
      order: order.value,
      type: activeTab.value,
    })
    items.value = result.items
    counts.value = result.counts
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
    sorting.value = false
  }
}

onMounted(() => {
  void load()
})
</script>

<style scoped lang="scss">
.favorites-page {
  display: grid;
  gap: 20px;
}
.head {
  display: flex;
  align-items: stretch;
  gap: 12px;
  border-bottom: 1px solid var(--line);
}
.tabs {
  display: flex;
  flex: 1;
  min-width: 0;
  gap: 6px;
  overflow-x: auto;
}
.tab {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  flex: 0 0 auto;
  padding: 11px 13px;
  border: 0;
  border-bottom: 2px solid transparent;
  background: transparent;
  color: var(--muted);
  font: inherit;
  cursor: pointer;
}
.tab span {
  font-size: var(--text-xs);
  opacity: 0.72;
}
.tab.active {
  border-bottom-color: var(--accent);
  color: var(--accent);
  font-weight: 600;
}
.toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
}
.sort-check {
  margin-left: auto;
  color: var(--accent);
}
.favorite-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 18px 14px;
  transition: opacity 0.15s ease;
}
.favorite-grid.sorting {
  opacity: 0.55;
}
.media-card {
  min-width: 0;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--panel);
  color: var(--text);
  transition:
    transform 0.16s ease,
    border-color 0.16s ease;
}
.media-card:hover {
  transform: translateY(-2px);
  border-color: var(--accent);
}
.poster {
  position: relative;
  display: grid;
  aspect-ratio: 2 / 3;
  place-items: center;
  overflow: hidden;
  background: var(--control);
  color: var(--muted);
}
.poster img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.kind {
  position: absolute;
  top: 8px;
  left: 8px;
  padding: 3px 7px;
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.68);
  color: white;
  font-size: var(--text-2xs);
}
.card-copy {
  display: grid;
  gap: 5px;
  min-width: 0;
  padding: 10px;
}
.card-copy b,
.card-copy small {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.card-copy b {
  font-size: var(--text-sm);
}
.card-copy small {
  color: var(--muted);
  font-size: var(--text-xs);
}
@media (max-width: 600px) {
  .favorite-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
}
</style>

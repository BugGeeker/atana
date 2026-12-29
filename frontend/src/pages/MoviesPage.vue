<template>
  <section class="page">
    <div class="toolbar">
      <GkButton
        ref="filterBtnRef"
        type="button"
        shape="round"
        class="tool"
        :class="{ on: filterCount > 0 || filterOpen }"
        @click="filterOpen = !filterOpen"
      >
        <Icon name="filter" :size="14" />
        筛选
        <b v-if="filterCount">{{ filterCount }}</b>
        <Icon name="chevronDown" :size="13" />
      </GkButton>

      <MovieSortMenu :sort="sort" :order="order" @update="updateSort" />

      <div v-if="activeChips.length" class="chips">
        <GkButton
          v-for="chip in activeChips"
          :key="chip.key"
          type="button"
          class="chip"
          shape="round"
          :title="`移除筛选：${chip.label}`"
          @click="removeChip(chip.key)"
        >
          <Icon :name="chip.icon" :size="13" />
          <span class="chip-label">{{ chip.label }}</span>
          <Icon name="close" :size="12" />
        </GkButton>
      </div>

      <div class="bar-end">
        <span v-if="filters.query" class="result">
          搜索「{{ filters.query }}」· <b>{{ total }}</b> 个结果
        </span>
        <span v-else class="result"
          >共 <b>{{ total }}</b> 部影片</span
        >
      </div>

      <MovieFilterPanel
        ref="filterPanelRef"
        :open="filterOpen"
        :filters="filters"
        :categories="categories"
        :countries="facets.countries"
        :years="facets.years"
        @update="updateFilter"
      />
    </div>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载影片…</p>
    </div>

    <div v-else-if="error" class="error-state">
      <span><Icon name="alert" :size="24" /></span>
      <p>影片加载失败</p>
      <small>{{ error }}</small>
      <GkButton type="button" class="replica-btn primary" @click="load">重试</GkButton>
    </div>

    <template v-else-if="items.length">
      <div class="movie-grid">
        <MovieCard
          v-for="movie in items"
          :key="movie.id"
          :movie="movie"
          :admin="auth.isAdmin"
          @edit="openEdit"
          @play="openPlayer"
        />
      </div>

      <div v-if="page < totalPages" ref="loadMoreRef" class="load-more">
        <span v-if="loadingMore" class="spinner" />
        <template v-else>
          <span v-if="loadMoreError" class="load-error">{{ loadMoreError }}</span>
          <GkButton type="button" class="replica-btn" @click="loadMore">
            {{ loadMoreError ? '重试加载' : '继续加载' }}
          </GkButton>
        </template>
      </div>
      <p v-else class="load-end">已显示全部影片</p>
    </template>

    <div v-else class="empty-state">
      <span><Icon name="search" :size="26" /></span>
      <h3>没有符合条件的影片</h3>
      <p>尝试调整搜索关键词或清空筛选条件。</p>
      <div class="empty-actions">
        <GkButton type="button" class="replica-btn" @click="resetAll">清空条件</GkButton>
      </div>
    </div>

    <MovieFormDialog
      :open="formOpen"
      :movie="editingMovie"
      :libraries="libraries"
      :categories="categories"
      @close="closeForm"
      @saved="onSaved"
    />

    <PlayerDialog
      :open="Boolean(playerMovie)"
      :movie="playerMovie"
      :initial-mode="playerMode"
      @close="playerMovie = null"
    />
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import Icon from '../components/Icon.vue'
import GkButton from '../components/geek-ui/GkButton.vue'
import MovieCard from '../components/MovieCard.vue'
import MovieFilterPanel from '../components/MovieFilterPanel.vue'
import MovieFormDialog from '../components/MovieFormDialog.vue'
import MovieSortMenu from '../components/MovieSortMenu.vue'
import PlayerDialog from '../components/PlayerDialog.vue'
import { categoriesApi, librariesApi, moviesApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Category, Library, Movie, MovieFilters } from '../types'

const auth = useAuthStore()
const ui = useUiStore()
const route = useRoute()

const pageSize = 18
const items = ref<Movie[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(true)
const loadingMore = ref(false)
const loadMoreError = ref('')
const loadMoreRef = ref<HTMLElement | null>(null)
const error = ref('')
let observer: IntersectionObserver | null = null
let requestId = 0
const libraries = ref<Library[]>([])
const categories = ref<Category[]>([])
const facets = reactive({ countries: [] as string[], years: [] as string[] })
const filterOpen = ref(false)
const formOpen = ref(false)
const editingMovie = ref<Movie | null>(null)
const playerMovie = ref<Movie | null>(null)
const playerMode = ref<'direct' | 'transcode'>('direct')
const sort = ref('added')
const order = ref<'asc' | 'desc'>('desc')
const filterBtnRef = ref<HTMLButtonElement | null>(null)
const filterPanelRef = ref<InstanceType<typeof MovieFilterPanel> | null>(null)

const filters = reactive<MovieFilters>({
  query: '',
  category_id: 0,
  resolution: '',
  video_range: '',
  audio_spec: '',
  country: '',
  year: '',
  watched: '',
  favorite: '',
})

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

const filterCount = computed(() => {
  let count = 0
  if (filters.category_id) count++
  if (filters.resolution) count++
  if (filters.video_range) count++
  if (filters.audio_spec) count++
  if (filters.country) count++
  if (filters.year) count++
  if (filters.watched) count++
  if (filters.favorite) count++
  return count
})

interface FilterChip {
  key: keyof MovieFilters
  label: string
  icon: string
}

const activeChips = computed<FilterChip[]>(() => {
  const chips: FilterChip[] = []
  if (filters.query) chips.push({ key: 'query', label: `搜索：${filters.query}`, icon: 'search' })
  if (filters.category_id) {
    const category = categories.value.find((item) => item.id === filters.category_id)
    chips.push({
      key: 'category_id',
      label: `类型：${category ? category.display_name || category.raw_name : filters.category_id}`,
      icon: 'tag',
    })
  }
  if (filters.resolution) {
    chips.push({ key: 'resolution', label: `分辨率：${filters.resolution}`, icon: 'monitor' })
  }
  if (filters.video_range) {
    chips.push({ key: 'video_range', label: `动态范围：${filters.video_range}`, icon: 'sparkles' })
  }
  if (filters.audio_spec) {
    chips.push({ key: 'audio_spec', label: `音频：${filters.audio_spec}`, icon: 'music' })
  }
  if (filters.country) {
    chips.push({ key: 'country', label: `国家：${filters.country}`, icon: 'globe' })
  }
  if (filters.year) {
    chips.push({ key: 'year', label: `年份：${filters.year}`, icon: 'calendar' })
  }
  if (filters.watched) {
    chips.push({
      key: 'watched',
      label: filters.watched === 'yes' ? '已观看' : '未观看',
      icon: 'eye',
    })
  }
  if (filters.favorite) {
    chips.push({
      key: 'favorite',
      label: filters.favorite === 'yes' ? '已收藏' : '未收藏',
      icon: 'heart',
    })
  }
  return chips
})

function syncQueryFromRoute() {
  const query = route.query.query
  filters.query = typeof query === 'string' ? query : ''
  filters.favorite = route.query.favorite === 'yes' ? 'yes' : ''
}

async function loadOptions() {
  try {
    const [libraryResult, categoryResult, facetResult] = await Promise.all([
      librariesApi.list(),
      categoriesApi.list(),
      moviesApi.facets(),
    ])
    libraries.value = libraryResult.items
    categories.value = categoryResult.items
    facets.countries = facetResult.countries
    facets.years = facetResult.years
  } catch {
    // 筛选选项加载失败不影响主列表展示
  }
}

async function load(append = false) {
  if (append && (loading.value || loadingMore.value || page.value >= totalPages.value)) return
  const currentRequest = ++requestId
  if (append) {
    loadingMore.value = true
    loadMoreError.value = ''
  } else {
    loading.value = true
    loadingMore.value = false
    loadMoreError.value = ''
    error.value = ''
  }
  try {
    const targetPage = append ? page.value + 1 : page.value
    const params: Record<string, string | number> = {
      page: targetPage,
      page_size: pageSize,
      sort: sort.value,
      order: order.value,
    }
    if (filters.query.trim()) params.query = filters.query.trim()
    if (typeof route.query.library_id === 'string' && route.query.library_id) {
      params.library_id = route.query.library_id
    }
    if (filters.category_id) params.category_id = filters.category_id
    if (filters.resolution) params.resolution = filters.resolution
    if (filters.video_range) params.video_range = filters.video_range
    if (filters.audio_spec) params.audio_spec = filters.audio_spec
    if (filters.country.trim()) params.country = filters.country.trim()
    if (filters.year) params.year = filters.year
    if (filters.watched) params.watched = filters.watched
    if (filters.favorite) params.favorite = filters.favorite
    const result = await moviesApi.list(params)
    if (currentRequest !== requestId) return
    items.value = append ? [...items.value, ...result.items] : result.items
    page.value = targetPage
    total.value = result.total
  } catch (err) {
    if (currentRequest === requestId) {
      if (append) loadMoreError.value = (err as Error).message
      else error.value = (err as Error).message
    }
  } finally {
    if (currentRequest === requestId) {
      loading.value = false
      loadingMore.value = false
    }
  }
}

function loadMore() {
  void load(true)
}

watch(
  () => [route.query.query, route.query.favorite, route.query.library_id],
  () => {
    syncQueryFromRoute()
    page.value = 1
    void load()
  },
)

function updateFilter(key: keyof MovieFilters, value: string | number) {
  Object.assign(filters, { [key]: value })
  page.value = 1
  void load()
}

function updateSort(key: 'sort' | 'order', value: string) {
  if (key === 'sort') sort.value = value
  else order.value = value === 'asc' ? 'asc' : 'desc'
  page.value = 1
  void load()
}

function removeChip(key: keyof MovieFilters) {
  switch (key) {
    case 'query':
      filters.query = ''
      break
    case 'category_id':
      filters.category_id = 0
      break
    case 'resolution':
      filters.resolution = ''
      break
    case 'video_range':
      filters.video_range = ''
      break
    case 'audio_spec':
      filters.audio_spec = ''
      break
    case 'country':
      filters.country = ''
      break
    case 'year':
      filters.year = ''
      break
    case 'watched':
      filters.watched = ''
      break
    case 'favorite':
      filters.favorite = ''
      break
  }
  page.value = 1
  void load()
}

function resetAll() {
  Object.assign(filters, {
    query: '',
    category_id: 0,
    resolution: '',
    video_range: '',
    audio_spec: '',
    country: '',
    year: '',
    watched: '',
    favorite: '',
  } satisfies MovieFilters)
  sort.value = 'added'
  order.value = 'desc'
  page.value = 1
  void load()
}

function openEdit(movie: Movie) {
  editingMovie.value = movie
  formOpen.value = true
}

function closeForm() {
  formOpen.value = false
  editingMovie.value = null
}

async function onSaved() {
  closeForm()
  ui.pushToast('影片已更新')
  await loadOptions()
  await load()
}

async function openPlayer(movie: Movie, mode: 'direct' | 'transcode' = 'direct') {
  playerMode.value = mode
  playerMovie.value = movie
  try {
    const full = await moviesApi.get(movie.id)
    if (playerMovie.value?.id === movie.id) playerMovie.value = full
  } catch {
    // 使用列表中的影片数据即可
  }
}

function onDocumentMouseDown(event: MouseEvent) {
  if (!filterOpen.value) return
  const target = event.target as Node | null
  if (!target) return
  if (filterBtnRef.value?.contains(target)) return
  if (filterPanelRef.value?.$el?.contains(target)) return
  filterOpen.value = false
}

function onDocumentKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') filterOpen.value = false
}

watch(loadMoreRef, (element) => {
  observer?.disconnect()
  if (element && observer) observer.observe(element)
})

onMounted(async () => {
  document.addEventListener('mousedown', onDocumentMouseDown)
  document.addEventListener('keydown', onDocumentKeydown)
  observer = new IntersectionObserver(
    (entries) => {
      if (entries.some((entry) => entry.isIntersecting)) loadMore()
    },
    { rootMargin: '300px' },
  )
  if (loadMoreRef.value) observer.observe(loadMoreRef.value)
  syncQueryFromRoute()
  await Promise.all([loadOptions(), load()])
})

onBeforeUnmount(() => {
  observer?.disconnect()
  document.removeEventListener('mousedown', onDocumentMouseDown)
  document.removeEventListener('keydown', onDocumentKeydown)
})
</script>

<style scoped lang="scss">
@use '../styles/mixins' as *;

.chips {
  display: flex;
  min-width: 0;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.chip-label {
  overflow: hidden;
  text-overflow: ellipsis;
}

.bar-end {
  display: flex;
  margin-left: auto;
  align-items: center;
  gap: 8px 14px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.result {
  font-size: var(--text-sm);

  b {
    color: var(--text);
    font-weight: 600;
  }
}

.movie-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 16px;
}

.load-more,
.load-end {
  display: flex;
  min-height: 48px;
  align-items: center;
  justify-content: center;
  gap: 10px;
  margin: 8px 0;
  color: var(--muted);
  font-size: var(--text-sm);
}

.load-error {
  color: var(--danger);
}

.empty-actions {
  display: flex;
  gap: 8px;
}

@include mobile {
  .movie-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 10px;
  }

  .bar-end {
    margin-left: 0;
  }
}
</style>

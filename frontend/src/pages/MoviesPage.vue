<template>
  <section class="page">
    <div class="page-head">
      <div>
        <h1>影片库</h1>
        <p>浏览、筛选并管理已收录的影片，支持刮削、翻译、字幕与播放</p>
      </div>
      <div class="page-actions">
        <button type="button" class="replica-btn" :disabled="loading" @click="load">
          <Icon name="refresh" :size="14" />
          刷新
        </button>
        <button v-if="auth.isAdmin" type="button" class="replica-btn primary" @click="openCreate">
          <Icon name="plus" :size="14" />
          添加影片
        </button>
      </div>
    </div>

    <div class="toolbar">
      <button
        type="button"
        class="tool"
        :class="{ on: filterCount > 0 || filterOpen }"
        @click="filterOpen = true"
      >
        <Icon name="filter" :size="14" />
        筛选 / 排序
        <b v-if="filterCount">{{ filterCount }}</b>
      </button>

      <div v-if="activeChips.length" class="chips">
        <button
          v-for="chip in activeChips"
          :key="chip.key"
          type="button"
          class="chip"
          :title="`移除筛选：${chip.label}`"
          @click="removeChip(chip.key)"
        >
          <Icon :name="chip.icon" :size="13" />
          <span class="chip-label">{{ chip.label }}</span>
          <Icon name="close" :size="12" />
        </button>
      </div>

      <div class="bar-end">
        <span v-if="filters.query" class="result">
          搜索「{{ filters.query }}」· <b>{{ total }}</b> 个结果
        </span>
        <span v-else class="result">共 <b>{{ total }}</b> 部影片</span>
      </div>
    </div>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载影片…</p>
    </div>

    <div v-else-if="error" class="error-state">
      <span><Icon name="alert" :size="24" /></span>
      <p>影片加载失败</p>
      <small>{{ error }}</small>
      <button type="button" class="replica-btn primary" @click="load">重试</button>
    </div>

    <template v-else-if="items.length">
      <div class="movie-grid">
        <MovieCard
          v-for="movie in items"
          :key="movie.id"
          :movie="movie"
          :admin="auth.isAdmin"
          @open="openDetail"
          @edit="openEdit"
          @play="openPlayer"
        />
      </div>

      <div class="pagination">
        <button
          type="button"
          class="replica-btn"
          :disabled="page <= 1 || loading"
          @click="goPage(page - 1)"
        >
          <Icon name="chevronLeft" :size="14" />
          上一页
        </button>
        <span class="page-info">第 {{ page }} / {{ totalPages }} 页</span>
        <button
          type="button"
          class="replica-btn"
          :disabled="page >= totalPages || loading"
          @click="goPage(page + 1)"
        >
          下一页
          <Icon name="chevronRight" :size="14" />
        </button>
      </div>
    </template>

    <div v-else class="empty-state">
      <span><Icon name="search" :size="26" /></span>
      <h3>没有符合条件的影片</h3>
      <p>尝试调整搜索关键词或清空筛选条件{{ auth.isAdmin ? '，也可以手动添加影片' : '' }}。</p>
      <div class="empty-actions">
        <button type="button" class="replica-btn" @click="resetAll">清空条件</button>
        <button v-if="auth.isAdmin" type="button" class="replica-btn primary" @click="openCreate">
          <Icon name="plus" :size="14" />
          添加影片
        </button>
      </div>
    </div>

    <FilterDialog
      :open="filterOpen"
      :filters="filters"
      :libraries="libraries"
      :categories="categories"
      :actors="actors"
      @close="filterOpen = false"
      @apply="applyFilters"
    />

    <MovieDetailDialog
      :open="Boolean(detailMovie)"
      :movie="detailMovie"
      @close="detailMovie = null"
      @edit="openEdit"
      @play="openPlayer"
      @updated="onDetailUpdated"
      @deleted="onDeleted"
    />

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
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import FilterDialog from '../components/FilterDialog.vue'
import Icon from '../components/Icon.vue'
import MovieCard from '../components/MovieCard.vue'
import MovieDetailDialog from '../components/MovieDetailDialog.vue'
import MovieFormDialog from '../components/MovieFormDialog.vue'
import PlayerDialog from '../components/PlayerDialog.vue'
import { actorsApi, categoriesApi, librariesApi, moviesApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Actor, Category, Library, Movie, MovieFilters } from '../types'

const auth = useAuthStore()
const ui = useUiStore()
const route = useRoute()

const pageSize = 18
const items = ref<Movie[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(true)
const error = ref('')
const libraries = ref<Library[]>([])
const categories = ref<Category[]>([])
const actors = ref<Actor[]>([])
const filterOpen = ref(false)
const detailMovie = ref<Movie | null>(null)
const formOpen = ref(false)
const editingMovie = ref<Movie | null>(null)
const playerMovie = ref<Movie | null>(null)
const playerMode = ref<'direct' | 'transcode'>('direct')

const filters = reactive<MovieFilters>({
  query: '',
  library_id: 0,
  category_id: 0,
  actor_id: 0,
  country: '',
  scraped: '',
  sort: 'added',
  order: 'desc',
})

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

const filterCount = computed(() => {
  let count = 0
  if (filters.library_id) count++
  if (filters.category_id) count++
  if (filters.actor_id) count++
  if (filters.country.trim()) count++
  if (filters.scraped) count++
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
  if (filters.library_id) {
    const library = libraries.value.find((item) => item.id === filters.library_id)
    chips.push({ key: 'library_id', label: `媒体库：${library?.name ?? filters.library_id}`, icon: 'layers' })
  }
  if (filters.category_id) {
    const category = categories.value.find((item) => item.id === filters.category_id)
    chips.push({
      key: 'category_id',
      label: `分类：${category ? category.display_name || category.raw_name : filters.category_id}`,
      icon: 'tag',
    })
  }
  if (filters.actor_id) {
    const actor = actors.value.find((item) => item.id === filters.actor_id)
    chips.push({
      key: 'actor_id',
      label: `演员：${actor ? actor.name_cn || actor.name_original : filters.actor_id}`,
      icon: 'users',
    })
  }
  if (filters.country.trim()) {
    chips.push({ key: 'country', label: `国家：${filters.country.trim()}`, icon: 'globe' })
  }
  if (filters.scraped) {
    chips.push({ key: 'scraped', label: filters.scraped === 'yes' ? '已刮削' : '未刮削', icon: 'sparkles' })
  }
  return chips
})

function syncQueryFromRoute() {
  const query = route.query.query
  filters.query = typeof query === 'string' ? query : ''
}

async function loadOptions() {
  try {
    const [libraryResult, categoryResult, actorResult] = await Promise.all([
      librariesApi.list(),
      categoriesApi.list(),
      actorsApi.list(),
    ])
    libraries.value = libraryResult.items
    categories.value = categoryResult.items
    actors.value = actorResult.items
  } catch {
    // 筛选选项加载失败不影响主列表展示
  }
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const params: Record<string, string | number> = {
      page: page.value,
      page_size: pageSize,
      sort: filters.sort,
      order: filters.order,
    }
    if (filters.query.trim()) params.query = filters.query.trim()
    if (filters.library_id) params.library_id = filters.library_id
    if (filters.category_id) params.category_id = filters.category_id
    if (filters.actor_id) params.actor_id = filters.actor_id
    if (filters.country.trim()) params.country = filters.country.trim()
    if (filters.scraped) params.scraped = filters.scraped
    const result = await moviesApi.list(params)
    items.value = result.items
    total.value = result.total
    if (page.value > totalPages.value && total.value > 0) {
      page.value = totalPages.value
      await load()
      return
    }
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

watch(
  () => route.query.query,
  () => {
    syncQueryFromRoute()
    page.value = 1
    void load()
  },
)

function applyFilters(next: MovieFilters) {
  Object.assign(filters, next)
  page.value = 1
  void load()
}

function removeChip(key: keyof MovieFilters) {
  if (key === 'query') filters.query = ''
  else if (key === 'library_id' || key === 'category_id' || key === 'actor_id') filters[key] = 0
  else if (key === 'country') filters.country = ''
  else if (key === 'scraped') filters.scraped = ''
  page.value = 1
  void load()
}

function resetAll() {
  Object.assign(filters, {
    query: '',
    library_id: 0,
    category_id: 0,
    actor_id: 0,
    country: '',
    scraped: '',
    sort: 'added',
    order: 'desc',
  } satisfies MovieFilters)
  page.value = 1
  void load()
}

function goPage(target: number) {
  if (target < 1 || target > totalPages.value) return
  page.value = target
  void load()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

async function openDetail(movie: Movie) {
  detailMovie.value = movie
  try {
    const full = await moviesApi.get(movie.id)
    if (detailMovie.value?.id === movie.id) detailMovie.value = full
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

function openCreate() {
  editingMovie.value = null
  formOpen.value = true
}

function openEdit(movie: Movie) {
  editingMovie.value = movie
  formOpen.value = true
  detailMovie.value = null
}

function closeForm() {
  formOpen.value = false
  editingMovie.value = null
}

async function onSaved(movie: Movie) {
  const wasEditing = Boolean(editingMovie.value)
  closeForm()
  ui.pushToast(wasEditing ? '影片已更新' : '影片已创建')
  await loadOptions()
  await load()
  if (movie) void openDetail(movie)
}

function onDetailUpdated(movie: Movie) {
  detailMovie.value = movie
  const index = items.value.findIndex((item) => item.id === movie.id)
  if (index >= 0) items.value[index] = movie
}

async function onDeleted(id: number) {
  detailMovie.value = null
  items.value = items.value.filter((item) => item.id !== id)
  total.value = Math.max(0, total.value - 1)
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

onMounted(async () => {
  syncQueryFromRoute()
  await Promise.all([loadOptions(), load()])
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
  max-width: 180px;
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

.empty-actions {
  display: flex;
  gap: 8px;
}

@include mobile {
  .movie-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 10px;
  }

  .chip-label {
    max-width: 140px;
  }

  .bar-end {
    margin-left: 0;
  }
}
</style>

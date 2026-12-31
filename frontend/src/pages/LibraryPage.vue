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
        <span class="result"
          >{{ library?.name || '媒体库' }} · 共 <b>{{ total }}</b>
          {{ library?.media_type === 'tv' ? '部剧集' : '部影片' }}</span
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
      <p>正在加载媒体库…</p>
    </div>

    <div v-else-if="error" class="error-state">
      <span><Icon name="alert" :size="24" /></span>
      <p>媒体库加载失败</p>
      <small>{{ error }}</small>
      <GkButton type="button" class="replica-btn primary" @click="load">重试</GkButton>
    </div>

    <template v-else-if="library?.media_type === 'tv' && seriesItems.length">
      <div class="media-grid">
        <SeriesCard
          v-for="item in seriesItems"
          :key="`series-${item.id}`"
          :series="item"
          @updated="replaceSeriesItem"
        />
      </div>
      <div class="pagination">
        <GkButton
          type="button"
          class="replica-btn"
          :disabled="page <= 1 || loading"
          @click="goPage(page - 1)"
        >
          <Icon name="chevronLeft" :size="14" /> 上一页
        </GkButton>
        <span class="page-info">第 {{ page }} / {{ totalPages }} 页</span>
        <GkButton
          type="button"
          class="replica-btn"
          :disabled="page >= totalPages || loading"
          @click="goPage(page + 1)"
        >
          下一页 <Icon name="chevronRight" :size="14" />
        </GkButton>
      </div>
    </template>

    <template v-else-if="library && library.media_type !== 'tv' && movieItems.length">
      <div class="media-grid">
        <MovieCard v-for="movie in movieItems" :key="`movie-${movie.id}`" :movie="movie" />
      </div>
      <div class="pagination">
        <GkButton
          type="button"
          class="replica-btn"
          :disabled="page <= 1 || loading"
          @click="goPage(page - 1)"
        >
          <Icon name="chevronLeft" :size="14" /> 上一页
        </GkButton>
        <span class="page-info">第 {{ page }} / {{ totalPages }} 页</span>
        <GkButton
          type="button"
          class="replica-btn"
          :disabled="page >= totalPages || loading"
          @click="goPage(page + 1)"
        >
          下一页 <Icon name="chevronRight" :size="14" />
        </GkButton>
      </div>
    </template>

    <div v-else class="empty-state">
      <span><Icon name="search" :size="26" /></span>
      <h3>{{ library ? '媒体库中还没有内容' : '请选择媒体库' }}</h3>
      <p>{{ library ? '扫描媒体库后，影片和剧集会显示在这里。' : '请从侧边栏选择一个媒体库。' }}</p>
      <GkButton v-if="filterCount" type="button" class="replica-btn" @click="resetAll">
        清空筛选
      </GkButton>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import GkButton from '../components/geek-ui/GkButton.vue'
import Icon from '../components/Icon.vue'
import MovieCard from '../components/MovieCard.vue'
import SeriesCard from '../components/SeriesCard.vue'
import MovieFilterPanel from '../components/MovieFilterPanel.vue'
import MovieSortMenu from '../components/MovieSortMenu.vue'
import { categoriesApi, librariesApi, moviesApi, seriesApi } from '../services/api'
import type { Category, Library, Movie, MovieFilters, Series } from '../types'

const route = useRoute()
const pageSize = 18
const library = ref<Library | null>(null)
const movieItems = ref<Movie[]>([])
const seriesItems = ref<Series[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const error = ref('')
const categories = ref<Category[]>([])
const facets = reactive({ countries: [] as string[], years: [] as string[] })
const filterOpen = ref(false)
const filterBtnRef = ref<HTMLButtonElement | null>(null)
const filterPanelRef = ref<InstanceType<typeof MovieFilterPanel> | null>(null)
const sort = ref('added')
const order = ref<'asc' | 'desc'>('desc')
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
let loadVersion = 0

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

async function loadOptions() {
  try {
    const [categoryResult, facetResult] = await Promise.all([
      categoriesApi.list(),
      moviesApi.facets(),
    ])
    categories.value = categoryResult.items
    facets.countries = facetResult.countries
    facets.years = facetResult.years
  } catch {
    // 筛选选项加载失败不影响媒体库内容展示。
  }
}

const filterCount = computed(
  () =>
    Number(Boolean(filters.category_id)) +
    Number(Boolean(filters.resolution)) +
    Number(Boolean(filters.video_range)) +
    Number(Boolean(filters.audio_spec)) +
    Number(Boolean(filters.country)) +
    Number(Boolean(filters.year)) +
    Number(Boolean(filters.watched)) +
    Number(Boolean(filters.favorite)),
)

const activeChips = computed(() => {
  const chips: { key: keyof MovieFilters; label: string; icon: string }[] = []
  if (filters.query) chips.push({ key: 'query', label: `搜索：${filters.query}`, icon: 'search' })
  if (filters.category_id) {
    const category = categories.value.find((item) => item.id === filters.category_id)
    chips.push({
      key: 'category_id',
      label: `类型：${category ? category.display_name || category.raw_name : filters.category_id}`,
      icon: 'tag',
    })
  }
  if (filters.resolution)
    chips.push({ key: 'resolution', label: `分辨率：${filters.resolution}`, icon: 'monitor' })
  if (filters.video_range)
    chips.push({ key: 'video_range', label: `动态范围：${filters.video_range}`, icon: 'sparkles' })
  if (filters.audio_spec)
    chips.push({ key: 'audio_spec', label: `音频：${filters.audio_spec}`, icon: 'music' })
  if (filters.country)
    chips.push({ key: 'country', label: `国家：${filters.country}`, icon: 'globe' })
  if (filters.year) chips.push({ key: 'year', label: `年份：${filters.year}`, icon: 'calendar' })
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

async function load() {
  const version = ++loadVersion
  const id = Number(route.query.library_id)
  page.value = Math.max(1, page.value)
  loading.value = true
  error.value = ''
  movieItems.value = []
  seriesItems.value = []
  total.value = 0

  try {
    if (!Number.isSafeInteger(id) || id <= 0) {
      library.value = null
      error.value = '媒体库 ID 无效'
      return
    }
    const result = await librariesApi.list()
    const selected = result.items.find((item) => item.id === id)
    if (!selected) {
      library.value = null
      error.value = '媒体库不存在或无权访问'
      return
    }
    library.value = selected

    const params: Record<string, string | number> = {
      library_id: id,
      page: page.value,
      page_size: pageSize,
      sort: sort.value,
      order: order.value,
    }
    if (filters.query.trim()) params.query = filters.query.trim()
    if (filters.category_id) params.category_id = filters.category_id
    if (filters.resolution) params.resolution = filters.resolution
    if (filters.video_range) params.video_range = filters.video_range
    if (filters.audio_spec) params.audio_spec = filters.audio_spec
    if (filters.country.trim()) params.country = filters.country.trim()
    if (filters.year) params.year = filters.year
    if (filters.watched) params.watched = filters.watched
    if (filters.favorite) params.favorite = filters.favorite

    if (selected.media_type === 'tv') {
      const response = await seriesApi.list(params)
      if (version !== loadVersion) return
      seriesItems.value = response.items
      total.value = response.total
    } else {
      const response = await moviesApi.list({ ...params, media_type: 'movie' })
      if (version !== loadVersion) return
      movieItems.value = response.items
      total.value = response.total
    }
  } catch (err) {
    if (version === loadVersion) error.value = (err as Error).message
  } finally {
    if (version === loadVersion) loading.value = false
  }
}

function goPage(target: number) {
  if (target < 1 || target > totalPages.value || target === page.value) return
  page.value = target
  void load()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function replaceSeriesItem(updated: Series) {
  const index = seriesItems.value.findIndex((item) => item.id === updated.id)
  if (index >= 0) seriesItems.value[index] = updated
}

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
  Object.assign(filters, { [key]: key === 'category_id' ? 0 : '' })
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

function onDocumentMouseDown(event: MouseEvent) {
  if (!filterOpen.value) return
  const target = event.target as Node | null
  if (!target || filterBtnRef.value?.contains(target)) return
  if (filterPanelRef.value?.$el?.contains(target)) return
  filterOpen.value = false
}

watch(
  () => route.query.library_id,
  () => {
    page.value = 1
    void load()
  },
  { immediate: true },
)

onMounted(() => {
  void loadOptions()
  document.addEventListener('mousedown', onDocumentMouseDown)
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onDocumentMouseDown)
})
</script>

<style scoped lang="scss">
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

.media-grid {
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

@media (width <= 760px) {
  .media-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }
}
</style>

<template>
  <section class="page collection-detail-page" :style="pageStyle">
    <div v-if="backdropUrl" class="page-backdrop" :style="pageBackdropStyle" aria-hidden="true" />
    <div class="detail-content">
      <div v-if="loading && !collection" class="loading-state">
        <span class="spinner" />
        <p>正在加载合集…</p>
      </div>

      <div v-else-if="error && !collection" class="error-state">
        <span><Icon name="alert" :size="24" /></span>
        <p>合集加载失败</p>
        <small>{{ error }}</small>
        <div class="error-actions">
          <GkButton type="button" class="replica-btn" @click="goBack">返回合集</GkButton>
          <GkButton type="button" class="replica-btn primary" @click="load">重试</GkButton>
        </div>
      </div>

      <template v-else-if="collection">
        <article class="panel detail-panel">
          <div class="hero">
            <div class="hero-inner">
              <div class="poster">
                <img v-if="posterUrl" :src="posterUrl" alt="" referrerpolicy="no-referrer" />
                <div v-else class="poster-ph">
                  <Icon name="collection" :size="36" />
                </div>
              </div>
              <div class="hero-info">
                <h2>{{ collection.name }}</h2>
                <p class="overview">{{ collection.overview || '暂无合集简介。' }}</p>
              </div>
            </div>
          </div>

          <div class="detail-body">
            <div v-if="movies.length" class="movie-grid">
              <MovieCard
                v-for="movie in movies"
                :key="movie.id"
                :movie="movie"
                :admin="auth.isAdmin"
                @edit="openEdit"
                @play="openPlayer"
                @updated="onUpdated"
              />
            </div>
            <div v-else class="empty-state">
              <span><Icon name="movie" :size="26" /></span>
              <h3>合集中暂无影片</h3>
            </div>
          </div>
        </article>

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
      </template>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import Icon from '../components/Icon.vue'
import GkButton from '../components/geek-ui/GkButton.vue'
import MovieCard from '../components/MovieCard.vue'
import MovieFormDialog from '../components/MovieFormDialog.vue'
import PlayerDialog from '../components/PlayerDialog.vue'
import { categoriesApi, collectionsApi, librariesApi, moviesApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Category, Collection, Library, Movie } from '../types'
import { mediaUrl } from '../utils/format'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const ui = useUiStore()

const collection = ref<Collection | null>(null)
const movies = ref<Movie[]>([])
const libraries = ref<Library[]>([])
const categories = ref<Category[]>([])
const loading = ref(true)
const error = ref('')
const formOpen = ref(false)
const editingMovie = ref<Movie | null>(null)
const playerMovie = ref<Movie | null>(null)
const playerMode = ref<'direct' | 'transcode'>('direct')

const collectionId = computed(() => Number(route.params.id))
const backdropUrl = computed(() => mediaUrl(collection.value?.backdrop))
const posterUrl = computed(() => mediaUrl(collection.value?.poster))
const backdropRatio = ref(16 / 9)
watch(
  backdropUrl,
  (url) => {
    backdropRatio.value = 16 / 9
    if (!url) return
    const probe = new Image()
    probe.onload = () => {
      if (backdropUrl.value === url && probe.naturalWidth > 0 && probe.naturalHeight > 0) {
        backdropRatio.value = probe.naturalWidth / probe.naturalHeight
      }
    }
    probe.src = url
  },
  { immediate: true },
)
const pageStyle = computed(() => ({ '--backdrop-ratio': String(backdropRatio.value) }))
const pageBackdropStyle = computed(() => {
  const url = backdropUrl.value
  if (!url) return {}
  return {
    backgroundImage: `linear-gradient(180deg, rgba(15,16,19,0.15) 0%, rgba(15,16,19,0.35) 35%, rgba(15,16,19,0.78) 65%, rgba(15,16,19,0.96) 90%, var(--bg) 100%), url("${url}")`,
  }
})
const sourceLabel = computed(() => {
  const source = collection.value?.source
  if (source === 'tmdb') return 'TheMovieDB'
  return source || '自动归类'
})

async function load() {
  const id = collectionId.value
  if (!id || Number.isNaN(id)) {
    collection.value = null
    error.value = '无效的合集 ID'
    loading.value = false
    return
  }
  loading.value = true
  error.value = ''
  try {
    const result = await collectionsApi.get(id)
    if (collectionId.value !== id) return
    collection.value = result.collection
    movies.value = result.movies
    document.title = `${result.collection.name} · Atana`
  } catch (err) {
    if (collectionId.value === id) error.value = (err as Error).message
  } finally {
    if (collectionId.value === id) loading.value = false
  }
}

async function loadOptions() {
  try {
    const [libraryResult, categoryResult] = await Promise.all([
      librariesApi.list(),
      categoriesApi.list(),
    ])
    libraries.value = libraryResult.items
    categories.value = categoryResult.items
  } catch {
    // 编辑选项加载失败不影响合集展示
  }
}

function goBack() {
  if (window.history.state?.back) router.back()
  else void router.push('/collections')
}

function onUpdated(movie: Movie) {
  const index = movies.value.findIndex((item) => item.id === movie.id)
  if (index >= 0) movies.value[index] = movie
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

watch(
  collectionId,
  () => {
    collection.value = null
    movies.value = []
    void load()
  },
  { immediate: true },
)

onBeforeRouteLeave(() => ui.setHeaderBackVisible(false))
onMounted(() => {
  ui.setHeaderBackVisible(true)
  void loadOptions()
})
</script>

<style scoped lang="scss">
@use '../styles/detail-pages' as *;

.page {
  @include detail-shell;
}
.page-backdrop {
  @include backdrop;
}
.detail-content {
  @include detail-content;
}
.error-actions {
  @include error-actions;
}
.detail-panel {
  @include detail-panel;
}
.hero {
  @include hero;
}
.hero-inner {
  @include hero-inner;
}
.poster {
  @include poster;
}
.hero-info {
  @include hero-info(var(--text-base));
}
.badges {
  @include badges;
}
.hero-actions {
  @include actions;
}
.detail-body {
  @include body;
}
.block {
  @include block;
}

.movie-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 16px;
}
@media (width <= 760px) {
  .hero-inner {
    flex-direction: column;
  }
  .poster {
    width: 132px;
  }
  .detail-body {
    padding: 16px;
  }
  .movie-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 10px;
  }
}
</style>

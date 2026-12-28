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
          <button type="button" class="replica-btn" @click="goBack">返回合集</button>
          <button type="button" class="replica-btn primary" @click="load">重试</button>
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
              />
            </div>
            <div v-else class="empty-state">
              <span><Icon name="film" :size="26" /></span>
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
import { useRoute, useRouter } from 'vue-router'
import Icon from '../components/Icon.vue'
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

onMounted(() => {
  void loadOptions()
})
</script>

<style scoped lang="scss">
.collection-detail-page {
  position: relative;
  min-height: calc(100vh - var(--header-h));
  background: var(--bg);
  container-type: inline-size;
}

.page-backdrop {
  position: absolute;
  z-index: 0;
  top: calc(-1 * var(--header-h));
  right: 0;
  left: 0;
  height: auto;
  aspect-ratio: var(--backdrop-ratio, 1.7778);
  background-color: var(--panel);
  background-position: center top;
  background-repeat: no-repeat;
  background-size: cover;
  pointer-events: none;
}

.detail-content {
  position: relative;
  z-index: 1;
  display: flex;
  min-height: inherit;
  flex-direction: column;
  gap: 16px;
}

.error-actions {
  display: flex;
  gap: 8px;
}

.detail-panel {
  overflow: visible;
  border: 0;
  border-radius: 0;
  background: transparent;
}

.hero {
  position: relative;
  z-index: 2;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  min-height: calc((100vw - var(--side-w)) * 0.5625 - var(--header-h));
  min-height: calc(100cqw / var(--backdrop-ratio, 1.7778) - var(--header-h));
  padding: 32px clamp(20px, 4vw, 56px) 24px;
  background: transparent;
}

.hero-inner {
  display: flex;
  gap: 22px;
  align-items: flex-start;
}

.poster {
  width: 200px;
  flex: 0 0 auto;
  aspect-ratio: 0.7 / 1;
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 12px;
  background: rgb(18, 19, 23);
  box-shadow: 0 16px 40px rgba(0, 0, 0, 0.45);

  img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
}

.poster-ph {
  display: flex;
  height: 100%;
  align-items: center;
  justify-content: center;
  color: rgb(50, 52, 62);
  font-weight: 800;
  line-height: 1;
}

.hero-info {
  display: flex;
  min-width: 0;
  flex: 1 1 0%;
  flex-direction: column;
  gap: 8px;

  h2 {
    margin: 0;
    font-size: 1.625rem;
    line-height: 1.3;
  }

  .overview {
    margin: 4px 0 0;
    color: rgb(212, 214, 222);
    font-size: var(--text-base);
    line-height: 1.8;
    text-wrap: pretty;
  }
}

.badges {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.hero-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-start;
  gap: 8px;
  margin-top: 18px;
}

.detail-body {
  display: flex;
  flex-direction: column;
  gap: 20px;
  padding: 24px clamp(20px, 4vw, 56px) 56px;
  background: var(--bg);
}

.movie-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 16px;
}

@media (width <= 760px) {
  .hero {
    min-height: calc(100vw * 0.5625 - var(--header-h));
    min-height: calc(100cqw / var(--backdrop-ratio, 1.7778) - var(--header-h));
    padding: 20px 16px 18px;
  }

  .hero-actions {
    justify-content: stretch;

    > .replica-btn {
      flex: 1 1 0%;
    }
  }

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

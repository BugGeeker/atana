<template>
  <section class="page">
    <div class="page-head">
      <div>
        <h1>概览</h1>
        <p>媒体库、影片元数据、字幕与翻译服务的整体运行情况</p>
      </div>
      <div class="page-actions">
        <GkButton type="button" class="replica-btn" :disabled="loading" @click="load">
          <Icon name="refresh" :size="14" />
          刷新
        </GkButton>
        <RouterLink class="replica-btn primary" to="/movies">
          <Icon name="movie" :size="14" />
          进入影片库
        </RouterLink>
      </div>
    </div>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载概览数据…</p>
    </div>
    <div v-else-if="error" class="error-state">
      <span><Icon name="alert" :size="24" /></span>
      <p>{{ error }}</p>
      <GkButton type="button" class="replica-btn primary" @click="load">重试</GkButton>
    </div>
    <template v-else-if="stats">
      <div class="stats-grid">
        <article v-for="card in cards" :key="card.label" class="stat-card" :class="card.tone">
          <span class="stat-icon"><Icon :name="card.icon" :size="18" /></span>
          <div class="stat-text">
            <small>{{ card.label }}</small>
            <b>{{ card.value }}</b>
          </div>
        </article>
      </div>

      <div class="panel info-panel">
        <div class="info-main">
          <span class="info-icon"><Icon name="server" :size="18" /></span>
          <div>
            <b>服务运行状态</b>
            <p v-if="health">
              数据库 <code>{{ health.db }}</code> · 缓存 <code>{{ health.cache }}</code> · 队列
              <code>{{ health.queue }}</code>
            </p>
            <p v-else>无法获取健康检查信息</p>
          </div>
        </div>
        <GkTag v-if="health?.status === 'ok'" variant="success">
          <Icon name="check" :size="11" />
          运行正常
        </GkTag>
      </div>

      <div class="section-head">
        <h2>最近入库</h2>
        <span class="muted">共 {{ stats.recent.length }} 部影片</span>
      </div>

      <div v-if="stats.recent.length" class="movie-grid">
        <MovieCard
          v-for="movie in stats.recent"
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
        <h3>还没有影片</h3>
        <p>前往媒体库扫描本地文件，影片将自动入库。</p>
        <RouterLink class="replica-btn primary" to="/libraries">前往媒体库</RouterLink>
      </div>
    </template>

    <MovieFormDialog
      :open="formOpen"
      :movie="editingMovie"
      :libraries="libraries"
      :categories="categories"
      @close="formOpen = false"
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
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import Icon from '../components/Icon.vue'
import GkButton from '../components/geek-ui/GkButton.vue'
import GkTag from '../components/geek-ui/GkTag.vue'
import MovieCard from '../components/MovieCard.vue'
import MovieFormDialog from '../components/MovieFormDialog.vue'
import PlayerDialog from '../components/PlayerDialog.vue'
import { categoriesApi, librariesApi, systemApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Category, Health, Library, Movie, Stats } from '../types'

const auth = useAuthStore()
const ui = useUiStore()
const stats = ref<Stats | null>(null)
const health = ref<Health | null>(null)
const loading = ref(true)
const error = ref('')
const playerMovie = ref<Movie | null>(null)
const playerMode = ref<'direct' | 'transcode'>('direct')
const formOpen = ref(false)
const editingMovie = ref<Movie | null>(null)
const libraries = ref<Library[]>([])
const categories = ref<Category[]>([])

const cards = computed(() => {
  const value = stats.value
  if (!value) return []
  const totalVideos = value.movies + value.episodes
  return [
    { label: '影片总数', value: value.movies, icon: 'movie', tone: 'accent' },
    { label: '剧集', value: value.series, icon: 'monitor', tone: 'blue' },
    { label: '单集文件', value: value.episodes, icon: 'collection', tone: 'purple' },
    {
      label: '已刮削',
      value: Math.max(0, totalVideos - value.unscraped),
      icon: 'sparkles',
      tone: 'green',
    },
    { label: '未刮削', value: value.unscraped, icon: 'alert', tone: 'warn' },
    { label: '演员', value: value.actors, icon: 'users', tone: 'blue' },
    { label: '分类', value: value.categories, icon: 'tag', tone: 'purple' },
    { label: '合集', value: value.collections, icon: 'collection', tone: 'purple' },
    { label: '媒体库', value: value.libraries, icon: 'layers', tone: 'blue' },
    { label: '存储位置', value: value.storages, icon: 'drive', tone: 'default' },
    { label: '字幕', value: value.subtitles, icon: 'subtitles', tone: 'green' },
  ]
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [statsResult, healthResult, libraryResult, categoryResult] = await Promise.all([
      systemApi.stats(),
      systemApi.health(),
      librariesApi.list(),
      categoriesApi.list(),
    ])
    stats.value = statsResult
    health.value = healthResult
    libraries.value = libraryResult.items
    categories.value = categoryResult.items
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

function onUpdated(movie: Movie) {
  const current = stats.value
  if (!current) return
  const index = current.recent.findIndex((item) => item.id === movie.id)
  if (index >= 0) current.recent[index] = movie
}

function openEdit(movie: Movie) {
  editingMovie.value = movie
  formOpen.value = true
}

function openPlayer(movie: Movie, mode: 'direct' | 'transcode' = 'direct') {
  playerMode.value = mode
  playerMovie.value = { ...movie }
}

function onSaved(movie: Movie) {
  formOpen.value = false
  editingMovie.value = null
  ui.pushToast(`已保存「${movie.title}」`)
  void load()
}

onMounted(load)
</script>

<style scoped lang="scss">
.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 12px;
}

.stat-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--panel);
  transition: border-color 0.15s;

  &:hover {
    border-color: var(--line-strong);
  }

  .stat-icon {
    display: grid;
    width: 42px;
    height: 42px;
    flex: 0 0 auto;
    place-items: center;
    border-radius: 12px;
    background: var(--chip);
    color: var(--muted);
  }

  .stat-text {
    display: grid;
    gap: 1px;
    min-width: 0;

    small {
      color: var(--muted);
      font-size: var(--text-xs);
    }

    b {
      font-size: 1.375rem;
      font-weight: 700;
      font-variant-numeric: tabular-nums;
      line-height: 1.3;
    }
  }

  &.accent .stat-icon {
    background: var(--accent-soft);
    color: var(--accent);
  }

  &.green .stat-icon {
    background: var(--success-soft);
    color: var(--success);
  }

  &.warn .stat-icon {
    background: var(--warn-soft);
    color: var(--warn);
  }

  &.blue .stat-icon {
    background: var(--blue-soft);
    color: var(--blue);
  }

  &.purple .stat-icon {
    background: rgba(154, 124, 255, 0.16);
    color: rgb(177, 154, 255);
  }
}

.info-panel {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 16px;
}

.info-main {
  display: flex;
  align-items: center;
  gap: 12px;

  .info-icon {
    display: grid;
    width: 40px;
    height: 40px;
    place-items: center;
    border-radius: 11px;
    background: var(--blue-soft);
    color: var(--blue);
  }

  b {
    font-size: var(--text-sm);
  }

  p {
    margin: 2px 0 0;
    color: var(--muted);
    font-size: var(--text-xs);
  }

  code {
    padding: 1px 5px;
    border-radius: 4px;
    background: var(--chip);
    color: var(--text);
    font-family: var(--font-mono);
    font-size: var(--text-2xs);
  }
}

.section-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-top: 4px;

  h2 {
    margin: 0;
    font-size: 1.05rem;
  }
}

.muted {
  color: var(--muted);
  font-size: var(--text-xs);
}

.movie-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 16px;
}

@media (width <= 760px) {
  .movie-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 10px;
  }

  .stats-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>

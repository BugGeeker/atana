<template>
  <section class="page favorites-page">
    <nav class="tabs" aria-label="收藏类型">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        type="button"
        class="tab"
        :class="{ active: activeTab === tab.key }"
        :aria-selected="activeTab === tab.key"
        role="tab"
        @click="activeTab = tab.key"
      >
        {{ tab.label }} <span>{{ counts[tab.key] }}</span>
      </button>
    </nav>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载收藏…</p>
    </div>
    <div v-else-if="error" class="error-state">
      <span><Icon name="alert" :size="24" /></span>
      <p>收藏加载失败</p>
      <small>{{ error }}</small>
      <GkButton type="button" class="replica-btn primary" @click="load">重试</GkButton>
    </div>
    <template v-else>
      <div
        v-if="visibleMovies.length || visibleSeries.length || visibleActors.length"
        class="favorite-grid"
      >
        <RouterLink
          v-for="movie in visibleMovies"
          :key="`movie-${movie.id}`"
          class="media-card"
          :to="
            movie.media_type === 'tv'
              ? { name: 'episode-detail', params: { id: movie.id } }
              : { name: 'movie-detail', params: { id: movie.id } }
          "
        >
          <div class="poster">
            <img
              v-if="movie.cover"
              :src="mediaUrl(movie.cover)"
              :alt="movie.title"
              loading="lazy"
            />
            <Icon v-else name="movie" :size="28" />
            <span class="kind">{{ movie.media_type === 'tv' ? '剧集' : '电影' }}</span>
          </div>
          <div class="card-copy">
            <b>{{
              movie.media_type === 'tv' ? movie.episode_title || movie.title : movie.title
            }}</b><small>{{
              movie.media_type === 'tv'
                ? `第 ${movie.season_number} 季 · 第 ${movie.episode_number} 集`
                : movie.release_date || '电影'
            }}</small>
          </div>
        </RouterLink>

        <RouterLink
          v-for="item in visibleSeries"
          :key="`series-${item.id}`"
          class="media-card"
          :to="{ name: 'series-detail', params: { id: item.id } }"
        >
          <div class="poster">
            <img v-if="item.cover" :src="mediaUrl(item.cover)" :alt="item.title" loading="lazy" />
            <Icon v-else name="monitor" :size="28" />
            <span class="kind">电视剧</span>
          </div>
          <div class="card-copy">
            <b>{{ item.title }}</b><small
              >{{ item.season_count }} 季 · {{ item.episode_count }} 集</small
            >
          </div>
        </RouterLink>

        <article v-for="actor in visibleActors" :key="`actor-${actor.id}`" class="actor-card">
          <div class="actor-avatar">
            <img
              v-if="actor.avatar"
              :src="mediaUrl(actor.avatar)"
              :alt="actor.name_cn"
              loading="lazy"
            />
            <Icon v-else name="users" :size="24" />
          </div>
          <div class="card-copy">
            <b>{{ actor.name_cn || actor.name_original }}</b><small>{{
              actor.name_original || `${actor.movie_count} 部影片`
            }}</small>
          </div>
          <GkButton
            type="button"
            class="favorite-toggle"
            :title="'取消收藏演员'"
            aria-label="取消收藏演员"
            @click="unfavoriteActor(actor)"
          >
            <Icon name="heart" :size="17" :filled="true" />
          </GkButton>
        </article>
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
import { actorsApi, moviesApi, seriesApi } from '../services/api'
import type { Actor, Movie, Series } from '../types'
import { mediaUrl } from '../utils/format'

const tabs = [
  { key: 'all', label: '全部' },
  { key: 'movie', label: '电影' },
  { key: 'series', label: '电视剧' },
  { key: 'episode', label: '剧集' },
  { key: 'actor', label: '演员' },
] as const

type TabKey = (typeof tabs)[number]['key']
const activeTab = ref<TabKey>('all')
const movies = ref<Movie[]>([])
const series = ref<Series[]>([])
const actors = ref<Actor[]>([])
const loading = ref(true)
const error = ref('')
const movieItems = computed(() => movies.value.filter((item) => item.media_type !== 'tv'))
const episodeItems = computed(() => movies.value.filter((item) => item.media_type === 'tv'))
const counts = computed<Record<TabKey, number>>(() => ({
  all: movies.value.length + series.value.length + actors.value.length,
  movie: movieItems.value.length,
  series: series.value.length,
  episode: episodeItems.value.length,
  actor: actors.value.length,
}))
const total = computed(() => counts.value.all)
const activeLabel = computed(() => tabs.find((tab) => tab.key === activeTab.value)?.label || '')
const visibleMovies = computed(() =>
  activeTab.value === 'all' || activeTab.value === 'movie'
    ? movieItems.value
    : activeTab.value === 'episode'
      ? episodeItems.value
      : [],
)
const visibleSeries = computed(() =>
  activeTab.value === 'all' || activeTab.value === 'series' ? series.value : [],
)
const visibleActors = computed(() =>
  activeTab.value === 'all' || activeTab.value === 'actor' ? actors.value : [],
)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [movieResult, episodeResult, seriesResult, actorResult] = await Promise.all([
      moviesApi.list({ favorite: 'yes', media_type: 'movie', page: 1, page_size: 100 }),
      moviesApi.list({ favorite: 'yes', media_type: 'tv', page: 1, page_size: 100 }),
      seriesApi.list({ favorite: 'yes', page: 1, page_size: 100 }),
      actorsApi.list('', true),
    ])
    movies.value = [...movieResult.items, ...episodeResult.items]
    series.value = seriesResult.items
    actors.value = actorResult.items
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

async function unfavoriteActor(actor: Actor) {
  try {
    await actorsApi.setFavorite(actor.id, false)
    actors.value = actors.value.filter((item) => item.id !== actor.id)
  } catch (err) {
    error.value = (err as Error).message
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.favorites-page {
  display: grid;
  gap: 20px;
}
.page-heading {
  display: flex;
  align-items: end;
  justify-content: space-between;
  gap: 16px;
}
.page-heading h1 {
  margin: 0;
  font-size: var(--text-2xl);
}
.page-heading p {
  margin: 6px 0 0;
  color: var(--muted);
  font-size: var(--text-sm);
}
.total {
  color: var(--muted);
  font-size: var(--text-sm);
  white-space: nowrap;
}
.tabs {
  display: flex;
  gap: 6px;
  overflow-x: auto;
  border-bottom: 1px solid var(--line);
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
.favorite-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 18px 14px;
}
.media-card,
.actor-card {
  min-width: 0;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--panel);
  color: var(--text);
}
.media-card {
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
.actor-card {
  position: relative;
  display: flex;
  flex-direction: column;
}
.actor-avatar {
  display: grid;
  aspect-ratio: 2 / 3;
  place-items: center;
  overflow: hidden;
  background: var(--control);
  color: var(--muted);
}
.actor-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.favorite-toggle {
  position: absolute;
  top: 8px;
  right: 8px;
  display: grid;
  width: 34px;
  height: 34px;
  place-items: center;
  padding: 0;
  border: 0;
  border-radius: 50%;
  background: rgba(0, 0, 0, 0.65);
  color: var(--accent);
  cursor: pointer;
}
@media (max-width: 600px) {
  .favorite-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
  .page-heading h1 {
    font-size: var(--text-xl);
  }
}
</style>

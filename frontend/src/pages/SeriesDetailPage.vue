<template>
  <section class="page series-detail-page" :style="pageStyle">
    <div v-if="backdropUrl" class="page-backdrop" :style="pageBackdropStyle" aria-hidden="true" />
    <div class="detail-content">
      <div v-if="loading && !detail" class="loading-state">
        <span class="spinner" />
        <p>正在加载剧集详情…</p>
      </div>

      <div v-else-if="error && !detail" class="error-state">
        <span><Icon name="alert" :size="24" /></span>
        <p>剧集加载失败</p>
        <small>{{ error }}</small>
        <div class="error-actions">
          <button type="button" class="replica-btn" @click="goBack">返回</button>
          <button type="button" class="replica-btn primary" @click="load">重试</button>
        </div>
      </div>

      <article v-else-if="detail" class="panel detail-panel">
        <div class="hero">
          <div class="hero-inner">
            <div class="poster">
              <img v-if="coverUrl" :src="coverUrl" alt="" referrerpolicy="no-referrer" />
              <div v-else class="poster-ph">{{ avatarInitial(series.title) }}</div>
            </div>
            <div class="hero-info">
              <div class="badges">
                <span v-if="series.rating" class="badge gold">
                  <Icon name="star" :size="11" filled />
                  {{ series.rating.toFixed(1) }}
                </span>
                <span v-if="series.certification" class="badge">{{ series.certification }}</span>
                <span v-if="series.country" class="badge">{{ series.country }}</span>
                <span v-if="series.first_air_date" class="badge">{{ series.first_air_date }}</span>
                <span class="badge"
                  >{{ series.season_count }} 季 · {{ series.episode_count }} 集</span
                >
              </div>
              <img v-if="logoUrl" class="logo" :src="logoUrl" alt="" referrerpolicy="no-referrer" />
              <h2>{{ series.title }}</h2>
              <p
                v-if="series.original_title && series.original_title !== series.title"
                class="original"
              >
                {{ series.original_title }}
              </p>
              <p class="overview">{{ series.overview || '暂无简介，可通过刮削补充剧集信息。' }}</p>
              <div class="cats">
                <span v-for="category in series.categories" :key="category.id" class="cat-chip">
                  {{ category.display_name || category.raw_name }}
                </span>
                <span v-if="!series.categories.length" class="muted">暂无分类</span>
              </div>
            </div>
          </div>

          <div class="hero-actions">
            <button
              v-if="firstEpisode"
              type="button"
              class="replica-btn primary"
              @click="play(firstEpisode)"
            >
              <Icon name="play" :size="13" filled />
              播放第一集
            </button>
            <button
              v-if="auth.isAdmin"
              type="button"
              class="replica-btn"
              :disabled="scraping"
              @click="scrape"
            >
              <Icon name="sparkles" :size="13" />
              {{ scraping ? '刮削中…' : '刮削剧集' }}
            </button>
            <button
              v-if="auth.isAdmin"
              type="button"
              class="replica-btn danger"
              @click="deleteOpen = true"
            >
              <Icon name="trash" :size="13" />
              删除
            </button>
          </div>
        </div>

        <div class="detail-body">
          <section class="block">
            <div class="season-tabs">
              <button
                v-for="season in detail.seasons"
                :key="season.season_number"
                type="button"
                class="season-tab"
                :class="{ on: season.season_number === activeSeason }"
                @click="activeSeason = season.season_number"
              >
                {{ season.title || `第 ${season.season_number} 季` }}
                <b>{{ season.episode_count }}</b>
              </button>
              <span v-if="!detail.seasons.length" class="muted">暂无单集文件</span>
            </div>

            <div class="episode-list">
              <div
                v-for="episode in activeEpisodes"
                :key="episode.id"
                class="episode-row"
                @click="openEpisode(episode)"
              >
                <span class="ep-no">{{ String(episode.episode_number).padStart(2, '0') }}</span>
                <div class="ep-main">
                  <b>{{ episode.episode_title || `第 ${episode.episode_number} 集` }}</b>
                  <small>{{ episode.overview || '暂无单集简介' }}</small>
                </div>
                <span class="ep-meta">
                  <span v-if="episode.release_date">{{ episode.release_date }}</span>
                  <span v-if="episode.resolution"> · {{ episode.resolution }}</span>
                </span>
                <div class="ep-actions" @click.stop>
                  <button
                    type="button"
                    class="replica-btn small icon-only"
                    :class="{ accent: episode.watched }"
                    :title="episode.watched ? '取消已观看标记' : '标记为已观看'"
                    @click="toggleWatched(episode)"
                  >
                    <Icon name="eye" :size="14" />
                  </button>
                  <button
                    type="button"
                    class="replica-btn small"
                    :disabled="!episode.has_file"
                    @click="play(episode)"
                  >
                    <Icon name="play" :size="12" filled />
                    播放
                  </button>
                </div>
              </div>
            </div>
          </section>

          <section v-if="series.actors.length" class="block">
            <h3>演职人员</h3>
            <div class="cast-grid">
              <div
                v-for="(actor, index) in series.actors"
                :key="`${actor.actor_id}-${index}`"
                class="cast-item"
              >
                <span class="cast-avatar">
                  <img
                    v-if="actor.avatar"
                    :src="mediaUrl(actor.avatar)"
                    alt=""
                    referrerpolicy="no-referrer"
                  />
                  <template v-else>{{
                    avatarInitial(actor.name_cn || actor.name_original)
                  }}</template>
                </span>
                <b class="cast-name">{{ actor.name_cn || actor.name_original }}</b>
                <span class="cast-role">{{
                  actor.character ? `饰 ${actor.character}` : actor.job || '演员'
                }}</span>
              </div>
            </div>
          </section>

          <p v-if="error" class="dialog-note error">{{ error }}</p>
        </div>
      </article>
    </div>

    <PlayerDialog
      :open="Boolean(playerMovie)"
      :movie="playerMovie"
      :initial-mode="playerMode"
      @close="playerMovie = null"
    />

    <ModalDialog :open="deleteOpen" title="删除剧集" @close="deleteOpen = false">
      <p class="dialog-note">
        将删除剧集「{{ series.title }}」及其 {{ series.episode_count }} 个单集记录，请选择处理方式：
      </p>
      <div class="delete-options">
        <label class="delete-option" :class="{ on: deleteMode === 'library' }">
          <input v-model="deleteMode" type="radio" value="library" />
          <span>
            <b>仅从媒体库移除</b>
            <small>保留存储中的视频文件，后续扫描不会重新导入</small>
          </span>
        </label>
        <label class="delete-option" :class="{ on: deleteMode === 'file' }">
          <input v-model="deleteMode" type="radio" value="file" />
          <span>
            <b>同时删除视频文件</b>
            <small>删除记录并从存储中移除全部单集文件，不可恢复</small>
          </span>
        </label>
      </div>
      <template #footer>
        <button type="button" class="replica-btn" :disabled="deleting" @click="deleteOpen = false">
          取消
        </button>
        <button
          type="button"
          class="replica-btn danger"
          :disabled="deleting"
          @click="confirmDelete"
        >
          {{ deleting ? '删除中…' : '确认删除' }}
        </button>
      </template>
    </ModalDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Icon from '../components/Icon.vue'
import ModalDialog from '../components/ModalDialog.vue'
import PlayerDialog from '../components/PlayerDialog.vue'
import { moviesApi, seriesApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Movie, Series, SeriesDetail } from '../types'
import { avatarInitial, mediaUrl } from '../utils/format'

const auth = useAuthStore()
const ui = useUiStore()
const route = useRoute()
const router = useRouter()

const detail = ref<SeriesDetail | null>(null)
const loading = ref(true)
const error = ref('')
const activeSeason = ref(0)
const scraping = ref(false)
const playerMovie = ref<Movie | null>(null)
const playerMode = ref<'direct' | 'transcode'>('direct')
const deleteOpen = ref(false)
const deleteMode = ref<'library' | 'file'>('library')
const deleting = ref(false)

// 详情主体在 v-else-if="detail" 内渲染，此时 series 一定存在。
const series = computed<Series>(() => (detail.value as SeriesDetail).series)
const activeEpisodes = computed(() => {
  const current = detail.value?.seasons.find(
    (season) => season.season_number === activeSeason.value,
  )
  return current?.episodes ?? []
})
const firstEpisode = computed(() => detail.value?.seasons[0]?.episodes[0] ?? null)
const coverUrl = computed(() => mediaUrl(detail.value?.series.cover))
const logoUrl = computed(() => mediaUrl(detail.value?.series.logo))
const backdropUrl = computed(() => mediaUrl(detail.value?.series.backdrop))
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

async function load() {
  loading.value = true
  error.value = ''
  const id = Number(route.params.id)
  try {
    const result = await seriesApi.get(id)
    detail.value = result
    if (!result.seasons.some((season) => season.season_number === activeSeason.value)) {
      activeSeason.value = result.seasons[0]?.season_number ?? 0
    }
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

function goBack() {
  void router.push('/series')
}

async function play(episode: Movie) {
  playerMode.value = 'direct'
  playerMovie.value = episode
  try {
    const full = await moviesApi.get(episode.id)
    if (playerMovie.value?.id === episode.id) playerMovie.value = full
  } catch {
    // 播放时使用列表中的单集数据即可
  }
}

function openEpisode(episode: Movie) {
  void router.push({ name: 'episode-detail', params: { id: episode.id } })
}

async function toggleWatched(episode: Movie) {
  try {
    const updated = await moviesApi.setWatched(episode.id, !episode.watched)
    const target = activeEpisodes.value.find((item) => item.id === episode.id)
    if (target) target.watched = updated.watched
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

async function scrape() {
  if (!detail.value || scraping.value) return
  scraping.value = true
  try {
    await seriesApi.scrape(detail.value.series.id)
    ui.pushToast('剧集刮削完成')
    await load()
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    scraping.value = false
  }
}

async function confirmDelete() {
  if (!detail.value || deleting.value) return
  deleting.value = true
  try {
    const result = await seriesApi.remove(detail.value.series.id, deleteMode.value === 'file')
    deleteOpen.value = false
    ui.pushToast(
      deleteMode.value === 'file'
        ? `已删除 ${result.episodes} 个单集及视频文件`
        : `已从媒体库移除 ${result.episodes} 个单集`,
    )
    void router.replace('/series')
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    deleting.value = false
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
@use '../styles/mixins' as *;

.series-detail-page {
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
  font-size: 2.5rem;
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

  .original {
    margin: 0;
    color: var(--muted);
    font-size: var(--text-sm);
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

.logo {
  max-width: 220px;
  max-height: 56px;
  object-fit: contain;
  align-self: flex-start;
}

.cats {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 4px;
}

.cat-chip {
  padding: 3px 10px;
  border-radius: 999px;
  background: var(--chip);
  color: var(--text);
  font-size: var(--text-xs);
}

.muted {
  color: var(--muted);
  font-size: var(--text-xs);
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

.block {
  display: flex;
  flex-direction: column;
  gap: 10px;

  h3 {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0;
    font-size: var(--text-base);
  }
}

.season-tabs {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--line);
}

.season-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: transparent;
  color: var(--muted);
  cursor: pointer;
  font-size: var(--text-sm);
  transition:
    border-color 0.15s,
    color 0.15s;

  b {
    font-variant-numeric: tabular-nums;
    font-weight: 600;
  }

  &:hover {
    border-color: var(--line-strong);
    color: var(--text);
  }

  &.on {
    border-color: var(--accent);
    color: var(--accent);
    background: var(--accent-soft);
  }
}

.episode-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.episode-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  cursor: pointer;
  transition: border-color 0.15s;

  &:hover {
    border-color: var(--line-strong);
  }

  .ep-no {
    width: 28px;
    flex: 0 0 auto;
    color: var(--muted);
    font-size: var(--text-sm);
    font-variant-numeric: tabular-nums;
    font-weight: 600;
  }

  .ep-main {
    display: flex;
    min-width: 0;
    flex: 1 1 auto;
    flex-direction: column;
    gap: 2px;

    b {
      font-size: var(--text-sm);
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    small {
      color: var(--muted);
      font-size: var(--text-xs);
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }

  .ep-meta {
    flex: 0 0 auto;
    color: var(--muted);
    font-size: var(--text-xs);
    font-variant-numeric: tabular-nums;
  }

  .ep-actions {
    display: flex;
    flex: 0 0 auto;
    align-items: center;
    gap: 6px;
  }
}

.cast-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  gap: 10px;
}

.cast-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  text-align: center;

  .cast-avatar {
    display: grid;
    width: 56px;
    height: 56px;
    place-items: center;
    overflow: hidden;
    border-radius: 50%;
    background: var(--chip);
    color: var(--muted);
    font-weight: 700;

    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
  }

  .cast-name {
    font-size: var(--text-xs);
  }

  .cast-role {
    color: var(--muted);
    font-size: var(--text-2xs);
  }
}

.delete-options {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 10px;
}

.delete-option {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  cursor: pointer;

  &.on {
    border-color: var(--accent);
    background: var(--accent-soft);
  }

  span {
    display: flex;
    flex-direction: column;
    gap: 2px;

    b {
      font-size: var(--text-sm);
    }

    small {
      color: var(--muted);
      font-size: var(--text-xs);
    }
  }
}

@include mobile {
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

  .episode-row {
    flex-wrap: wrap;
  }

  .detail-body {
    padding: 16px;
  }
}
</style>

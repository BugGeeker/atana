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
          <GkButton @click="goBack">返回</GkButton>
          <GkButton variant="primary" @click="load">重试</GkButton>
        </div>
      </div>

      <article v-else-if="detail" class="panel detail-panel">
        <div class="hero">
          <div class="hero-inner">
            <div class="poster">
              <img v-if="coverUrl" :src="coverUrl" alt="" referrerpolicy="no-referrer" />
              <div v-else class="poster-ph">{{ avatarInitial(detail.series.title) }}</div>
            </div>
            <div class="hero-info">
              <div class="badges">
                <GkTag v-if="detail.series.rating" variant="gold">
                  <Icon name="star" :size="11" filled />
                  {{ detail.series.rating.toFixed(1) }}
                </GkTag>
                <GkTag v-if="detail.series.certification">{{ detail.series.certification }}</GkTag>
                <GkTag v-if="detail.series.country">{{ detail.series.country }}</GkTag>
                <GkTag v-if="detail.series.first_air_date">{{
                  detail.series.first_air_date
                }}</GkTag>
                <GkTag
                  >{{ detail.series.season_count }} 季 · {{ detail.series.episode_count }} 集</GkTag
                >
              </div>
              <img v-if="logoUrl" class="logo" :src="logoUrl" alt="" referrerpolicy="no-referrer" />
              <h2>{{ detail.series.title }}</h2>
              <p
                v-if="
                  detail.series.original_title &&
                  detail.series.original_title !== detail.series.title
                "
                class="original"
              >
                {{ detail.series.original_title }}
              </p>
              <p class="overview">
                {{ detail.series.overview || '暂无简介，可通过刮削补充剧集信息。' }}
              </p>
              <div class="cats">
                <GkTag
                  v-for="category in detail.series.categories"
                  :key="category.id"
                  class="category-tag"
                >
                  {{ category.display_name || category.raw_name }}
                </GkTag>
                <span v-if="!detail.series.categories.length" class="muted">暂无分类</span>
              </div>
            </div>
          </div>

          <div class="hero-actions">
            <GkButton
              v-if="firstEpisode"
              variant="primary"
              size="large"
              shape="round"
              class="play-btn"
              @click="resumeEpisode && play(resumeEpisode)"
            >
              <template #icon><Icon name="playerPlayFilled" :size="24" filled /></template>
              {{ playButtonLabel }}
            </GkButton>
            <GkButton
              :variant="detail.series.watched ? 'accent' : 'default'"
              shape="circle"
              size="large"
              :title="detail.series.watched ? '取消已观看' : '标记为已观看'"
              :aria-pressed="detail.series.watched"
              :disabled="stateSaving"
              @click="toggleSeriesWatched"
            >
              <template #icon><Icon name="eye" :size="24" /></template>
            </GkButton>
            <GkButton
              :variant="detail.series.favorite ? 'accent' : 'default'"
              shape="circle"
              size="large"
              :title="detail.series.favorite ? '取消收藏' : '收藏'"
              :aria-pressed="detail.series.favorite"
              :disabled="stateSaving"
              @click="toggleSeriesFavorite"
            >
              <template #icon
                ><Icon name="heart" :size="24" :filled="detail.series.favorite"
              /></template>
            </GkButton>
            <GkDropdownMenu :items="moreMenuItems" placement="left" @select="onMoreMenuSelect">
              <template #trigger>
                <GkButton shape="circle" size="large" aria-haspopup="menu">
                  <template #icon><Icon name="dots" :size="24" /></template>
                </GkButton>
              </template>
              <template #item="{ item }">
                <Icon :name="item.value as string" :size="18" />
                <span class="gk-menu-label">{{ item.label }}</span>
              </template>
            </GkDropdownMenu>
          </div>
        </div>

        <div class="detail-body">
          <section class="block">
            <div class="season-tabs">
              <GkButton
                v-for="season in detail.seasons"
                :key="season.season_number"
                size="small"
                :variant="season.season_number === activeSeason ? 'accent' : 'default'"
                class="season-tab"
                :class="{ on: season.season_number === activeSeason }"
                @click="activeSeason = season.season_number"
              >
                {{ season.title || `第 ${season.season_number} 季` }}
                <b>{{ season.episode_count }}</b>
              </GkButton>
              <span v-if="!detail.seasons.length" class="muted">暂无单集文件</span>
            </div>

            <div class="episode-list">
              <div
                v-for="episode in activeEpisodes"
                :key="episode.id"
                class="episode-row"
                @click="openEpisode(episode)"
              >
                <div class="episode-cover">
                  <img
                    v-if="episode.cover"
                    :src="mediaUrl(episode.cover)"
                    :alt="episode.episode_title || `第 ${episode.episode_number} 集`"
                    referrerpolicy="no-referrer"
                  />
                  <Icon v-else name="movie" :size="20" />
                </div>
                <div class="ep-main">
                  <span class="release-date" v-if="episode.release_date">{{
                    episode.release_date
                  }}</span>
                  <b>第 {{ episode.episode_number }} 集 {{ episode.episode_title }}</b>
                  <small>{{ episode.overview }}</small>
                </div>
                <div class="ep-actions" @click.stop>
                  <GkButton
                    size="small"
                    shape="circle"
                    :variant="episode.watched ? 'accent' : 'default'"
                    :aria-label="episode.watched ? '取消已观看' : '标记为已观看'"
                    :title="episode.watched ? '取消已观看' : '标记为已观看'"
                    @click="toggleWatched(episode)"
                  >
                    <template #icon><Icon name="eye" :size="14" /></template>
                  </GkButton>
                  <GkButton
                    size="small"
                    shape="circle"
                    :variant="episode.favorite ? 'accent' : 'default'"
                    :aria-label="episode.favorite ? '取消收藏' : '收藏'"
                    :title="episode.favorite ? '取消收藏' : '收藏'"
                    @click="toggleFavorite(episode)"
                  >
                    <template #icon
                      ><Icon name="heart" :size="14" :filled="episode.favorite"
                    /></template>
                  </GkButton>
                  <GkButton
                    size="small"
                    shape="circle"
                    :disabled="!episode.has_file"
                    @click="play(episode)"
                  >
                    <template #icon><Icon name="playerPlayFilled" :size="14" filled /></template>
                  </GkButton>
                </div>
              </div>
            </div>
          </section>

          <section v-if="detail.series.actors.length" class="block">
            <h3>演职人员</h3>
            <div class="cast-grid">
              <ActorCard
                v-for="(actor, index) in detail.series.actors"
                :key="`${actor.actor_id}-${index}`"
                :actor="actor"
                size="small"
              />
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

    <SeriesFormDialog
      :open="formOpen"
      :series="detail?.series ?? null"
      :categories="categories"
      @close="formOpen = false"
      @saved="onSaved"
    />

    <GkDialog :open="deleteOpen" title="删除剧集" @close="deleteOpen = false">
      <p class="dialog-note">
        将删除剧集「{{ detail?.series.title }}」及其
        {{ detail?.series.episode_count }} 个单集记录，请选择处理方式：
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
        <GkButton :disabled="deleting" @click="deleteOpen = false">取消</GkButton>
        <GkButton variant="danger" :disabled="deleting" @click="confirmDelete">
          {{ deleting ? '删除中…' : '确认删除' }}
        </GkButton>
      </template>
    </GkDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import Icon from '../components/Icon.vue'
import GkButton from '../components/geek-ui/GkButton.vue'
import GkTag from '../components/geek-ui/GkTag.vue'
import GkDropdownMenu, { type GkDropdownItem } from '../components/geek-ui/GkDropdownMenu.vue'
import GkDialog from '../components/geek-ui/GkDialog.vue'
import ActorCard from '../components/ActorCard.vue'
import PlayerDialog from '../components/PlayerDialog.vue'
import SeriesFormDialog from '../components/SeriesFormDialog.vue'
import { categoriesApi, moviesApi, seriesApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Category, Movie, Series, SeriesDetail } from '../types'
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
const stateSaving = ref(false)
const moreMenuItems = computed<GkDropdownItem[]>(() => [
  ...(auth.isAdmin ? [{ label: '刮削', value: 'sparkles' }] : []),
  ...(auth.isAdmin
    ? [
        { divider: true },
        { label: '编辑', value: 'edit' },
        { label: '删除', value: 'trash', danger: true },
      ]
    : []),
])
const playerMovie = ref<Movie | null>(null)
const playerMode = ref<'direct' | 'transcode'>('direct')
const formOpen = ref(false)
const categories = ref<Category[]>([])
const deleteOpen = ref(false)
const deleteMode = ref<'library' | 'file'>('library')
const deleting = ref(false)

// 详情主体在 v-else-if="detail" 内渲染，此时 series 一定存在。
const activeEpisodes = computed(() => {
  const current = detail.value?.seasons.find(
    (season) => season.season_number === activeSeason.value,
  )
  return current?.episodes ?? []
})
const firstEpisode = computed(() => detail.value?.seasons[0]?.episodes[0] ?? null)
const resumeEpisode = ref<Movie | null>(null)
const playButtonLabel = computed(() => {
  const episode = resumeEpisode.value
  if (!episode) return '播放第1季第1集'
  return `播放第${episode.season_number}季第${episode.episode_number}集`
})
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
    const episodeIds = result.seasons.flatMap((season) =>
      season.episodes.map((episode) => episode.id),
    )
    const progressEntries = await Promise.all(
      episodeIds.map(async (episodeId) => {
        try {
          const progress = await moviesApi.getProgress(episodeId)
          return progress ? { episodeId, updatedAt: progress.updated_at } : null
        } catch {
          return null
        }
      }),
    )
    const latestProgress = progressEntries
      .filter((entry): entry is { episodeId: number; updatedAt: string } => entry !== null)
      .sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))[0]
    resumeEpisode.value = latestProgress
      ? (result.seasons
          .flatMap((season) => season.episodes)
          .find((episode) => episode.id === latestProgress.episodeId) ?? firstEpisode.value)
      : firstEpisode.value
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

async function toggleFavorite(episode: Movie) {
  try {
    const updated = await moviesApi.setFavorite(episode.id, !episode.favorite)
    const target = activeEpisodes.value.find((item) => item.id === episode.id)
    if (target) target.favorite = updated.favorite
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

function onMoreMenuSelect(item: GkDropdownItem) {
  if (item.value === 'sparkles') void scrape()
  else if (item.value === 'trash') deleteOpen.value = true
  else if (item.value === 'edit') formOpen.value = true
}

async function toggleSeriesWatched() {
  if (!detail.value || stateSaving.value) return
  const next = !detail.value.series.watched
  stateSaving.value = true
  try {
    detail.value.series = await seriesApi.setWatched(detail.value.series.id, next)
    ui.pushToast(next ? '已标记为已观看' : '已取消观看标记')
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    stateSaving.value = false
  }
}

async function toggleSeriesFavorite() {
  if (!detail.value || stateSaving.value) return
  const next = !detail.value.series.favorite
  stateSaving.value = true
  try {
    detail.value.series = await seriesApi.setFavorite(detail.value.series.id, next)
    ui.pushToast(next ? '已收藏剧集' : '已取消收藏')
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    stateSaving.value = false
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

async function loadOptions() {
  try {
    const result = await categoriesApi.list()
    categories.value = result.items
  } catch {
    // 编辑选项加载失败不影响详情展示
  }
}

async function onSaved(series: Series) {
  formOpen.value = false
  if (detail.value) detail.value.series = series
  ui.pushToast('剧集已更新')
  await loadOptions()
  await load()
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

onBeforeRouteLeave(() => ui.setHeaderBackVisible(false))
onMounted(() => {
  ui.setHeaderBackVisible(true)
  void loadOptions()
  void load()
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

.logo {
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
.cats :deep(.category-tag) {
  border-radius: 999px;
  color: var(--text);
}
.muted {
  color: var(--muted);
  font-size: var(--text-xs);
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
  gap: 6px;
  b {
    font-variant-numeric: tabular-nums;
    font-weight: 600;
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
  border: 1px solid transparent;
  border-radius: 10px;
  cursor: pointer;
  transition: border-color 0.15s;
  &:hover {
    border-color: var(--line-strong);
  }
  .episode-cover {
    display: grid;
    width: 160px;
    height: 90px;
    flex: 0 0 auto;
    place-items: center;
    overflow: hidden;
    border-radius: 8px;
    background: var(--chip);
    color: var(--muted);
    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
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
    b,
    small {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    b {
      font-size: var(--text-base);
    }
    small {
      display: -webkit-box;
      overflow: hidden;
      color: var(--muted);
      font-size: var(--text-sm);
      line-clamp: 2;
      -webkit-box-orient: vertical;
      -webkit-line-clamp: 2;
      white-space: normal;
    }
    .release-date {
      color: var(--muted);
      font-size: var(--text-xs);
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
@include more-menu;
@media (width <= 760px) {
  .hero-actions {
    > .gk-button,
    .gk-dropdown {
      flex: 1 1 0%;
    }
  }
}
.cast-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  gap: 10px;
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
@media (width <= 760px) {
  .episode-row {
    .episode-cover {
      width: 128px;
      height: 72px;
    }
  }
}
</style>

<template>
  <section class="page movie-detail-page" :style="pageStyle">
    <div v-if="backdropUrl" class="page-backdrop" :style="pageBackdropStyle" aria-hidden="true" />
    <div class="detail-content">
      <div v-if="loading && !detail" class="loading-state">
        <span class="spinner" />
        <p>正在加载影片详情…</p>
      </div>

      <div v-else-if="error && !detail" class="error-state">
        <span><Icon name="alert" :size="24" /></span>
        <p>影片加载失败</p>
        <small>{{ error }}</small>
        <div class="error-actions">
          <GkButton type="button" class="replica-btn" @click="goBack">返回</GkButton>
          <GkButton type="button" class="replica-btn primary" @click="load">重试</GkButton>
        </div>
      </div>

      <article v-else-if="detail" class="panel detail-panel">
        <div class="hero">
          <div class="hero-inner">
            <div class="poster">
              <img v-if="coverUrl" :src="coverUrl" alt="" referrerpolicy="no-referrer" />
              <div v-else class="poster-ph">
                <span>{{ parts[0] }}</span>
                <b>{{ parts[1] }}</b>
              </div>
            </div>
            <div class="hero-info">
              <div class="badges">
                <span v-if="detail.code" class="badge accent" :title="`番号：${detail.code}`">{{
                  detail.code
                }}</span>
                <span v-if="detail.rating" class="badge gold">
                  <Icon name="star" :size="11" filled />
                  {{ detail.rating.toFixed(1) }}
                </span>
                <span v-if="detail.certification" class="badge">{{ detail.certification }}</span>
                <span v-if="detail.country" class="badge">{{ detail.country }}</span>
                <span v-if="episodeTag" class="badge accent">{{ episodeTag }}</span>
                <span v-if="detail.release_date" class="badge">
                  {{ detail.release_date }}
                </span>
              </div>
              <img v-if="logoUrl" class="logo" :src="logoUrl" alt="" referrerpolicy="no-referrer" />
              <h2>{{ detail.title }}</h2>
              <p
                v-if="detail.original_title && detail.original_title !== detail.title"
                class="original"
              >
                {{ detail.original_title }}
              </p>
              <p class="overview">
                {{ detail.overview || '暂无简介，可通过刮削或编辑影片补充。' }}
              </p>
              <div class="cats">
                <span v-for="category in detail.categories" :key="category.id" class="cat-chip">
                  {{ category.display_name || category.raw_name }}
                </span>
                <span v-if="!detail.categories.length" class="muted">暂无分类</span>
              </div>
            </div>
          </div>

          <div class="hero-actions">
            <GkButton
              v-if="detail.has_file"
              variant="primary"
              size="large"
              shape="round"
              class="play-btn"
              @click="openPlayer('direct')"
            >
              <template #icon><Icon name="playerPlayFilled" :size="24" filled /></template>
              播放
            </GkButton>
            <GkButton
              :variant="detail.watched ? 'accent' : 'default'"
              shape="circle"
              size="large"
              :title="detail.watched ? '取消已观看' : '标记为已观看'"
              :aria-pressed="detail.watched"
              :disabled="stateSaving"
              @click="toggleWatched"
            >
              <template #icon><Icon name="eye" :size="24" /></template>
            </GkButton>
            <GkButton
              :variant="detail.favorite ? 'accent' : 'default'"
              shape="circle"
              size="large"
              :title="detail.favorite ? '取消收藏' : '收藏'"
              :aria-pressed="detail.favorite"
              :disabled="stateSaving"
              @click="toggleFavorite"
            >
              <template #icon><Icon name="heart" :size="24" :filled="detail.favorite" /></template>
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
                <b v-if="item.hint !== undefined" class="gk-menu-hint">{{ item.hint }}</b>
              </template>
            </GkDropdownMenu>
          </div>
        </div>

        <div class="detail-body">
          <section class="block">
            <h3>演职人员</h3>
            <div v-if="detail.actors.length" class="cast-grid">
              <div
                v-for="(actor, index) in detail.actors"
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
                <span
                  class="cast-role"
                  :title="actor.character ? `饰 ${actor.character}` : actor.job || '演员'"
                >
                  {{ actor.character ? `饰 ${actor.character}` : actor.job || '演员' }}
                </span>
              </div>
            </div>
            <p v-else class="muted">暂无演职人员信息</p>
          </section>
          <section class="block">
            <h3>详细信息</h3>
            <dl class="facts">
              <div>
                <dt>所属媒体库</dt>
                <dd>{{ detail.library_name || '—' }}</dd>
              </div>
              <div v-if="detail.series_id">
                <dt>所属剧集</dt>
                <dd>
                  <RouterLink
                    class="link"
                    :to="{ name: 'series-detail', params: { id: detail.series_id } }"
                  >
                    <Icon name="monitor" :size="12" />
                    查看剧集
                  </RouterLink>
                </dd>
              </div>
              <div>
                <dt>所属合集</dt>
                <dd>
                  <RouterLink
                    v-if="detail.collection_id"
                    class="link"
                    :to="{ name: 'collection-detail', params: { id: detail.collection_id } }"
                  >
                    <Icon name="collection" :size="12" />
                    {{ detail.collection_name || `合集 #${detail.collection_id}` }}
                  </RouterLink>
                  <span v-else class="muted">—</span>
                </dd>
              </div>
              <div>
                <dt>文件大小</dt>
                <dd>{{ formatFileSize(detail.file_size) }}</dd>
              </div>
              <div>
                <dt>时长 / 分辨率</dt>
                <dd>{{ durationText }}</dd>
              </div>
              <div class="wide">
                <dt>媒体文件</dt>
                <dd class="mono">{{ detail.file_path || '未关联媒体文件' }}</dd>
              </div>
              <div class="wide">
                <dt>刮削源信息</dt>
                <dd>
                  <template v-if="detail.scrape_source_url">
                    <a
                      :href="detail.scrape_source_url"
                      target="_blank"
                      rel="noreferrer"
                      class="link"
                    >
                      <Icon name="link" :size="12" />
                      {{ detail.scrape_source_url }}
                    </a>
                    <span v-if="detail.scrape_source_id" class="muted">
                      · {{ detail.scrape_source_id }}</span
                    >
                  </template>
                  <span v-else class="muted">{{ detail.scrape_source_id || '尚未刮削' }}</span>
                </dd>
              </div>
              <div class="wide">
                <dt>入库 / 更新时间</dt>
                <dd class="muted">
                  {{ formatDateTime(detail.created_at) }} / {{ formatDateTime(detail.updated_at) }}
                </dd>
              </div>
            </dl>
          </section>
          <p v-if="error" class="dialog-note error">{{ error }}</p>
        </div>
      </article>
    </div>

    <MovieFormDialog
      :open="formOpen"
      :movie="detail"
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
    <ScrapeDialog
      :open="scrapeOpen"
      :movie="detail"
      @close="scrapeOpen = false"
      @updated="onUpdated"
    />
    <TranslateDialog
      :open="translateOpen"
      :movie="detail"
      @close="translateOpen = false"
      @updated="onUpdated"
    />
    <SubtitleDialog
      :open="subtitleOpen"
      :movie="detail"
      @close="subtitleOpen = false"
      @updated="onUpdated"
    />
    <ModalDialog :open="deleteOpen" title="删除影片" dialog-class="small" @close="closeDelete">
      <p class="delete-summary">确定删除影片「{{ detail?.title }}」吗？请选择处理方式：</p>
      <label class="delete-option" :class="{ active: deleteMode === 'library' }">
        <input v-model="deleteMode" type="radio" value="library" />
        <span>
          <b>从媒体库移除</b>
          <small>保留存储中的视频文件，再次扫描媒体库时不会重新添加该影片。</small>
        </span>
      </label>
      <label
        v-if="detail?.has_file"
        class="delete-option"
        :class="{ active: deleteMode === 'file' }"
      >
        <input v-model="deleteMode" type="radio" value="file" />
        <span>
          <b>同时删除视频文件</b>
          <small>从媒体库移除并删除存储中的视频文件，删除后无法恢复。</small>
        </span>
      </label>
      <template #footer>
        <GkButton type="button" class="replica-btn" :disabled="deleting" @click="closeDelete">
          取消
        </GkButton>
        <GkButton
          type="button"
          class="replica-btn danger"
          :disabled="deleting"
          @click="confirmDelete"
        >
          {{ deleting ? '正在删除…' : '删除' }}
        </GkButton>
      </template>
    </ModalDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import Icon from '../components/Icon.vue'
import GkButton from '../components/geek-ui/GkButton.vue'
import GkDropdownMenu, { type GkDropdownItem } from '../components/geek-ui/GkDropdownMenu.vue'
import ModalDialog from '../components/ModalDialog.vue'
import MovieFormDialog from '../components/MovieFormDialog.vue'
import PlayerDialog from '../components/PlayerDialog.vue'
import ScrapeDialog from '../components/ScrapeDialog.vue'
import SubtitleDialog from '../components/SubtitleDialog.vue'
import TranslateDialog from '../components/TranslateDialog.vue'
import { categoriesApi, librariesApi, moviesApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Category, Library, Movie } from '../types'
import {
  avatarInitial,
  codeParts,
  formatDateTime,
  formatDuration,
  formatFileSize,
  mediaUrl,
} from '../utils/format'

const auth = useAuthStore()
const ui = useUiStore()
const route = useRoute()
const router = useRouter()

const detail = ref<Movie | null>(null)
const loading = ref(true)
const error = ref('')
const libraries = ref<Library[]>([])
const categories = ref<Category[]>([])
const formOpen = ref(false)
const scrapeOpen = ref(false)
const translateOpen = ref(false)
const subtitleOpen = ref(false)
const playerMovie = ref<Movie | null>(null)
const playerMode = ref<'direct' | 'transcode'>('direct')
const moreMenuItems = computed<GkDropdownItem[]>(() => [
  {
    label: '字幕',
    value: 'subtitles',
    hint: detail.value?.subtitles?.length || undefined,
  },
  ...(auth.isAdmin ? [{ label: '刮削', value: 'sparkles' }] : []),
  ...(auth.isAdmin
    ? [
        { divider: true },
        { label: '编辑', value: 'edit' },
        { label: '删除', value: 'trash', danger: true },
      ]
    : []),
])
const deleteOpen = ref(false)
const deleteMode = ref<'library' | 'file'>('library')
const deleting = ref(false)
const stateSaving = ref(false)

const movieId = computed(() => Number(route.params.id))
const coverUrl = computed(() => mediaUrl(detail.value?.cover))
const logoUrl = computed(() => mediaUrl(detail.value?.logo))
const backdropUrl = computed(() => mediaUrl(detail.value?.backdrop))
const parts = computed(() => codeParts(detail.value?.code || ''))
// 剧集单集显示 SxxExx 标记，并提供跳转到所属剧集的入口。
const episodeTag = computed(() => {
  const movie = detail.value
  if (!movie || movie.media_type !== 'tv' || !movie.episode_number) return ''
  const season = String(movie.season_number || 1).padStart(2, '0')
  const episode = String(movie.episode_number).padStart(2, '0')
  return `S${season}E${episode}`
})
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
const durationText = computed(() => {
  const movie = detail.value
  if (!movie) return '—'
  const partsList: string[] = []
  if (movie.duration) partsList.push(formatDuration(movie.duration))
  if (movie.width && movie.height) partsList.push(`${movie.width}×${movie.height}`)
  return partsList.length ? partsList.join(' · ') : '—'
})

async function loadOptions() {
  try {
    const [libraryResult, categoryResult] = await Promise.all([
      librariesApi.list(),
      categoriesApi.list(),
    ])
    libraries.value = libraryResult.items
    categories.value = categoryResult.items
  } catch {
    // 编辑选项加载失败不影响详情展示
  }
}

async function load() {
  const id = movieId.value
  if (!id || Number.isNaN(id)) {
    detail.value = null
    error.value = '无效的影片 ID'
    loading.value = false
    return
  }
  loading.value = true
  error.value = ''
  try {
    const movie = await moviesApi.get(id)
    if (movieId.value !== id) return
    detail.value = movie
    document.title = `${movie.title} · Atana`
  } catch (err) {
    if (movieId.value === id) error.value = (err as Error).message
  } finally {
    if (movieId.value === id) loading.value = false
  }
}

watch(
  movieId,
  () => {
    detail.value = null
    formOpen.value = false
    scrapeOpen.value = false
    translateOpen.value = false
    subtitleOpen.value = false
    playerMovie.value = null
    void load()
  },
  { immediate: true },
)

function goBack() {
  if (window.history.state?.back) router.back()
  else void router.push('/movies')
}


onMounted(() => {
  void loadOptions()
})

function onUpdated(movie: Movie) {
  detail.value = movie
  document.title = `${movie.title} · Atana`
}

async function onSaved(movie: Movie) {
  formOpen.value = false
  detail.value = movie
  document.title = `${movie.title} · Atana`
  ui.pushToast('影片已更新')
  await loadOptions()
  await load()
}

function openPlayer(mode: 'direct' | 'transcode') {
  if (!detail.value) return
  playerMode.value = mode
  playerMovie.value = detail.value
}

function playTranscode() {
  openPlayer('transcode')
}

function onMoreMenuSelect(item: GkDropdownItem) {
  if (item.value === 'trash') openDelete()
  else if (item.value === 'edit') openDialog('edit')
  else if (item.value === 'sparkles') openDialog('scrape')
  else if (item.value === 'subtitles') openDialog('subtitle')
}

function openDialog(kind: 'subtitle' | 'scrape' | 'translate' | 'edit') {
  if (kind === 'subtitle') subtitleOpen.value = true
  else if (kind === 'scrape') scrapeOpen.value = true
  else if (kind === 'translate') translateOpen.value = true
  else formOpen.value = true
}

async function toggleWatched() {
  if (!detail.value || stateSaving.value) return
  const next = !detail.value.watched
  stateSaving.value = true
  try {
    detail.value = await moviesApi.setWatched(detail.value.id, next)
    ui.pushToast(next ? '已标记为已观看' : '已取消观看标记')
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    stateSaving.value = false
  }
}

async function toggleFavorite() {
  if (!detail.value || stateSaving.value) return
  const next = !detail.value.favorite
  stateSaving.value = true
  try {
    detail.value = await moviesApi.setFavorite(detail.value.id, next)
    ui.pushToast(next ? '已收藏影片' : '已取消收藏')
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    stateSaving.value = false
  }
}

function openDelete() {
  if (!detail.value) return
  deleteMode.value = 'library'
  deleteOpen.value = true
}

function closeDelete() {
  if (deleting.value) return
  deleteOpen.value = false
}

async function confirmDelete() {
  if (!detail.value || deleting.value) return
  deleting.value = true
  try {
    const result = await moviesApi.remove(detail.value.id, deleteMode.value === 'file')
    deleteOpen.value = false
    ui.pushToast(result.file_deleted ? '影片已删除，视频文件已移除' : '影片已从媒体库移除')
    await router.replace('/movies')
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    deleting.value = false
  }
}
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
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  color: rgb(50, 52, 62);
  font-weight: 800;
  line-height: 1;

  span {
    font-size: 1.5rem;
  }

  b {
    font-size: 2.5rem;
  }
}
.hero-info {
  @include hero-info();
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

.block .count {
  padding: 0 7px;
  border-radius: 999px;
  background: var(--chip);
  color: var(--muted);
  font-size: var(--text-2xs);
  font-weight: 600;
  line-height: 18px;
}
.facts {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 1px;
  margin: 0;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--line);
  > div {
    display: grid;
    gap: 3px;
    padding: 10px 14px;
    background: var(--panel);
    &.wide {
      grid-column: 1 / -1;
    }
  }
  dt {
    color: var(--muted);
    font-size: var(--text-2xs);
    font-weight: 600;
    letter-spacing: 0.03em;
  }
  dd {
    margin: 0;
    font-size: var(--text-sm);
    overflow-wrap: anywhere;
  }
  .mono {
    font-family: var(--font-mono);
    font-size: var(--text-xs);
    color: rgb(205, 208, 220);
  }
}
.link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--blue);
  font-size: var(--text-xs);
  overflow-wrap: anywhere;
  &:hover {
    text-decoration: underline;
  }
}
.cast-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 24px 16px;
}
.cast-item {
  display: flex;
  min-width: 0;
  flex-direction: column;
  align-items: center;
  text-align: center;
}
.cast-avatar {
  display: grid;
  width: 100px;
  height: 100px;
  flex: 0 0 auto;
  place-items: center;
  overflow: hidden;
  border-radius: 50%;
  background: var(--chip);
  color: var(--muted);
  font-size: 1.5rem;
  font-weight: 700;
  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center;
  }
}
.cast-name {
  margin-top: 12px;
  font-size: var(--text-base);
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cast-role {
  margin-top: 4px;
  color: var(--muted);
  font-size: var(--text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
@include more-menu;
@media (width <= 760px) {
  .hero-actions {
    > .replica-btn,
    .gk-dropdown {
      flex: 1 1 0%;
    }
  }
  .facts {
    grid-template-columns: 1fr;
  }
}
.delete-summary {
  margin: 0 0 14px;
  color: var(--text);
  font-size: var(--text-base);
  line-height: 1.7;
  overflow-wrap: anywhere;
}
.delete-option {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 12px 14px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--panel);
  cursor: pointer;
  transition:
    border-color 0.15s,
    background-color 0.15s;
  & + & {
    margin-top: 10px;
  }
  input {
    margin: 3px 0 0;
    accent-color: var(--accent);
  }
  b {
    display: block;
    font-size: var(--text-sm);
  }
  small {
    display: block;
    margin-top: 4px;
    color: var(--muted);
    font-size: var(--text-xs);
    line-height: 1.6;
  }
  &:hover {
    border-color: var(--line-strong);
    background: var(--control);
  }
  &.active {
    border-color: var(--accent);
    background: var(--accent-soft);
  }
}
</style>

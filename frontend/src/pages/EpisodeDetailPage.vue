<template>
  <section class="page episode-detail-page" :style="pageStyle">
    <div v-if="backdropUrl" class="page-backdrop" :style="pageBackdropStyle" aria-hidden="true" />
    <div class="detail-content">
      <div v-if="loading && !detail" class="loading-state">
        <span class="spinner" />
        <p>正在加载单集详情…</p>
      </div>

      <div v-else-if="error && !detail" class="error-state">
        <span><Icon name="alert" :size="24" /></span>
        <p>单集加载失败</p>
        <small>{{ error }}</small>
        <div class="error-actions">
          <button type="button" class="replica-btn" @click="goBack">返回</button>
          <button type="button" class="replica-btn primary" @click="load">重试</button>
        </div>
      </div>

      <article v-else-if="detail" class="panel detail-panel">
        <div class="hero">
          <div class="hero-info">
            <div class="badges">
              <span v-if="episodeTag" class="badge accent">{{ episodeTag }}</span>
              <span v-if="detail.rating" class="badge gold">
                <Icon name="star" :size="11" filled />
                {{ detail.rating.toFixed(1) }}
              </span>
              <span v-if="detail.release_date" class="badge">{{ detail.release_date }}</span>
              <span v-if="detail.resolution" class="badge">{{ detail.resolution }}</span>
            </div>
            <p class="series-line">
              <RouterLink
                v-if="detail.series_id"
                class="series-link"
                :to="{ name: 'series-detail', params: { id: detail.series_id } }"
              >
                {{ detail.title }}
                <Icon name="chevronRight" :size="13" />
              </RouterLink>
              <span v-else class="series-link static">{{ detail.title }}</span>
              <span class="season">{{ seasonText }}</span>
            </p>
            <h2>{{ episodeTitle }}</h2>
            <p class="overview">
              {{ detail.overview || '暂无简介，可通过刮削补充单集信息。' }}
            </p>
          </div>

          <div class="hero-actions">
            <button
              v-if="detail.has_file"
              type="button"
              class="replica-btn primary"
              @click="openPlayer"
            >
              <Icon name="play" :size="13" filled />
              播放
            </button>
            <button
              type="button"
              class="replica-btn icon-only"
              :class="{ accent: detail.watched }"
              :title="detail.watched ? '取消已观看标记' : '标记为已观看'"
              :aria-pressed="detail.watched"
              :disabled="stateSaving"
              @click="toggleWatched"
            >
              <Icon name="eye" :size="15" />
            </button>
            <div ref="moreWrap" class="more-wrap">
              <button
                type="button"
                class="replica-btn more-btn"
                aria-haspopup="menu"
                :aria-expanded="moreMenuOpen"
                @click="moreMenuOpen = !moreMenuOpen"
              >
                更多
                <Icon name="chevronDown" :size="13" />
              </button>
              <div
                v-if="moreMenuOpen"
                ref="moreMenu"
                class="more-menu"
                role="menu"
                :style="moreMenuStyle"
                @click.stop
              >
                <button
                  type="button"
                  class="menu-item"
                  role="menuitem"
                  @click="openDialog('subtitle')"
                >
                  <Icon name="subtitles" :size="15" />
                  字幕
                  <b v-if="detail.subtitles?.length" class="menu-count">{{
                    detail.subtitles.length
                  }}</b>
                </button>
                <button
                  v-if="auth.isAdmin"
                  type="button"
                  class="menu-item"
                  role="menuitem"
                  @click="openDialog('scrape')"
                >
                  <Icon name="sparkles" :size="15" />
                  刮削
                </button>
                <template v-if="auth.isAdmin">
                  <div class="menu-sep" aria-hidden="true" />
                  <button
                    type="button"
                    class="menu-item"
                    role="menuitem"
                    @click="openDialog('edit')"
                  >
                    <Icon name="edit" :size="15" />
                    编辑
                  </button>
                  <button
                    type="button"
                    class="menu-item danger"
                    role="menuitem"
                    @click="openDelete"
                  >
                    <Icon name="trash" :size="15" />
                    删除
                  </button>
                </template>
              </div>
            </div>
          </div>
        </div>
      </article>
    </div>

    <PlayerDialog
      :open="Boolean(playerMovie)"
      :movie="playerMovie"
      :initial-mode="playerMode"
      @close="playerMovie = null"
    />

    <MovieFormDialog
      :open="formOpen"
      :movie="detail"
      :libraries="libraries"
      :categories="categories"
      @close="formOpen = false"
      @saved="onSaved"
    />
    <ScrapeDialog
      :open="scrapeOpen"
      :movie="detail"
      @close="scrapeOpen = false"
      @updated="onUpdated"
    />
    <SubtitleDialog
      :open="subtitleOpen"
      :movie="detail"
      @close="subtitleOpen = false"
      @updated="onUpdated"
    />

    <ModalDialog :open="deleteOpen" title="删除单集" dialog-class="small" @close="closeDelete">
      <p class="delete-summary">确定删除该单集吗？请选择处理方式：</p>
      <label class="delete-option" :class="{ active: deleteMode === 'library' }">
        <input v-model="deleteMode" type="radio" value="library" />
        <span>
          <b>从媒体库移除</b>
          <small>保留存储中的视频文件，再次扫描媒体库时不会重新添加该单集。</small>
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
        <button type="button" class="replica-btn" :disabled="deleting" @click="closeDelete">
          取消
        </button>
        <button
          type="button"
          class="replica-btn danger"
          :disabled="deleting"
          @click="confirmDelete"
        >
          {{ deleting ? '正在删除…' : '删除' }}
        </button>
      </template>
    </ModalDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import Icon from '../components/Icon.vue'
import ModalDialog from '../components/ModalDialog.vue'
import MovieFormDialog from '../components/MovieFormDialog.vue'
import PlayerDialog from '../components/PlayerDialog.vue'
import ScrapeDialog from '../components/ScrapeDialog.vue'
import SubtitleDialog from '../components/SubtitleDialog.vue'
import { categoriesApi, librariesApi, moviesApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Category, Library, Movie } from '../types'
import { mediaUrl } from '../utils/format'

const auth = useAuthStore()
const ui = useUiStore()
const route = useRoute()
const router = useRouter()

const detail = ref<Movie | null>(null)
const loading = ref(true)
const error = ref('')
const playerMovie = ref<Movie | null>(null)
const playerMode = ref<'direct' | 'transcode'>('direct')
const stateSaving = ref(false)
const libraries = ref<Library[]>([])
const categories = ref<Category[]>([])
const formOpen = ref(false)
const scrapeOpen = ref(false)
const subtitleOpen = ref(false)
const moreWrap = ref<HTMLElement | null>(null)
const moreMenu = ref<HTMLElement | null>(null)
const moreMenuOpen = ref(false)
const moreMenuStyle = ref<Record<string, string>>({})
const deleteOpen = ref(false)
const deleteMode = ref<'library' | 'file'>('library')
const deleting = ref(false)

const episodeId = computed(() => Number(route.params.id))
const coverUrl = computed(() => mediaUrl(detail.value?.cover))
// 单集页不使用封面竖图，直接把 cover 作为背景图展示。
const backdropUrl = computed(() => coverUrl.value)
const episodeTag = computed(() => {
  const movie = detail.value
  if (!movie || !movie.episode_number) return ''
  const season = String(movie.season_number || 1).padStart(2, '0')
  const episode = String(movie.episode_number).padStart(2, '0')
  return `S${season}E${episode}`
})
const seasonText = computed(() => `第 ${detail.value?.season_number || 1} 季`)
const episodeTitle = computed(() => {
  const movie = detail.value
  if (!movie) return ''
  return movie.episode_title || `第 ${movie.episode_number || 1} 集`
})

const backdropRatio = ref(16 / 9)
watch(
  coverUrl,
  (url) => {
    backdropRatio.value = 16 / 9
    if (!url) return
    const probe = new Image()
    probe.onload = () => {
      if (coverUrl.value === url && probe.naturalWidth > 0 && probe.naturalHeight > 0) {
        // 竖版封面用作背景时会过高，限制最小宽高比，超出部分由 cover 裁切。
        backdropRatio.value = Math.max(probe.naturalWidth / probe.naturalHeight, 1.6)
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
  const id = episodeId.value
  if (!id || Number.isNaN(id)) {
    detail.value = null
    error.value = '无效的单集 ID'
    loading.value = false
    return
  }
  loading.value = true
  error.value = ''
  try {
    const movie = await moviesApi.get(id)
    if (episodeId.value !== id) return
    detail.value = movie
    document.title = `${movie.title} ${episodeTag.value} · Atana`
  } catch (err) {
    if (episodeId.value === id) error.value = (err as Error).message
  } finally {
    if (episodeId.value === id) loading.value = false
  }
}

watch(
  episodeId,
  () => {
    detail.value = null
    playerMovie.value = null
    formOpen.value = false
    scrapeOpen.value = false
    subtitleOpen.value = false
    moreMenuOpen.value = false
    void load()
  },
  { immediate: true },
)

function goBack() {
  if (window.history.state?.back) router.back()
  else if (detail.value?.series_id) {
    void router.push({ name: 'series-detail', params: { id: detail.value.series_id } })
  } else void router.push('/series')
}

function onDocumentMouseDown(event: MouseEvent) {
  if (!moreMenuOpen.value) return
  const target = event.target as Node | null
  if (target && moreWrap.value && !moreWrap.value.contains(target)) {
    moreMenuOpen.value = false
  }
}

function onDocumentKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && moreMenuOpen.value) moreMenuOpen.value = false
}

const MENU_GAP = 8
const MENU_VIEWPORT_MARGIN = 12

function positionMoreMenu() {
  if (!moreMenuOpen.value) return
  const wrap = moreWrap.value
  const menu = moreMenu.value
  if (!wrap || !menu) return

  const wrapRect = wrap.getBoundingClientRect()
  const width = menu.offsetWidth
  const height = menu.offsetHeight
  const viewportWidth = document.documentElement.clientWidth
  const viewportHeight = document.documentElement.clientHeight

  let top = wrapRect.height + MENU_GAP
  if (wrapRect.bottom + MENU_GAP + height > viewportHeight - MENU_VIEWPORT_MARGIN) {
    const above = -height - MENU_GAP
    if (wrapRect.top + above >= MENU_VIEWPORT_MARGIN) {
      top = above
    } else {
      top = Math.max(
        MENU_VIEWPORT_MARGIN - wrapRect.top,
        Math.min(top, viewportHeight - MENU_VIEWPORT_MARGIN - height - wrapRect.top),
      )
    }
  }

  let left = 0
  if (wrapRect.left + width > viewportWidth - MENU_VIEWPORT_MARGIN) {
    left = viewportWidth - MENU_VIEWPORT_MARGIN - width - wrapRect.left
  }
  left = Math.max(MENU_VIEWPORT_MARGIN - wrapRect.left, left)

  moreMenuStyle.value = { top: `${top}px`, left: `${left}px` }
}

watch(moreMenuOpen, async (open) => {
  if (!open) {
    moreMenuStyle.value = {}
    return
  }
  await nextTick()
  positionMoreMenu()
})

onMounted(() => {
  document.addEventListener('mousedown', onDocumentMouseDown)
  document.addEventListener('keydown', onDocumentKeydown)
  window.addEventListener('resize', positionMoreMenu)
  window.addEventListener('scroll', positionMoreMenu, true)
  void loadOptions()
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onDocumentMouseDown)
  document.removeEventListener('keydown', onDocumentKeydown)
  window.removeEventListener('resize', positionMoreMenu)
  window.removeEventListener('scroll', positionMoreMenu, true)
})

function onUpdated(movie: Movie) {
  detail.value = movie
  document.title = `${movie.title} ${episodeTag.value} · Atana`
}

async function onSaved(movie: Movie) {
  formOpen.value = false
  detail.value = movie
  document.title = `${movie.title} ${episodeTag.value} · Atana`
  ui.pushToast('单集已更新')
  await loadOptions()
  await load()
}

function openPlayer() {
  if (!detail.value) return
  moreMenuOpen.value = false
  playerMode.value = 'direct'
  playerMovie.value = detail.value
}

function openDialog(kind: 'subtitle' | 'scrape' | 'edit') {
  moreMenuOpen.value = false
  if (kind === 'subtitle') subtitleOpen.value = true
  else if (kind === 'scrape') scrapeOpen.value = true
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

function openDelete() {
  moreMenuOpen.value = false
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
  const seriesId = detail.value.series_id
  deleting.value = true
  try {
    const result = await moviesApi.remove(detail.value.id, deleteMode.value === 'file')
    deleteOpen.value = false
    ui.pushToast(result.file_deleted ? '单集已删除，视频文件已移除' : '单集已从媒体库移除')
    if (seriesId) await router.replace({ name: 'series-detail', params: { id: seriesId } })
    else await router.replace('/series')
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    deleting.value = false
  }
}
</script>

<style scoped lang="scss">
.episode-detail-page {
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

.hero-info {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 8px;

  h2 {
    margin: 0;
    font-size: 1.625rem;
    line-height: 1.3;
  }

  .overview {
    margin: 4px 0 0;
    max-width: 78ch;
    color: rgb(212, 214, 222);
    font-size: var(--text-sm);
    line-height: 1.8;
    text-wrap: pretty;
  }
}

.badges {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.series-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin: 2px 0 0;
}

.series-link {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  color: var(--text);
  font-size: var(--text-sm);
  font-weight: 600;

  &:hover {
    color: var(--accent);
  }

  &.static {
    cursor: default;
  }
}

.season {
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

.more-wrap {
  position: relative;
}

.more-btn[aria-expanded='true'] {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
}

.more-menu {
  position: absolute;
  z-index: 30;
  top: calc(100% + 10px);
  left: 0;
  width: 224px;
  padding: 8px;
  border: 1px solid var(--line-strong);
  border-radius: 14px;
  background: var(--float, var(--panel));
  box-shadow: 0 18px 40px rgba(0, 0, 0, 0.45);
  animation: more-menu-in 0.14s ease-out;
}

@keyframes more-menu-in {
  from {
    opacity: 0;
    translate: 0 -4px;
  }

  to {
    opacity: 1;
    translate: 0 0;
  }
}

.menu-sep {
  height: 1px;
  margin: 2px 0 6px;
  background: var(--line);
}

.menu-item {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 9px;
  padding: 9px 10px;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: var(--text);
  font-size: var(--text-sm);
  text-align: left;
  cursor: pointer;
  transition:
    background-color 0.15s,
    color 0.15s;

  &:hover {
    background: var(--control);
  }

  &.danger:hover {
    background: var(--danger-soft);
    color: var(--danger);
  }
}

.menu-count {
  min-width: 18px;
  margin-left: auto;
  padding: 0 5px;
  border-radius: 999px;
  background: var(--accent);
  color: var(--on-accent);
  font-size: var(--text-2xs);
  line-height: 18px;
  text-align: center;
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

@media (width <= 760px) {
  .hero {
    min-height: calc(100vw * 0.5625 - var(--header-h));
    min-height: calc(100cqw / var(--backdrop-ratio, 1.7778) - var(--header-h));
    padding: 20px 16px 18px;
  }

  .hero-actions {
    justify-content: stretch;

    > .replica-btn,
    .more-wrap {
      flex: 1 1 0%;
    }

    .more-btn {
      width: 100%;
      justify-content: center;
    }
  }

  .more-menu {
    width: min(224px, calc(100vw - 24px));
  }
}
</style>

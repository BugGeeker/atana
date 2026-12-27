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
        <button type="button" class="replica-btn" @click="goBack">返回</button>
        <button type="button" class="replica-btn primary" @click="load">重试</button>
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
              <span v-if="detail.code" class="badge accent" :title="`番号：${detail.code}`">{{ detail.code }}</span>
              <span v-if="detail.rating" class="badge gold">
                <Icon name="star" :size="11" filled />
                {{ detail.rating.toFixed(1) }}
              </span>
              <span v-if="detail.certification" class="badge">{{ detail.certification }}</span>
              <span class="badge" :class="scraped ? 'success' : 'warn'">
                {{ scraped ? `已刮削 · ${detail.scrape_source || detail.scrape_source_id}` : '未刮削' }}
              </span>
              <span v-if="detail.has_file" class="badge blue">
                <Icon name="play" :size="10" filled />
                可播放
              </span>
            </div>
            <img v-if="logoUrl" class="logo" :src="logoUrl" alt="" referrerpolicy="no-referrer" />
            <h2>{{ detail.title }}</h2>
            <p v-if="detail.original_title && detail.original_title !== detail.title" class="original">
              {{ detail.original_title }}
            </p>
            <p class="overview">{{ detail.overview || '暂无简介，可通过刮削或编辑影片补充。' }}</p>
            <div class="cats">
              <span v-for="category in detail.categories" :key="category.id" class="cat-chip">
                {{ category.display_name || category.raw_name }}
              </span>
              <span v-if="!detail.categories.length" class="muted">暂无分类</span>
            </div>
          </div>
        </div>

        <div class="hero-actions">
          <button
            v-if="detail.has_file"
            type="button"
            class="replica-btn primary"
            @click="openPlayer('direct')"
          >
            <Icon name="play" :size="13" filled />
            播放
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
            <div v-if="moreMenuOpen" class="more-menu" role="menu" @click.stop>
              <button
                v-if="detail.has_file"
                type="button"
                class="menu-item"
                role="menuitem"
                @click="playTranscode"
              >
                <Icon name="wave" :size="15" />
                转码播放
              </button>
              <button type="button" class="menu-item" role="menuitem" @click="openDialog('subtitle')">
                <Icon name="subtitles" :size="15" />
                字幕
                <b v-if="detail.subtitles?.length" class="menu-count">{{ detail.subtitles.length }}</b>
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
              <button
                v-if="auth.isAdmin"
                type="button"
                class="menu-item"
                role="menuitem"
                @click="openDialog('translate')"
              >
                <Icon name="translate" :size="15" />
                翻译
              </button>
              <template v-if="auth.isAdmin">
                <div class="menu-sep" aria-hidden="true" />
                <button type="button" class="menu-item" role="menuitem" @click="openDialog('edit')">
                  <Icon name="edit" :size="15" />
                  编辑
                </button>
                <button type="button" class="menu-item danger" role="menuitem" @click="openDelete">
                  <Icon name="trash" :size="15" />
                  删除
                </button>
              </template>
            </div>
          </div>
        </div>
      </div>

      <div class="detail-body">
        <section class="block">
          <h3>详细信息</h3>
          <dl class="facts">
            <div>
              <dt>上映日期</dt>
              <dd>{{ detail.release_date || '—' }}</dd>
            </div>
            <div>
              <dt>国家 / 地区</dt>
              <dd>{{ detail.country || '—' }}</dd>
            </div>
            <div>
              <dt>分级</dt>
              <dd>{{ detail.certification || '—' }}</dd>
            </div>
            <div>
              <dt>所属媒体库</dt>
              <dd>{{ detail.library_name || '—' }}</dd>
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
                  <a :href="detail.scrape_source_url" target="_blank" rel="noreferrer" class="link">
                    <Icon name="link" :size="12" />
                    {{ detail.scrape_source_url }}
                  </a>
                  <span v-if="detail.scrape_source_id" class="muted"> · {{ detail.scrape_source_id }}</span>
                </template>
                <span v-else class="muted">{{ detail.scrape_source_id || '尚未刮削' }}</span>
              </dd>
            </div>
            <div class="wide">
              <dt>入库 / 更新时间</dt>
              <dd class="muted">{{ formatDateTime(detail.created_at) }} / {{ formatDateTime(detail.updated_at) }}</dd>
            </div>
          </dl>
        </section>

        <section class="block">
          <h3>演职人员 <span class="count">{{ detail.actors.length }}</span></h3>
          <div v-if="detail.actors.length" class="cast-grid">
            <div v-for="(actor, index) in detail.actors" :key="`${actor.actor_id}-${index}`" class="cast-item">
              <span class="cast-avatar">
                <img v-if="actor.avatar" :src="mediaUrl(actor.avatar)" alt="" referrerpolicy="no-referrer" />
                <template v-else>{{ avatarInitial(actor.name_cn || actor.name_original) }}</template>
              </span>
              <div class="cast-text">
                <b>{{ actor.name_cn || actor.name_original }}</b>
                <small v-if="actor.name_original && actor.name_original !== actor.name_cn">
                  {{ actor.name_original }}
                </small>
              </div>
              <span class="badge" :class="actor.job === '演员' ? '' : 'blue'">{{ actor.job || '演员' }}</span>
              <span v-if="actor.character" class="cast-role" :title="actor.character">饰 {{ actor.character }}</span>
            </div>
          </div>
          <p v-else class="muted">暂无演职人员信息</p>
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
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Icon from '../components/Icon.vue'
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
const moreWrap = ref<HTMLElement | null>(null)
const moreMenuOpen = ref(false)

const movieId = computed(() => Number(route.params.id))
const coverUrl = computed(() => mediaUrl(detail.value?.cover))
const logoUrl = computed(() => mediaUrl(detail.value?.logo))
const backdropUrl = computed(() => mediaUrl(detail.value?.backdrop))
const scraped = computed(() => Boolean(detail.value?.scrape_source_id))
const parts = computed(() => codeParts(detail.value?.code || ''))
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
    moreMenuOpen.value = false
    void load()
  },
  { immediate: true },
)

function goBack() {
  if (window.history.state?.back) router.back()
  else void router.push('/movies')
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

onMounted(() => {
  document.addEventListener('mousedown', onDocumentMouseDown)
  document.addEventListener('keydown', onDocumentKeydown)
  void loadOptions()
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onDocumentMouseDown)
  document.removeEventListener('keydown', onDocumentKeydown)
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
  moreMenuOpen.value = false
  playerMode.value = mode
  playerMovie.value = detail.value
}

function playTranscode() {
  moreMenuOpen.value = false
  openPlayer('transcode')
}

function openDialog(kind: 'subtitle' | 'scrape' | 'translate' | 'edit') {
  moreMenuOpen.value = false
  if (kind === 'subtitle') subtitleOpen.value = true
  else if (kind === 'scrape') scrapeOpen.value = true
  else if (kind === 'translate') translateOpen.value = true
  else formOpen.value = true
}

function openDelete() {
  moreMenuOpen.value = false
  void removeMovie()
}

async function removeMovie() {
  if (!detail.value) return
  const confirmed = await ui.confirm(
    `确定删除影片「${detail.value.title}」吗？该操作同时会删除关联的字幕、演员与分类关系。`,
    { title: '删除影片', confirmText: '删除' },
  )
  if (!confirmed) return
  try {
    await moviesApi.remove(detail.value.id)
    ui.pushToast('影片已删除')
    await router.replace('/movies')
  } catch (err) {
    error.value = (err as Error).message
  }
}
</script>

<style scoped lang="scss">
.movie-detail-page {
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
  top: calc(100% + 8px);
  left: 0;
  display: flex;
  width: 200px;
  flex-direction: column;
  gap: 2px;
  padding: 6px;
  border: 1px solid var(--line-strong);
  border-radius: 12px;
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
  margin: 4px 0;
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

  .count {
    padding: 0 7px;
    border-radius: 999px;
    background: var(--chip);
    color: var(--muted);
    font-size: var(--text-2xs);
    font-weight: 600;
    line-height: 18px;
  }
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
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 8px;
}

.cast-item {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 10px;
  padding: 8px 10px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.02);
}

.cast-avatar {
  display: grid;
  width: 38px;
  height: 38px;
  flex: 0 0 auto;
  place-items: center;
  overflow: hidden;
  border-radius: 50%;
  background: var(--chip);
  color: var(--muted);
  font-size: var(--text-sm);
  font-weight: 700;

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
}

.cast-text {
  display: grid;
  flex: 1 1 0%;
  gap: 1px;
  min-width: 0;

  b {
    font-size: var(--text-sm);
    font-weight: 600;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  small {
    color: var(--muted);
    font-size: var(--text-2xs);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.cast-role {
  flex: 1 1 100%;
  color: var(--muted);
  font-size: var(--text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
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
    width: 100%;
    min-width: 180px;
  }

  .hero-inner {
    flex-direction: column;
  }

  .poster {
    width: 132px;
  }

  .facts {
    grid-template-columns: 1fr;
  }

  .detail-body {
    padding: 16px;
  }
}
</style>

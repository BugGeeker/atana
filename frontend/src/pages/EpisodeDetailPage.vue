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
          <GkButton type="button" class="replica-btn" @click="goBack">返回</GkButton>
          <GkButton type="button" class="replica-btn primary" @click="load">重试</GkButton>
        </div>
      </div>

      <article v-else-if="detail" class="panel detail-panel">
        <div class="hero">
          <div class="hero-info">
            <div class="badges">
              <GkTag v-if="episodeTag" variant="accent">{{ episodeTag }}</GkTag>
              <GkTag v-if="detail.rating" variant="gold">
                <Icon name="star" :size="11" filled />
                {{ detail.rating.toFixed(1) }}
              </GkTag>
              <GkTag v-if="detail.release_date">{{ detail.release_date }}</GkTag>
              <GkTag v-if="detail.resolution">{{ detail.resolution }}</GkTag>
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
            <GkButton
              v-if="detail.has_file"
              variant="primary"
              size="large"
              shape="round"
              class="play-btn"
              @click="openPlayer"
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
                <GkButton shape="circle" aria-haspopup="menu" size="large">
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

    <GkDialog :open="deleteOpen" title="删除单集" size="small" @close="closeDelete">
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
    </GkDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, RouterLink, useRoute, useRouter } from 'vue-router'
import Icon from '../components/Icon.vue'
import GkButton from '../components/geek-ui/GkButton.vue'
import GkTag from '../components/geek-ui/GkTag.vue'
import GkDropdownMenu, { type GkDropdownItem } from '../components/geek-ui/GkDropdownMenu.vue'
import GkDialog from '../components/geek-ui/GkDialog.vue'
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
const seasonText = computed(
  () => `第 ${detail.value?.season_number || 1} 季 第 ${detail.value?.episode_number || 1} 集`,
)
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

function onMoreMenuSelect(item: GkDropdownItem) {
  if (item.value === 'trash') openDelete()
  else if (item.value === 'edit') openDialog('edit')
  else if (item.value === 'sparkles') openDialog('scrape')
  else if (item.value === 'subtitles') openDialog('subtitle')
}

onBeforeRouteLeave(() => ui.setHeaderBackVisible(false))
onMounted(() => {
  ui.setHeaderBackVisible(true)
  void loadOptions()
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
  playerMode.value = 'direct'
  playerMovie.value = detail.value
}

function openDialog(kind: 'subtitle' | 'scrape' | 'edit') {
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

async function toggleFavorite() {
  if (!detail.value || stateSaving.value) return
  const next = !detail.value.favorite
  stateSaving.value = true
  try {
    detail.value = await moviesApi.setFavorite(detail.value.id, next)
    ui.pushToast(next ? '已收藏单集' : '已取消收藏')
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
.hero-info {
  @include hero-info(var(--text-sm));
  // 单集页 hero-info 直接放在 .hero 的列布局里，不能纵向撑满，否则内容会贴到背景图顶部；
  // 设为自然高度后由 .hero 的 justify-content: flex-end 贴到背景图底部。
  flex: 0 0 auto;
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

.series-line {
  display: flex;
  flex-wrap: wrap;
  // 剧名与季集字号不同，按基线对齐而不是盒居中，否则小字号文字会视觉偏下。
  align-items: baseline;
  gap: 8px;
  // 与 .hero-info 的 8px gap 对称，避免上下留白不一致导致整行看起来偏下。
  margin: 0;
  line-height: 1.2;
}
.series-link {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  color: var(--text);
  font-size: var(--text-sm);
  font-weight: 600;
  line-height: 1.2;
  &:hover {
    color: var(--accent);
  }
  &.static {
    cursor: default;
  }
}
.season {
  display: inline-flex;
  align-items: center;
  color: var(--muted);
  font-size: var(--text-xs);
  line-height: 1.2;
}
@include more-menu;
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
  .hero-actions {
    > .replica-btn,
    .more-wrap {
      flex: 1 1 0%;
    }
  }
  .more-menu {
    width: min(224px, calc(100vw - 24px));
  }
}
</style>

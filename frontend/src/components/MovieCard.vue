<template>
  <article class="card" @click="goDetail">
    <div class="cover">
      <div class="ph" aria-hidden="true">
        <span>{{ parts[0] }}</span>
        <b>{{ parts[1] }}</b>
      </div>

      <img
        v-if="coverUrl"
        loading="lazy"
        decoding="async"
        :src="coverUrl"
        alt=""
        referrerpolicy="no-referrer"
        class="cover-img"
        :class="{ in: loaded }"
        @load="loaded = true"
        @error="loaded = true"
      />

      <div class="corner tl">
        <button
          class="tool fav"
          :class="{ on: favorite }"
          type="button"
          :title="favorite ? '取消收藏' : '收藏'"
          :aria-label="favorite ? '取消收藏' : '收藏'"
          :aria-pressed="favorite"
          :disabled="stateSaving"
          @click.stop="toggleFavorite"
        >
          <Icon name="heart" :size="15" :filled="favorite" />
        </button>
        <GkTag v-if="movie.code" class="code" :title="`番号：${movie.code}`">
          {{ movie.code }}
        </GkTag>
        <GkTag v-if="episodeTag" class="code ep" :title="`剧集：${episodeTag}`">
          {{ episodeTag }}
        </GkTag>
      </div>

      <div class="corner tr">
        <button
          class="tool watched"
          :class="{ on: watched }"
          type="button"
          :title="watched ? '取消已观看' : '标记为已观看'"
          :aria-label="watched ? '取消已观看' : '标记为已观看'"
          :aria-pressed="watched"
          :disabled="stateSaving"
          @click.stop="toggleWatched"
        >
          <Icon name="eye" :size="15" />
        </button>
      </div>

      <button
        v-if="movie.has_file"
        class="play"
        type="button"
        title="播放影片"
        aria-label="播放影片"
        @click.stop="emit('play', movie)"
      >
        <Icon name="playerPlayFilled" :size="28" filled />
      </button>

      <div class="corner bl">
        <span v-if="movie.resolution" class="pill quality" :title="`画质：${movie.resolution}`">
          {{ movie.resolution }}
        </span>
        <span v-if="movie.rating" class="pill score" :title="`评分 ${movie.rating.toFixed(1)}`">
          <Icon name="star" :size="11" filled />
          {{ movie.rating.toFixed(1) }}
        </span>
      </div>

      <div class="corner br">
        <button
          ref="moreBtn"
          class="tool"
          type="button"
          title="更多"
          aria-label="更多"
          aria-haspopup="menu"
          :aria-expanded="moreOpen"
          @click.stop="toggleMore"
        >
          <Icon name="dots" :size="16" />
        </button>
      </div>
    </div>

    <div class="body">
      <h3 class="title" :title="movie.title">{{ movie.title || '未命名影片' }}</h3>

      <div class="sub">
        <span class="meta">
          <span class="date">{{ movie.release_date || '未知日期' }}</span>
          <template v-if="movie.country">
            <span class="sep" aria-hidden="true">·</span>
            <span>{{ movie.country }}</span>
          </template>
        </span>
        <GkTag v-if="movie.certification" variant="outline" class="cert">{{
          movie.certification
        }}</GkTag>
      </div>
    </div>
  </article>

  <Teleport to="body">
    <div
      v-if="moreOpen"
      ref="moreMenu"
      class="card-menu"
      role="menu"
      :style="menuStyle"
      @click.stop
    >
      <button
        v-for="item in moreItems"
        :key="item.value"
        class="card-menu-item"
        type="button"
        role="menuitem"
        @click="onMoreSelect(item.value)"
      >
        <Icon :name="item.icon" :size="16" />
        <span>{{ item.label }}</span>
      </button>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import Icon from './Icon.vue'
import GkTag from './geek-ui/GkTag.vue'
import { moviesApi } from '../services/api'
import { useUiStore } from '../stores/ui'
import type { Movie } from '../types'
import { codeParts, mediaUrl } from '../utils/format'

const props = defineProps<{
  movie: Movie
  admin?: boolean
}>()

const emit = defineEmits<{
  edit: [movie: Movie]
  play: [movie: Movie]
  updated: [movie: Movie]
}>()

const router = useRouter()
const ui = useUiStore()
const loaded = ref(false)
const watched = ref(props.movie.watched)
const favorite = ref(props.movie.favorite)
const stateSaving = ref(false)

watch(
  () => props.movie,
  (movie) => {
    watched.value = movie.watched
    favorite.value = movie.favorite
  },
)

function goDetail() {
  // 剧集单集进入专用单集详情页，普通影片进入影片详情页。
  const name = props.movie.media_type === 'tv' ? 'episode-detail' : 'movie-detail'
  void router.push({ name, params: { id: props.movie.id } })
}

watch(
  () => props.movie.cover,
  () => {
    loaded.value = false
  },
)

async function toggleWatched() {
  if (stateSaving.value) return
  const next = !watched.value
  stateSaving.value = true
  try {
    const updated = await moviesApi.setWatched(props.movie.id, next)
    watched.value = updated.watched
    favorite.value = updated.favorite
    emit('updated', updated)
    ui.pushToast(next ? '已标记为已观看' : '已取消观看标记')
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    stateSaving.value = false
  }
}

async function toggleFavorite() {
  if (stateSaving.value) return
  const next = !favorite.value
  stateSaving.value = true
  try {
    const updated = await moviesApi.setFavorite(props.movie.id, next)
    watched.value = updated.watched
    favorite.value = updated.favorite
    emit('updated', updated)
    ui.pushToast(next ? '已收藏影片' : '已取消收藏')
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    stateSaving.value = false
  }
}

// 卡片 cover 会裁剪溢出内容，更多菜单挂到 body 上并用 fixed 定位。
const moreOpen = ref(false)
const moreBtn = ref<HTMLElement | null>(null)
const moreMenu = ref<HTMLElement | null>(null)
const menuStyle = ref<Record<string, string>>({})
const moreItems = computed(() => [
  { label: '查看详情', value: 'detail', icon: 'movie' },
  ...(props.admin ? [{ label: '编辑影片', value: 'edit', icon: 'edit' }] : []),
])

async function toggleMore() {
  moreOpen.value = !moreOpen.value
  if (!moreOpen.value) return
  await nextTick()
  positionMenu()
}

function positionMenu() {
  const btn = moreBtn.value
  const menu = moreMenu.value
  if (!btn || !menu) return
  const rect = btn.getBoundingClientRect()
  const gap = 8
  const width = menu.offsetWidth
  const height = menu.offsetHeight
  const margin = 8
  let top = rect.bottom + gap
  if (top + height > window.innerHeight - margin && rect.top - gap - height > margin) {
    top = rect.top - gap - height
  }
  let left = rect.right - width
  left = Math.max(margin, Math.min(left, window.innerWidth - width - margin))
  menuStyle.value = { top: `${top}px`, left: `${left}px` }
}

function onMoreSelect(value: string) {
  moreOpen.value = false
  if (value === 'detail') goDetail()
  else if (value === 'edit') emit('edit', props.movie)
}

function onDocumentPointer(event: MouseEvent) {
  if (!moreOpen.value) return
  const target = event.target as Node
  if (moreMenu.value?.contains(target) || moreBtn.value?.contains(target)) return
  moreOpen.value = false
}

function onDocumentKey(event: KeyboardEvent) {
  if (event.key === 'Escape') moreOpen.value = false
}

function onResize() {
  if (moreOpen.value) positionMenu()
}

onMounted(() => {
  document.addEventListener('mousedown', onDocumentPointer)
  document.addEventListener('keydown', onDocumentKey)
  window.addEventListener('resize', onResize)
  window.addEventListener('scroll', onResize, true)
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onDocumentPointer)
  document.removeEventListener('keydown', onDocumentKey)
  window.removeEventListener('resize', onResize)
  window.removeEventListener('scroll', onResize, true)
})

const coverUrl = computed(() => mediaUrl(props.movie.cover))
const parts = computed(() => codeParts(props.movie.code))
// 剧集单集在封面上显示 SxxExx 标记，便于区分同一剧集的不同集数。
const episodeTag = computed(() => {
  const movie = props.movie
  if (movie.media_type !== 'tv' || !movie.episode_number) return ''
  const season = String(movie.season_number || 1).padStart(2, '0')
  const episode = String(movie.episode_number).padStart(2, '0')
  return `S${season}E${episode}`
})
</script>

<style scoped lang="scss">
.card {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--card);
  cursor: pointer;
  transition:
    border-color 0.2s,
    background-color 0.15s;
  overflow-anchor: none;

  &:hover {
    border-color: var(--line-strong);
  }
}

.card .cover {
  position: relative;
  aspect-ratio: 0.7 / 1;
  overflow: hidden;
  background: rgb(18, 19, 23);

  &::after {
    content: '';
    position: absolute;
    inset: 0;
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.06);
    pointer-events: none;
  }
}

.card .cover-img {
  position: absolute;
  inset: 0;
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  opacity: 0;
  transition: opacity 0.35s;

  &.in {
    opacity: 1;
  }
}

.card .ph {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 2px;
  color: rgb(44, 46, 55);
  font-weight: 800;
  letter-spacing: 0.04em;
  line-height: 1;
  user-select: none;

  span {
    font-size: 1.25rem;
  }

  b {
    font-size: 2.125rem;
    font-variant-numeric: tabular-nums;
  }
}

.card .corner {
  position: absolute;
  z-index: 1;
  display: flex;
  gap: 6px;
  align-items: center;

  &.tl {
    top: 8px;
    left: 8px;
    flex-direction: column;
    align-items: flex-start;
    gap: 6px;
  }

  &.tr {
    top: 8px;
    right: 8px;
  }

  &.bl {
    bottom: 8px;
    left: 8px;
  }

  &.br {
    bottom: 8px;
    right: 8px;
  }
}

.card .code {
  display: inline-flex;
  height: 22px;
  align-items: center;
  padding: 0 8px;
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.72);
  color: #fff;
  font-size: var(--text-xs);
  font-variant-numeric: tabular-nums;
  font-weight: 600;
  letter-spacing: 0.03em;
}

.card .pill {
  display: inline-flex;
  height: 22px;
  align-items: center;
  gap: 3px;
  padding: 0 8px;
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.72);
  font-size: var(--text-xs);
  font-variant-numeric: tabular-nums;
  font-weight: 600;
}

.card .quality {
  color: #fff;
  letter-spacing: 0.02em;
  text-transform: uppercase;
}

.card .score {
  color: var(--gold);
}

.card .tool {
  display: grid;
  width: 30px;
  height: 30px;
  place-items: center;
  padding: 0;
  border: 0;
  border-radius: 50%;
  background: rgba(0, 0, 0, 0.6);
  color: #fff;
  cursor: pointer;
  transition:
    transform 0.15s,
    opacity 0.15s,
    background 0.15s,
    color 0.15s;

  &:hover:not(:disabled) {
    background: rgba(0, 0, 0, 0.78);
    transform: scale(1.08);
  }

  &:active:not(:disabled) {
    transform: scale(0.94);
  }

  &:disabled {
    opacity: 0.6;
    cursor: default;
  }

  &.on {
    color: var(--accent);
    background: rgba(0, 0, 0, 0.72);
  }
}

.card .play {
  position: absolute;
  z-index: 1;
  top: 50%;
  left: 50%;
  display: grid;
  width: 56px;
  height: 56px;
  place-items: center;
  padding: 0;
  border: 0;
  border-radius: 50%;
  background: rgba(0, 0, 0, 0.58);
  color: #fff;
  cursor: pointer;
  transform: translate(-50%, -50%);
  transition:
    transform 0.15s,
    opacity 0.15s,
    background 0.15s;

  &:hover {
    background: rgba(0, 0, 0, 0.78);
    transform: translate(-50%, -50%) scale(1.08);
  }

  &:active {
    transform: translate(-50%, -50%) scale(0.96);
  }
}

@media (hover: hover) {
  .card .tool,
  .card .play {
    opacity: 0;
  }

  .card:hover .tool,
  .card:focus-within .tool,
  .card:hover .play,
  .card:focus-within .play,
  .card .tool.on {
    opacity: 1;
  }
}

.card .body {
  display: flex;
  flex: 1 1 0%;
  flex-direction: column;
  gap: 7px;
  padding: 12px;
}

.card .title {
  display: -webkit-box;
  min-height: 2.9em;
  margin: 0;
  overflow: hidden;
  font-size: var(--text-base);
  font-weight: 600;
  line-height: 1.45;
  text-wrap: pretty;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.card .sub {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  color: var(--muted);
  font-size: var(--text-xs);
  font-variant-numeric: tabular-nums;
}

.card .meta {
  display: flex;
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;

  .sep {
    padding: 0 0.35em;
  }
}

.card .cert {
  flex: 0 0 auto;
  padding: 0 5px;
  border: 1px solid var(--line-strong);
  border-radius: 4px;
  color: var(--muted);
  font-size: var(--text-2xs);
  line-height: 16px;
}

@media (width <= 760px) {
  .card .cover {
    aspect-ratio: 0.75 / 1;
  }

  .card .tool {
    width: 34px;
    height: 34px;
  }

  .card .play {
    width: 64px;
    height: 64px;
  }
}
</style>

<style lang="scss">
.card-menu {
  position: fixed;
  z-index: 120;
  display: flex;
  min-width: 160px;
  flex-direction: column;
  gap: 2px;
  padding: 6px;
  border: 1px solid var(--line-strong);
  border-radius: 12px;
  background: var(--float, var(--panel));
  box-shadow: 0 18px 40px rgb(0 0 0 / 45%);
}

.card-menu-item {
  display: flex;
  width: 100%;
  min-height: 36px;
  align-items: center;
  gap: 9px;
  padding: 7px 10px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--text);
  font-size: var(--text-sm);
  text-align: left;
  cursor: pointer;
  transition: background-color 0.15s;

  &:hover {
    background: var(--control);
  }
}
</style>

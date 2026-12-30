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

      <GkTag v-if="movie.code" class="code" :title="`番号：${movie.code}`">
        {{ movie.code }}
      </GkTag>

      <GkTag v-if="episodeTag" class="code ep" :title="`剧集：${episodeTag}`">
        {{ episodeTag }}
      </GkTag>

      <div class="tools">
        <button
          v-if="movie.has_file"
          class="tool"
          type="button"
          title="播放影片"
          aria-label="播放影片"
          @click.stop="emit('play', movie)"
        >
          <Icon name="playerPlayFilled" :size="14" filled />
        </button>
        <button
          v-if="admin"
          class="tool"
          type="button"
          title="编辑影片"
          aria-label="编辑影片"
          @click.stop="emit('edit', movie)"
        >
          <Icon name="edit" :size="14" />
        </button>
      </div>

      <span v-if="movie.rating" class="score" :title="`评分 ${movie.rating.toFixed(1)}`">
        <Icon name="star" :size="11" filled />
        {{ movie.rating.toFixed(1) }}
      </span>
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
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import Icon from './Icon.vue'
import GkTag from './geek-ui/GkTag.vue'
import type { Movie } from '../types'
import { codeParts, mediaUrl } from '../utils/format'

const props = defineProps<{
  movie: Movie
  admin?: boolean
}>()

const emit = defineEmits<{
  edit: [movie: Movie]
  play: [movie: Movie]
}>()

const router = useRouter()
const loaded = ref(false)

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

.card .code,
.card .score {
  position: absolute;
  z-index: 1;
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

.card .code {
  top: 8px;
  left: 8px;
  color: #fff;
  letter-spacing: 0.03em;
}

.card .score {
  right: 8px;
  bottom: 8px;
  color: var(--gold);
}

.card .tools {
  position: absolute;
  z-index: 1;
  top: 8px;
  right: 8px;
  display: flex;
  flex-direction: column;
  gap: 6px;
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
    background 0.15s;

  &:hover {
    background: rgba(0, 0, 0, 0.78);
    transform: scale(1.08);
  }

  &:active {
    transform: scale(0.94);
  }
}

@media (hover: hover) {
  .card .tool {
    opacity: 0;
  }

  .card:hover .tool,
  .card:focus-within .tool {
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
}
</style>

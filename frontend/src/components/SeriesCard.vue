<template>
  <article class="series-card" @click="goDetail">
    <div class="cover">
      <div v-if="!series.cover" class="ph" aria-hidden="true">
        {{ avatarInitial(series.title) }}
      </div>
      <img
        v-else
        :src="mediaUrl(series.cover)"
        alt=""
        loading="lazy"
        referrerpolicy="no-referrer"
      />

      <div class="corner tr">
        <button
          class="tool fav"
          :class="{ on: favorite }"
          type="button"
          :title="favorite ? '取消收藏' : '收藏'"
          :aria-label="favorite ? '取消收藏' : '收藏'"
          :aria-pressed="favorite"
          :disabled="saving"
          @click.stop="toggleFavorite"
        >
          <Icon name="heart" :size="15" :filled="favorite" />
        </button>
        <button
          class="tool watched"
          :class="{ on: watched }"
          type="button"
          :title="watched ? '取消已观看' : '标记为已观看'"
          :aria-label="watched ? '取消已观看' : '标记为已观看'"
          :aria-pressed="watched"
          :disabled="saving"
          @click.stop="toggleWatched"
        >
          <Icon name="eye" :size="15" />
        </button>
        <button class="tool" type="button" title="更多" aria-label="更多" @click.stop="goDetail">
          <Icon name="dots" :size="16" />
        </button>
      </div>

      <button
        class="play"
        type="button"
        title="查看剧集"
        aria-label="查看剧集"
        @click.stop="goDetail"
      >
        <Icon name="playerPlayFilled" :size="28" filled />
      </button>

      <div class="corner br">
        <span v-if="series.rating" class="pill score" :title="`评分 ${series.rating.toFixed(1)}`">
          <Icon name="star" :size="11" filled />
          {{ series.rating.toFixed(1) }}
        </span>
      </div>
    </div>
    <div class="body">
      <h3 class="title" :title="series.title">{{ series.title || '未命名剧集' }}</h3>
      <div class="sub">
        <span>{{ series.first_air_date ? series.first_air_date.slice(0, 4) : '未知年份' }}</span>
        <span v-if="series.episode_count"
          >{{ series.season_count }} 季 · {{ series.episode_count }} 集</span
        >
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import Icon from './Icon.vue'
import { seriesApi } from '../services/api'
import { useUiStore } from '../stores/ui'
import type { Series } from '../types'
import { avatarInitial, mediaUrl } from '../utils/format'

const props = defineProps<{ series: Series }>()
const emit = defineEmits<{ updated: [series: Series] }>()
const router = useRouter()
const ui = useUiStore()
const watched = ref(props.series.watched)
const favorite = ref(props.series.favorite)
const saving = ref(false)

watch(
  () => props.series,
  (series) => {
    watched.value = series.watched
    favorite.value = series.favorite
  },
)

function goDetail() {
  void router.push({ name: 'series-detail', params: { id: props.series.id } })
}

async function toggleWatched() {
  if (saving.value) return
  const next = !watched.value
  saving.value = true
  try {
    const updated = await seriesApi.setWatched(props.series.id, next)
    watched.value = updated.watched
    favorite.value = updated.favorite
    emit('updated', updated)
    ui.pushToast(next ? '已标记为已观看' : '已取消观看标记')
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    saving.value = false
  }
}

async function toggleFavorite() {
  if (saving.value) return
  const next = !favorite.value
  saving.value = true
  try {
    const updated = await seriesApi.setFavorite(props.series.id, next)
    watched.value = updated.watched
    favorite.value = updated.favorite
    emit('updated', updated)
    ui.pushToast(next ? '已收藏剧集' : '已取消收藏')
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    saving.value = false
  }
}
</script>

<style scoped lang="scss">
.series-card {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--card);
  cursor: pointer;
  transition: border-color 0.2s;

  &:hover {
    border-color: var(--line-strong);
  }
}

.cover {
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

  img {
    position: absolute;
    inset: 0;
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .ph {
    position: absolute;
    inset: 0;
    display: grid;
    place-items: center;
    color: rgb(44, 46, 55);
    font-size: 2.5rem;
    font-weight: 800;
  }
}

.corner {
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

.pill {
  display: inline-flex;
  height: 22px;
  align-items: center;
  gap: 3px;
  padding: 0 8px;
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.72);
  color: #fff;
  font-size: var(--text-xs);
  font-variant-numeric: tabular-nums;
  font-weight: 600;
}

.score {
  color: var(--gold);
}

.tool {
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
    background: rgba(0, 0, 0, 0.72);
    color: var(--accent);
  }
}

.play {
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
  .tool,
  .play {
    opacity: 0;
  }

  .series-card:hover .tool,
  .series-card:focus-within .tool,
  .series-card:hover .play,
  .series-card:focus-within .play,
  .tool.on {
    opacity: 1;
  }
}

.body {
  display: flex;
  flex: 1 1 0%;
  flex-direction: column;
  gap: 7px;
  padding: 12px;

  .title {
    display: -webkit-box;
    min-height: 2.9em;
    margin: 0;
    overflow: hidden;
    font-size: var(--text-base);
    font-weight: 600;
    line-height: 1.45;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
  }

  .sub {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 8px;
    color: var(--muted);
    font-size: var(--text-xs);
    font-variant-numeric: tabular-nums;
  }
}

@media (width <= 760px) {
  .cover {
    aspect-ratio: 0.75 / 1;
  }

  .tool {
    width: 34px;
    height: 34px;
  }

  .play {
    width: 64px;
    height: 64px;
  }
}
</style>

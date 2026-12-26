<template>
  <article class="card" @click="emit('open', movie)">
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

      <span v-if="movie.code" class="code" :title="`影片代码：${movie.code}`">
        {{ movie.code }}
      </span>

      <div class="tools">
        <button
          v-if="movie.has_file"
          class="tool"
          type="button"
          title="播放影片"
          aria-label="播放影片"
          @click.stop="emit('play', movie)"
        >
          <Icon name="play" :size="14" filled />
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

      <div class="corner">
        <span class="badge" :class="scraped ? 'success' : 'warn'">
          {{ scraped ? '已刮削' : '未刮削' }}
        </span>
      </div>
    </div>

    <div class="body">
      <h3 class="title" :title="movie.title">{{ movie.title || '未命名影片' }}</h3>
      <p v-if="showOriginal" class="original" :title="movie.original_title">
        {{ movie.original_title }}
      </p>

      <div v-if="movie.actors.length" class="who">
        <div class="tags">
          <span v-for="actor in movie.actors.slice(0, 4)" :key="`${actor.actor_id}-${actor.job}`" class="tag">
            <span class="tag-name" :title="actorTitle(actor)">
              {{ actor.name_cn || actor.name_original }}
            </span>
          </span>
          <span v-if="movie.actors.length > 4" class="tag more">+{{ movie.actors.length - 4 }}</span>
        </div>
      </div>

      <div class="sub">
        <span class="meta">
          <span class="date">{{ movie.release_date || '未知日期' }}</span>
          <template v-if="movie.country">
            <span class="sep" aria-hidden="true">·</span>
            <span>{{ movie.country }}</span>
          </template>
        </span>
        <span v-if="movie.certification" class="cert">{{ movie.certification }}</span>
      </div>

      <div v-if="movie.categories.length" class="cats">
        <span
          v-for="category in movie.categories.slice(0, 3)"
          :key="category.id"
          class="cat"
        >
          {{ category.display_name || category.raw_name }}
        </span>
      </div>

      <div class="actions">
        <button class="btn detail-btn" type="button" @click.stop="emit('open', movie)">
          <Icon name="eye" :size="13" />
          查看详情
        </button>
        <button
          v-if="movie.has_file"
          class="btn play-btn"
          type="button"
          @click.stop="emit('play', movie)"
        >
          <Icon name="play" :size="12" filled />
          播放
        </button>
        <button
          v-else-if="admin"
          class="btn play-btn"
          type="button"
          @click.stop="emit('edit', movie)"
        >
          <Icon name="edit" :size="12" />
          编辑
        </button>
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import Icon from './Icon.vue'
import type { ActorLink, Movie } from '../types'
import { codeParts, mediaUrl } from '../utils/format'

const props = defineProps<{
  movie: Movie
  admin?: boolean
}>()

const emit = defineEmits<{
  open: [movie: Movie]
  edit: [movie: Movie]
  play: [movie: Movie]
}>()

const loaded = ref(false)

watch(
  () => props.movie.cover,
  () => {
    loaded.value = false
  },
)

const coverUrl = computed(() => mediaUrl(props.movie.cover))
const parts = computed(() => codeParts(props.movie.code))
const scraped = computed(() => Boolean(props.movie.scrape_source_id))
const showOriginal = computed(
  () => Boolean(props.movie.original_title) && props.movie.original_title !== props.movie.title,
)

function actorTitle(actor: ActorLink): string {
  const name = actor.name_cn || actor.name_original
  return [name, actor.job, actor.character].filter(Boolean).join(' · ')
}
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

.card .corner {
  position: absolute;
  z-index: 1;
  bottom: 8px;
  left: 8px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.card .corner .badge {
  height: 22px;
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.72);

  &.success {
    color: var(--success);
  }

  &.warn {
    color: var(--warn);
  }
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

.card .original {
  margin: -4px 0 0;
  overflow: hidden;
  color: var(--muted);
  font-size: var(--text-xs);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card .who {
  display: flex;
  min-height: 22px;
  align-items: center;
  gap: 8px;
}

.card .tags {
  display: flex;
  min-width: 0;
  flex: 1 1 0%;
  gap: 4px;
  overflow-x: auto;
  scrollbar-width: none;
  user-select: none;

  &::-webkit-scrollbar {
    display: none;
  }
}

.card .tag {
  display: inline-flex;
  height: 22px;
  flex: 0 0 auto;
  align-items: center;
  border-radius: 999px;
  background: var(--chip);
  color: var(--text);
  font-size: var(--text-xs);
  transition:
    background-color 0.15s,
    color 0.15s;
}

.card .tag .tag-name {
  padding: 0 8px;
  line-height: 22px;
  white-space: nowrap;
}

.card .tag.more {
  padding: 0 8px;
  color: var(--muted);
}

@media (hover: hover) {
  .card .tag:hover {
    background: var(--accent-soft);
    color: var(--accent);
  }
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

.card .cats {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  min-height: 20px;
}

.card .cat {
  padding: 0 7px;
  border-radius: 5px;
  background: rgba(122, 167, 255, 0.1);
  color: rgb(190, 208, 255);
  font-size: var(--text-2xs);
  line-height: 20px;
}

.card .actions {
  display: grid;
  grid-template-columns: 1fr auto;
  gap: 6px;
  margin-top: auto;
  padding-top: 6px;
}

.card .btn {
  display: inline-flex;
  height: 30px;
  min-width: 0;
  align-items: center;
  justify-content: center;
  gap: 4px;
  padding: 0 8px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--control);
  color: var(--text);
  font-size: var(--text-xs);
  white-space: nowrap;
  cursor: pointer;
  transition:
    border-color 0.15s,
    color 0.15s,
    background 0.15s,
    scale 0.1s ease-out;

  &:active {
    scale: 0.97;
  }
}

.card .detail-btn {
  color: var(--muted);
  background: rgba(255, 255, 255, 0.024);
  border-color: rgba(255, 255, 255, 0.07);
}

.card .play-btn {
  border-color: rgba(122, 167, 255, 0.24);
  background: var(--blue-soft);
  color: var(--blue);
  font-weight: 600;
}

@media (hover: hover) {
  .card .detail-btn:hover {
    border-color: var(--line-strong);
    background: var(--control);
    color: var(--text);
  }

  .card .play-btn:hover {
    border-color: var(--blue);
    background: rgba(122, 167, 255, 0.2);
    color: rgb(159, 192, 255);
  }
}

@media (width <= 760px) {
  .card .cover {
    aspect-ratio: 0.75 / 1;
  }

  .card .tool {
    width: 34px;
    height: 34px;
  }

  .card .btn {
    height: 38px;
  }
}
</style>

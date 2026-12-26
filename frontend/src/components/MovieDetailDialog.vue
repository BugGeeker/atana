<template>
  <ModalDialog
    :open="open"
    :title="detail?.title || '影片详情'"
    dialog-class="wide"
    @close="emit('close')"
  >
    <div v-if="detail" class="detail">
      <div
        class="hero"
        :style="backdropStyle"
      >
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
              <span v-if="detail.code" class="badge accent">{{ detail.code }}</span>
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
      </div>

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

    <template #footer>
      <button
        v-if="auth.isAdmin"
        type="button"
        class="replica-btn danger footer-left"
        @click="removeMovie"
      >
        <Icon name="trash" :size="14" />
        删除
      </button>
      <button v-if="detail && auth.isAdmin" type="button" class="replica-btn" @click="emit('edit', detail)">
        <Icon name="edit" :size="14" />
        编辑
      </button>
      <button
        v-if="detail && auth.isAdmin"
        type="button"
        class="replica-btn"
        @click="scrapeOpen = true"
      >
        <Icon name="sparkles" :size="14" />
        刮削
      </button>
      <button
        v-if="detail && auth.isAdmin"
        type="button"
        class="replica-btn"
        @click="translateOpen = true"
      >
        <Icon name="translate" :size="14" />
        翻译
      </button>
      <button
        v-if="detail"
        type="button"
        class="replica-btn"
        @click="subtitleOpen = true"
      >
        <Icon name="subtitles" :size="14" />
        字幕
        <b v-if="detail.subtitles?.length" class="foot-count">{{ detail.subtitles.length }}</b>
      </button>
      <template v-if="detail && detail.has_file">
        <button type="button" class="replica-btn accent" @click="emit('play', detail, 'transcode')">
          <Icon name="wave" :size="14" />
          转码
        </button>
        <button type="button" class="replica-btn primary" @click="emit('play', detail, 'direct')">
          <Icon name="play" :size="13" filled />
          播放
        </button>
      </template>
      <button v-else type="button" class="replica-btn" @click="emit('close')">关闭</button>
    </template>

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
  </ModalDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import ModalDialog from './ModalDialog.vue'
import Icon from './Icon.vue'
import ScrapeDialog from './ScrapeDialog.vue'
import SubtitleDialog from './SubtitleDialog.vue'
import TranslateDialog from './TranslateDialog.vue'
import { moviesApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Movie } from '../types'
import {
  avatarInitial,
  codeParts,
  formatDateTime,
  formatDuration,
  formatFileSize,
  mediaUrl,
} from '../utils/format'

const props = defineProps<{
  open: boolean
  movie: Movie | null
}>()

const emit = defineEmits<{
  close: []
  edit: [movie: Movie]
  play: [movie: Movie, mode: 'direct' | 'transcode']
  updated: [movie: Movie]
  deleted: [id: number]
}>()

const auth = useAuthStore()
const ui = useUiStore()
const detail = ref<Movie | null>(null)
const error = ref('')
const scrapeOpen = ref(false)
const translateOpen = ref(false)
const subtitleOpen = ref(false)

const coverUrl = computed(() => mediaUrl(detail.value?.cover))
const logoUrl = computed(() => mediaUrl(detail.value?.logo))
const scraped = computed(() => Boolean(detail.value?.scrape_source_id))
const parts = computed(() => codeParts(detail.value?.code || ''))
const backdropStyle = computed(() => {
  const url = mediaUrl(detail.value?.backdrop)
  return url ? { backgroundImage: `linear-gradient(180deg, rgba(23,24,29,0.25), var(--panel)), url("${url}")` } : {}
})
const durationText = computed(() => {
  const movie = detail.value
  if (!movie) return '—'
  const partsList: string[] = []
  if (movie.duration) partsList.push(formatDuration(movie.duration))
  if (movie.width && movie.height) partsList.push(`${movie.width}×${movie.height}`)
  return partsList.length ? partsList.join(' · ') : '—'
})

async function refresh(id: number, initial: Movie | null) {
  error.value = ''
  detail.value = initial ?? null
  try {
    detail.value = await moviesApi.get(id)
  } catch (err) {
    error.value = (err as Error).message
  }
}

watch(
  [() => props.open, () => props.movie?.id],
  ([open, id]) => {
    if (!open || !id) {
      detail.value = null
      return
    }
    scrapeOpen.value = false
    translateOpen.value = false
    subtitleOpen.value = false
    void refresh(id, props.movie)
  },
  { immediate: true },
)

function onUpdated(movie: Movie) {
  detail.value = movie
  emit('updated', movie)
}

async function removeMovie() {
  if (!detail.value) return
  const confirmed = await ui.confirm(
    `确定删除影片「${detail.value.title}」吗？该操作同时会删除关联的字幕、演员与分类关系。`,
    { title: '删除影片', confirmText: '删除' },
  )
  if (!confirmed) return
  try {
    const id = detail.value.id
    await moviesApi.remove(id)
    ui.pushToast('影片已删除')
    emit('deleted', id)
    emit('close')
  } catch (err) {
    error.value = (err as Error).message
  }
}
</script>

<style scoped lang="scss">
.detail {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.hero {
  margin: -20px -22px 0;
  padding: 22px;
  background-color: var(--panel);
  background-position: center;
  background-size: cover;
  border-bottom: 1px solid var(--line);
}

.hero-inner {
  display: flex;
  gap: 20px;
  align-items: flex-start;
}

.poster {
  width: 190px;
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
    font-size: 1.5rem;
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

.footer-left {
  margin-right: auto;
}

.foot-count {
  min-width: 18px;
  padding: 0 5px;
  border-radius: 999px;
  background: var(--accent);
  color: var(--on-accent);
  font-size: var(--text-2xs);
  line-height: 18px;
  text-align: center;
}

@media (width <= 760px) {
  .hero {
    margin: -16px -16px 0;
    padding: 16px;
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
}
</style>

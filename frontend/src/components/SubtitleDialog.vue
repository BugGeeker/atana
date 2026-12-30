<template>
  <GkDialog :open="open" title="字幕管理" size="large" @close="emit('close')">
    <div class="subtitle-panel">
      <section class="block">
        <div class="block-head">
          <h3>已下载字幕</h3>
          <GkTag>{{ subtitles.length }}</GkTag>
        </div>
        <div v-if="subtitles.length" class="sub-list">
          <div v-for="subtitle in subtitles" :key="subtitle.id" class="sub-item">
            <span class="sub-icon" aria-hidden="true">
              <Icon name="subtitles" :size="15" />
            </span>
            <div class="sub-text">
              <b :title="subtitle.title">{{ subtitle.title }}</b>
              <small>
                {{ subtitle.language || '未知语言' }} ·
                {{ (subtitle.format || 'srt').toUpperCase() }} · {{ subtitle.source }} ·
                {{ formatDateTime(subtitle.created_at) }}
              </small>
            </div>
            <GkTag variant="blue">{{ subtitle.language || '—' }}</GkTag>
            <button
              v-if="auth.isAdmin"
              type="button"
              class="icon-btn danger"
              title="删除字幕"
              aria-label="删除字幕"
              @click="removeSubtitle(subtitle)"
            >
              <Icon name="trash" :size="14" />
            </button>
          </div>
        </div>
        <p v-else class="muted-tip">尚未下载字幕，可在下方搜索并下载外部字幕。</p>
      </section>

      <section class="block">
        <div class="block-head">
          <h3>在线搜索</h3>
          <div class="search-row">
            <input
              v-model="query"
              class="input"
              :placeholder="movie?.code || movie?.original_title || movie?.title || '片名 / 番号'"
              :disabled="searching"
              @keydown.enter="search"
            />
            <gk-select v-model="language" class="lang-select" :disabled="searching">
              <gk-select-option value="">任意语言</gk-select-option>
              <gk-select-option value="zh">中文</gk-select-option>
              <gk-select-option value="en">英文</gk-select-option>
              <gk-select-option value="ja">日文</gk-select-option>
              <gk-select-option value="ko">韩文</gk-select-option>
            </gk-select>
            <button
              type="button"
              class="replica-btn primary"
              :disabled="searching || !movie"
              @click="search"
            >
              <Icon v-if="!searching" name="search" :size="14" />
              {{ searching ? '搜索中…' : '搜索字幕' }}
            </button>
          </div>
        </div>

        <p class="dialog-note">
          已启用字幕源：{{ enabledSourceNames || '无' }}。搜索将并发请求所有启用的字幕源。
        </p>

        <div v-if="errors.length" class="error-list">
          <p v-for="item in errors" :key="item.source" class="dialog-note error">
            {{ item.source }}：{{ item.error }}
          </p>
        </div>

        <div v-if="candidates.length" class="candidate-list">
          <div
            v-for="(item, index) in candidates"
            :key="`${item.source_id}-${index}`"
            class="candidate"
          >
            <div class="candidate-main">
              <b :title="item.title">{{ item.title }}</b>
              <small>
                {{ item.source }} · {{ item.language || 'auto' }} ·
                {{ (item.format || 'srt').toUpperCase() }}
                <template v-if="item.score"> · 评分 {{ item.score }}</template>
              </small>
            </div>
            <button
              type="button"
              class="replica-btn small accent"
              :disabled="downloadingKey === candidateKey(item, index)"
              @click="download(item, index)"
            >
              <Icon name="download" :size="12" />
              {{ downloadingKey === candidateKey(item, index) ? '下载中…' : '下载' }}
            </button>
          </div>
        </div>
        <p v-else-if="searched && !searching" class="muted-tip">
          没有找到匹配的字幕，试试更换关键词或检查字幕源配置。
        </p>
      </section>

      <p v-if="error" class="dialog-note error">{{ error }}</p>
    </div>

    <template #footer>
      <button type="button" class="replica-btn" @click="emit('close')">关闭</button>
    </template>
  </GkDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import GkDialog from './geek-ui/GkDialog.vue'
import GkTag from './geek-ui/GkTag.vue'
import Icon from './Icon.vue'
import { moviesApi, subtitleSourcesApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Movie, Subtitle, SubtitleCandidate } from '../types'
import { formatDateTime } from '../utils/format'

const props = defineProps<{
  open: boolean
  movie: Movie | null
}>()

const emit = defineEmits<{
  close: []
  updated: [movie: Movie]
}>()

const auth = useAuthStore()
const ui = useUiStore()
const subtitles = ref<Subtitle[]>([])
const query = ref('')
const language = ref('')
const candidates = ref<SubtitleCandidate[]>([])
const errors = ref<{ source: string; error: string }[]>([])
const searching = ref(false)
const searched = ref(false)
const downloadingKey = ref('')
const error = ref('')
const enabledSourceNames = ref('')

const movieId = computed(() => props.movie?.id ?? 0)

async function loadSubtitles() {
  if (!movieId.value) return
  const result = await moviesApi.subtitles(movieId.value)
  subtitles.value = result.items
}

function syncMovie() {
  if (!props.movie) return
  emit('updated', { ...props.movie, subtitles: [...subtitles.value] })
}

watch(
  () => props.open,
  async (open) => {
    if (!open) return
    error.value = ''
    candidates.value = []
    errors.value = []
    searched.value = false
    query.value = ''
    language.value = ''
    try {
      await loadSubtitles()
      const sources = await subtitleSourcesApi.list()
      const enabled = sources.items.filter((source) => source.enabled)
      enabledSourceNames.value = enabled.map((source) => source.name).join('、')
    } catch (err) {
      error.value = (err as Error).message
    }
  },
)

function candidateKey(item: SubtitleCandidate, index: number) {
  return `${item.source_id}-${index}`
}

async function search() {
  if (!movieId.value || searching.value) return
  searching.value = true
  searched.value = true
  error.value = ''
  candidates.value = []
  errors.value = []
  try {
    const result = await moviesApi.searchSubtitles(movieId.value, {
      query: query.value.trim() || undefined,
      language: language.value || undefined,
    })
    candidates.value = result.items
    errors.value = result.errors
    if (!result.items.length && !result.errors.length) {
      ui.pushToast('没有找到匹配的字幕')
    }
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    searching.value = false
  }
}

async function download(item: SubtitleCandidate, index: number) {
  if (!movieId.value) return
  const key = candidateKey(item, index)
  if (downloadingKey.value) return
  downloadingKey.value = key
  error.value = ''
  try {
    await moviesApi.downloadSubtitle(movieId.value, {
      source_id: item.source_id,
      title: item.title,
      language: item.language,
      format: item.format,
      url: item.url,
      direct: item.direct,
    })
    await loadSubtitles()
    syncMovie()
    ui.pushToast('字幕下载成功')
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    downloadingKey.value = ''
  }
}

async function removeSubtitle(subtitle: Subtitle) {
  const confirmed = await ui.confirm(`确定删除字幕「${subtitle.title}」吗？`, { title: '删除字幕' })
  if (!confirmed) return
  try {
    await moviesApi.deleteSubtitle(subtitle.id)
    await loadSubtitles()
    syncMovie()
    ui.pushToast('字幕已删除')
  } catch (err) {
    error.value = (err as Error).message
  }
}
</script>

<style scoped lang="scss">
.subtitle-panel {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.block {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.block-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;

  h3 {
    margin: 0;
    font-size: var(--text-base);
  }
}

.search-row {
  display: flex;
  flex: 1 1 100%;
  flex-wrap: wrap;
  gap: 8px;

  .input {
    flex: 1 1 220px;
  }

  .lang-select {
    width: 120px;
  }
}

.sub-list,
.candidate-list {
  display: grid;
  gap: 8px;
}

.sub-item,
.candidate {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.02);
}

.sub-icon {
  display: grid;
  width: 34px;
  height: 34px;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 9px;
  background: var(--chip);
  color: var(--muted);
}

.sub-text,
.candidate-main {
  display: grid;
  flex: 1 1 0%;
  gap: 3px;
  min-width: 0;

  b {
    overflow: hidden;
    font-size: var(--text-sm);
    font-weight: 600;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  small {
    color: var(--muted);
    font-size: var(--text-xs);
  }
}

.error-list {
  display: grid;
  gap: 6px;
}

.muted-tip {
  margin: 0;
  color: var(--muted);
  font-size: var(--text-xs);
}
</style>

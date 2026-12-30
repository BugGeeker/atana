<template>
  <GkDialog :open="open" title="刮削元数据" @close="emit('close')">
    <div class="scrape-form">
      <p class="dialog-note">
        先搜索并选择合适的条目，再将其片名、简介、封面、评分、分类与演员应用到当前影片。
      </p>
      <label class="field">
        <span>刮削源</span>
        <gk-select v-model.number="sourceId" :disabled="busy">
          <gk-select-option :value="0">使用默认（按优先级自动选择）</gk-select-option>
          <gk-select-option
            v-for="source in sources"
            :key="source.id"
            :value="source.id"
            :disabled="!source.enabled"
          >
            {{ source.name }} · {{ scrapeTypeLabels[source.type] || source.type
            }}{{ source.enabled ? '' : '（已停用）' }}
          </gk-select-option>
        </gk-select>
      </label>
      <label class="field">
        <span>搜索关键词（可选）</span>
        <div class="query-row">
          <input
            v-model="query"
            class="input"
            :placeholder="defaultQuery || '片名、原始片名或番号'"
            :disabled="busy"
            @keyup.enter="search"
          />
          <button
            type="button"
            class="replica-btn primary"
            :disabled="busy || !movie"
            @click="search"
          >
            <Icon v-if="!searching" name="search" :size="14" />
            {{ searching ? '搜索中…' : '搜索' }}
          </button>
        </div>
      </label>
      <p v-if="error" class="dialog-note error">{{ error }}</p>
      <p v-if="message" class="dialog-note success">{{ message }}</p>
    </div>

    <div v-if="candidates.length" class="results">
      <div v-for="candidate in candidates" :key="candidate.id" class="result">
        <div class="poster">
          <img
            v-if="candidate.cover"
            :src="mediaUrl(candidate.cover)"
            alt=""
            loading="lazy"
            referrerpolicy="no-referrer"
            @error="onCoverError"
          />
          <span>{{ (candidate.title || '?').slice(0, 1) }}</span>
        </div>
        <div class="info">
          <div class="head">
            <h3 :title="candidate.title">{{ candidate.title || '未命名结果' }}</h3>
            <span v-if="candidate.rating" class="rating">
              <Icon name="star" :size="11" filled />
              {{ candidate.rating.toFixed(1) }}
            </span>
          </div>
          <p
            v-if="candidate.original_title && candidate.original_title !== candidate.title"
            class="original"
          >
            {{ candidate.original_title }}
          </p>
          <p v-if="candidate.year || candidate.source_url" class="sub">
            <span v-if="candidate.year">{{ candidate.year }}</span>
            <span v-if="candidate.year && candidate.source_url" class="sep" aria-hidden="true"
              >·</span
            >
            <a
              v-if="candidate.source_url"
              :href="candidate.source_url"
              target="_blank"
              rel="noreferrer"
              class="source-link"
            >
              来源页面
            </a>
          </p>
          <p v-if="candidate.overview" class="overview" :title="candidate.overview">
            {{ candidate.overview }}
          </p>
        </div>
        <button
          type="button"
          class="replica-btn primary apply-btn"
          :disabled="busy"
          @click="apply(candidate)"
        >
          {{ applyingId === candidate.id ? '应用中…' : '应用' }}
        </button>
      </div>
    </div>
    <p v-else-if="searched && !busy" class="dialog-note empty">
      未找到匹配结果，请尝试更换关键词或刮削源。
    </p>

    <template #footer>
      <button type="button" class="replica-btn" :disabled="busy" @click="emit('close')">
        关闭
      </button>
    </template>
  </GkDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import GkDialog from './geek-ui/GkDialog.vue'
import Icon from './Icon.vue'
import { moviesApi, scrapeSourcesApi } from '../services/api'
import { useUiStore } from '../stores/ui'
import type { Movie, ScrapeCandidate, ScrapeSource } from '../types'
import { mediaUrl, scrapeTypeLabels } from '../utils/format'

const props = defineProps<{
  open: boolean
  movie: Movie | null
}>()

const emit = defineEmits<{
  close: []
  updated: [movie: Movie]
}>()

const ui = useUiStore()
const sources = ref<ScrapeSource[]>([])
const sourceId = ref(0)
const query = ref('')
const searching = ref(false)
const applyingId = ref('')
const candidates = ref<ScrapeCandidate[]>([])
const searched = ref(false)
const error = ref('')
const message = ref('')
const applySourceId = ref(0)
const applyQuery = ref('')

const busy = computed(() => searching.value || Boolean(applyingId.value))
const defaultQuery = computed(() => props.movie?.original_title || props.movie?.title || '')

function resetResults() {
  candidates.value = []
  searched.value = false
  error.value = ''
  message.value = ''
  applyingId.value = ''
}

watch(
  () => props.open,
  async (open) => {
    if (!open) return
    query.value = ''
    sourceId.value = 0
    resetResults()
    try {
      const result = await scrapeSourcesApi.list()
      sources.value = result.items
    } catch {
      sources.value = []
    }
  },
)

watch(sourceId, () => {
  if (!searching.value && !applyingId.value) resetResults()
})

async function search() {
  if (!props.movie || busy.value) return
  searching.value = true
  candidates.value = []
  searched.value = false
  error.value = ''
  message.value = ''
  const keyword = query.value.trim()
  try {
    const result = await moviesApi.scrapeSearch(props.movie.id, {
      source_id: sourceId.value || undefined,
      query: keyword || undefined,
    })
    candidates.value = result.items
    applySourceId.value = result.source_id
    applyQuery.value = keyword
    searched.value = true
    if (!result.items.length) {
      message.value = `「${result.provider}」未返回匹配结果。`
    }
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    searching.value = false
  }
}

async function apply(candidate: ScrapeCandidate) {
  if (!props.movie || busy.value) return
  applyingId.value = candidate.id
  error.value = ''
  message.value = ''
  try {
    const result = await moviesApi.scrape(props.movie.id, {
      source_id: applySourceId.value || undefined,
      query: applyQuery.value || undefined,
      candidate_id: candidate.id,
    })
    emit('updated', result.movie)
    message.value = `已应用「${candidate.title || '所选结果'}」的元数据，共 ${result.movie.categories.length} 个分类、${result.movie.actors.length} 位演职人员。`
    ui.pushToast('刮削完成')
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    applyingId.value = ''
  }
}

function onCoverError(event: Event) {
  const img = event.target as HTMLImageElement | null
  if (img) img.style.display = 'none'
}
</script>

<style scoped lang="scss">
.scrape-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.query-row {
  display: flex;
  align-items: stretch;
  gap: 8px;

  .input {
    flex: 1 1 auto;
    min-width: 0;
  }

  .replica-btn {
    flex: 0 0 auto;
  }
}

.results {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 16px;
}

.result {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 10px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.02);
}

.poster {
  position: relative;
  display: grid;
  flex: 0 0 auto;
  width: 68px;
  aspect-ratio: 0.7 / 1;
  place-items: center;
  overflow: hidden;
  border-radius: 8px;
  background: linear-gradient(160deg, rgb(28, 34, 51), rgb(42, 47, 69));
  color: var(--muted);
  font-size: 22px;
  font-weight: 700;

  img {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
}

.info {
  display: flex;
  flex: 1 1 auto;
  min-width: 0;
  flex-direction: column;
  gap: 4px;
}

.head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;

  h3 {
    margin: 0;
    font-size: var(--text-base);
    font-weight: 600;
    line-height: 1.35;
    overflow-wrap: anywhere;
  }
}

.rating {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 3px;
  color: var(--gold);
  font-size: var(--text-xs);
  font-variant-numeric: tabular-nums;
}

.original {
  margin: 0;
  color: var(--muted);
  font-size: var(--text-xs);
}

.sub {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  color: var(--muted);
  font-size: var(--text-xs);

  .sep {
    opacity: 0.5;
  }
}

.source-link {
  color: var(--blue);
  text-decoration: none;

  &:hover {
    text-decoration: underline;
  }
}

.overview {
  display: -webkit-box;
  margin: 2px 0 0;
  overflow: hidden;
  color: var(--muted);
  font-size: var(--text-base);
  line-height: 1.6;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.apply-btn {
  flex: 0 0 auto;
  align-self: center;
}

.empty {
  margin-top: 14px;
}

@media (max-width: 560px) {
  .result {
    flex-wrap: wrap;
  }

  .apply-btn {
    width: 100%;
  }
}
</style>

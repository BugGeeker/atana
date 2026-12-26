<template>
  <ModalDialog :open="open" title="刮削元数据" dialog-class="small" @close="emit('close')">
    <div class="scrape-form">
      <p class="dialog-note">
        将根据片名或影片代码在所选刮削源中检索，并回填片名、简介、封面、评分、分类与演员。
      </p>
      <label class="field">
        <span>刮削源</span>
        <select v-model.number="sourceId" class="select" :disabled="busy">
          <option :value="0">使用默认（按优先级自动选择）</option>
          <option v-for="source in sources" :key="source.id" :value="source.id" :disabled="!source.enabled">
            {{ source.name }} · {{ scrapeTypeLabels[source.type] || source.type }}{{ source.enabled ? '' : '（已停用）' }}
          </option>
        </select>
      </label>
      <label class="field">
        <span>搜索关键词（可选）</span>
        <input
          v-model="query"
          class="input"
          :placeholder="defaultQuery || '片名、原始片名或影片代码'"
          :disabled="busy"
        />
      </label>
      <p v-if="error" class="dialog-note error">{{ error }}</p>
      <p v-if="message" class="dialog-note success">{{ message }}</p>
    </div>
    <template #footer>
      <button type="button" class="replica-btn" :disabled="busy" @click="emit('close')">关闭</button>
      <button type="button" class="replica-btn primary" :disabled="busy || !movie" @click="run">
        <Icon v-if="!busy" name="sparkles" :size="14" />
        {{ busy ? '刮削中…' : '开始刮削' }}
      </button>
    </template>
  </ModalDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import ModalDialog from './ModalDialog.vue'
import Icon from './Icon.vue'
import { moviesApi, scrapeSourcesApi } from '../services/api'
import { useUiStore } from '../stores/ui'
import type { Movie, ScrapeSource } from '../types'
import { scrapeTypeLabels } from '../utils/format'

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
const busy = ref(false)
const error = ref('')
const message = ref('')

const defaultQuery = computed(() => props.movie?.original_title || props.movie?.title || '')

watch(
  () => props.open,
  async (open) => {
    if (!open) return
    error.value = ''
    message.value = ''
    query.value = ''
    sourceId.value = 0
    try {
      const result = await scrapeSourcesApi.list()
      sources.value = result.items
    } catch {
      sources.value = []
    }
  },
)

async function run() {
  if (!props.movie || busy.value) return
  busy.value = true
  error.value = ''
  message.value = ''
  try {
    const result = await moviesApi.scrape(props.movie.id, {
      source_id: sourceId.value || undefined,
      query: query.value.trim() || undefined,
    })
    emit('updated', result.movie)
    message.value = `已通过「${result.provider}」完成刮削，共 ${result.movie.categories.length} 个分类、${result.movie.actors.length} 位演职人员。`
    ui.pushToast('刮削完成')
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    busy.value = false
  }
}
</script>

<style scoped lang="scss">
.scrape-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
</style>

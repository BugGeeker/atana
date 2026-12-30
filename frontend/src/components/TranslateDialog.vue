<template>
  <GkDialog
    :open="open"
    title="翻译片名、简介与分类"
    size="small"
    @close="emit('close')"
  >
    <div class="translate-form">
      <p class="dialog-note">
        使用所选翻译服务翻译影片片名、简介，并同步翻译尚未本地化的分类显示名。
      </p>
      <label class="field">
        <span>翻译服务</span>
        <gk-select v-model.number="providerId" :disabled="busy">
          <gk-select-option :value="0">使用默认（第一个启用的服务）</gk-select-option>
          <gk-select-option
            v-for="provider in providers"
            :key="provider.id"
            :value="provider.id"
            :disabled="!provider.enabled"
          >
            {{ provider.name }} · {{ translateTypeLabels[provider.type] || provider.type
            }}{{ provider.enabled ? '' : '（已停用）' }}
          </gk-select-option>
        </gk-select>
      </label>
      <label class="field">
        <span>目标语言</span>
        <gk-select v-model="targetLang" :disabled="busy">
          <gk-select-option value="zh-CN">简体中文 (zh-CN)</gk-select-option>
          <gk-select-option value="zh-TW">繁体中文 (zh-TW)</gk-select-option>
          <gk-select-option value="en">英语 (en)</gk-select-option>
          <gk-select-option value="ja">日语 (ja)</gk-select-option>
          <gk-select-option value="ko">韩语 (ko)</gk-select-option>
        </gk-select>
      </label>
      <p v-if="error" class="dialog-note error">{{ error }}</p>
      <p v-if="message" class="dialog-note success">{{ message }}</p>
    </div>
    <template #footer>
      <button type="button" class="replica-btn" :disabled="busy" @click="emit('close')">
        关闭
      </button>
      <button type="button" class="replica-btn primary" :disabled="busy || !movie" @click="run">
        <Icon v-if="!busy" name="translate" :size="14" />
        {{ busy ? '翻译中…' : '开始翻译' }}
      </button>
    </template>
  </GkDialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import GkDialog from './geek-ui/GkDialog.vue'
import Icon from './Icon.vue'
import { moviesApi, translateProvidersApi } from '../services/api'
import { useUiStore } from '../stores/ui'
import type { Movie, TranslateProvider } from '../types'
import { translateTypeLabels } from '../utils/format'

const props = defineProps<{
  open: boolean
  movie: Movie | null
}>()

const emit = defineEmits<{
  close: []
  updated: [movie: Movie]
}>()

const ui = useUiStore()
const providers = ref<TranslateProvider[]>([])
const providerId = ref(0)
const targetLang = ref('zh-CN')
const busy = ref(false)
const error = ref('')
const message = ref('')

watch(
  () => props.open,
  async (open) => {
    if (!open) return
    error.value = ''
    message.value = ''
    providerId.value = 0
    targetLang.value = 'zh-CN'
    try {
      const result = await translateProvidersApi.list()
      providers.value = result.items
    } catch {
      providers.value = []
    }
  },
)

async function run() {
  if (!props.movie || busy.value) return
  busy.value = true
  error.value = ''
  message.value = ''
  try {
    const result = await moviesApi.translate(props.movie.id, {
      provider_id: providerId.value || undefined,
      target_lang: targetLang.value,
    })
    emit('updated', result.movie)
    const fields = Object.keys(result.translated).length
      ? Object.keys(result.translated).join('、')
      : '无'
    message.value = `已通过「${result.provider}」完成翻译（译文字段：${fields}；更新分类 ${result.categories_updated} 个）。`
    ui.pushToast('翻译完成')
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    busy.value = false
  }
}
</script>

<style scoped lang="scss">
.translate-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
</style>

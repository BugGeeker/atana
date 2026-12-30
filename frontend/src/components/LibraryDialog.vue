<template>
  <GkDialog :open="open" :title="library ? '编辑媒体库' : '添加媒体库'" @close="emit('close')">
    <form class="library-form" @submit.prevent="save">
      <div class="form-grid">
        <label class="field full">
          <span>媒体库名称 *</span>
          <gk-input v-model="form.name" class="input" placeholder="如 电影库" required />
        </label>
        <label class="field full">
          <span>描述</span>
          <gk-input
            v-model="form.description"
            class="input"
            placeholder="可选，便于识别媒体库用途"
          />
        </label>
        <label class="field">
          <span>媒体类型</span>
          <gk-select v-model="form.media_type">
            <gk-select-option value="movie">电影</gk-select-option>
            <gk-select-option value="tv">电视剧</gk-select-option>
          </gk-select>
          <small>电视剧库会按 S01E01 / 第 1 集 等规则解析单集并刮削剧集信息。</small>
        </label>
        <label class="field">
          <span>存储位置 *</span>
          <gk-select v-model.number="form.storage_id" required>
            <gk-select-option v-for="storage in storages" :key="storage.id" :value="storage.id">
              {{ storage.name }}（{{ storageTypeLabels[storage.type] || storage.type }}）
            </gk-select-option>
          </gk-select>
          <small v-if="!storages.length">暂无存储位置，请先由管理员在「存储位置」中添加。</small>
        </label>
        <label class="field full">
          <span>媒体库根路径</span>
          <gk-input
            :model-value="form.root_path || '存储根目录'"
            class="input path-picker-input"
            readonly
            :disabled="!form.storage_id"
            placeholder="请选择目录"
            @click="openDirectoryPicker"
            @keydown.enter.prevent="openDirectoryPicker"
            @keydown.space.prevent="openDirectoryPicker"
          />
        </label>
        <label class="field full">
          <span>默认刮削源</span>
          <gk-select v-model.number="form.scrape_source_id">
            <gk-select-option :value="0">不指定（按刮削源优先级自动选择）</gk-select-option>
            <gk-select-option v-for="source in scrapeSources" :key="source.id" :value="source.id">
              {{ source.name }} · {{ scrapeTypeLabels[source.type] || source.type }}
            </gk-select-option>
          </gk-select>
        </label>
      </div>
      <p v-if="formError" class="dialog-note error">{{ formError }}</p>
    </form>
    <template #footer>
      <gk-button type="button" class="replica-btn" :disabled="saving" @click="emit('close')">
        取消
      </gk-button>
      <gk-button type="button" class="replica-btn primary" :disabled="saving" @click="save">
        {{ saving ? '保存中…' : '保存' }}
      </gk-button>
    </template>
  </GkDialog>

  <GkDialog
    :open="directoryPickerOpen"
    title="选择媒体库根目录"
    size="large"
    @close="closeDirectoryPicker"
  >
    <div class="directory-picker">
      <p class="directory-current">已选择：{{ selectedDirectory || '存储根目录' }}</p>
      <div v-if="directoryLoading && !directoryRows.length" class="directory-state">
        正在读取目录…
      </div>
      <p v-else-if="directoryError" class="dialog-note error">{{ directoryError }}</p>
      <div v-else class="directory-tree" role="tree" aria-label="存储目录">
        <button
          type="button"
          class="directory-row root-row"
          :class="{ selected: !selectedDirectory }"
          role="treeitem"
          :aria-selected="!selectedDirectory"
          @click="selectedDirectory = ''"
        >
          <Icon name="folder" :size="16" />
          <span>存储根目录</span>
        </button>
        <button
          v-for="row in directoryRows"
          :key="row.entry.path"
          type="button"
          class="directory-row"
          :class="{ selected: selectedDirectory === row.entry.path }"
          :style="{ paddingLeft: `${12 + row.depth * 20}px` }"
          role="treeitem"
          :aria-selected="selectedDirectory === row.entry.path"
          :aria-expanded="directoryExpanded.has(row.entry.path)"
          @click="toggleDirectory(row.entry)"
        >
          <Icon
            :name="directoryExpanded.has(row.entry.path) ? 'chevronDown' : 'chevronRight'"
            :size="14"
          />
          <Icon name="folder" :size="16" />
          <span>{{ row.entry.name }}</span>
          <span v-if="directoryLoadingPath === row.entry.path" class="row-loading">读取中…</span>
        </button>
      </div>
    </div>
    <template #footer>
      <gk-button type="button" class="replica-btn" @click="closeDirectoryPicker">取消</gk-button>
      <gk-button type="button" class="replica-btn primary" @click="confirmDirectory">
        确定
      </gk-button>
    </template>
  </GkDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import Icon from './Icon.vue'
import GkDialog from './geek-ui/GkDialog.vue'
import { librariesApi, scrapeSourcesApi, storagesApi } from '../services/api'
import { useUiStore } from '../stores/ui'
import type { Library, ScrapeSource, StorageEntry, StorageItem } from '../types'
import { scrapeTypeLabels, storageTypeLabels } from '../utils/format'

const props = defineProps<{ open: boolean; library?: Library | null }>()
const emit = defineEmits<{ close: []; saved: [] }>()
const ui = useUiStore()
const storages = ref<StorageItem[]>([])
const scrapeSources = ref<ScrapeSource[]>([])
const saving = ref(false)
const formError = ref('')
const directoryPickerOpen = ref(false)
const selectedDirectory = ref('')
const directoryEntries = ref<Record<string, StorageEntry[]>>({})
const directoryExpanded = ref(new Set<string>())
const directoryLoading = ref(false)
const directoryLoadingPath = ref('')
const directoryError = ref('')
const directoryRows = computed(() => {
  const rows: { entry: StorageEntry; depth: number }[] = []
  function append(parentPath: string, depth: number) {
    for (const entry of directoryEntries.value[parentPath] || []) {
      rows.push({ entry, depth })
      if (directoryExpanded.value.has(entry.path)) append(entry.path, depth + 1)
    }
  }
  append('', 0)
  return rows
})
const form = reactive({
  name: '',
  description: '',
  storage_id: 0,
  root_path: '',
  scrape_source_id: 0,
  media_type: 'movie' as 'movie' | 'tv',
})

watch(
  () => [props.open, props.library] as const,
  async ([open, library]) => {
    if (!open) return
    formError.value = ''
    Object.assign(
      form,
      library
        ? {
            name: library.name,
            description: library.description,
            storage_id: library.storage_id,
            root_path: library.root_path,
            scrape_source_id: library.scrape_source_id,
            media_type: library.media_type === 'tv' ? 'tv' : 'movie',
          }
        : {
            name: '',
            description: '',
            storage_id: 0,
            root_path: '',
            scrape_source_id: 0,
            media_type: 'movie',
          },
    )
    const [storageResult, sourceResult] = await Promise.allSettled([
      storagesApi.list(),
      scrapeSourcesApi.list(),
    ])
    storages.value = storageResult.status === 'fulfilled' ? storageResult.value.items : []
    scrapeSources.value = sourceResult.status === 'fulfilled' ? sourceResult.value.items : []
    if (!library) {
      form.storage_id = storages.value[0]?.id ?? 0
      form.scrape_source_id = scrapeSources.value[0]?.id ?? 0
    }
  },
)

async function openDirectoryPicker() {
  if (!form.storage_id) return
  selectedDirectory.value = form.root_path
  directoryEntries.value = {}
  directoryExpanded.value = new Set()
  directoryError.value = ''
  directoryPickerOpen.value = true
  directoryLoading.value = true
  try {
    const result = await storagesApi.files(form.storage_id)
    directoryEntries.value = { '': directoriesOnly(result.items) }
  } catch (err) {
    directoryError.value = (err as Error).message || '读取目录失败'
  } finally {
    directoryLoading.value = false
  }
}

function directoriesOnly(entries: StorageEntry[]) {
  return entries.filter((entry) => entry.is_dir).sort((a, b) => a.name.localeCompare(b.name))
}

async function toggleDirectory(entry: StorageEntry) {
  selectedDirectory.value = entry.path
  if (directoryExpanded.value.has(entry.path)) {
    const next = new Set(directoryExpanded.value)
    next.delete(entry.path)
    directoryExpanded.value = next
    return
  }
  directoryError.value = ''
  if (!directoryEntries.value[entry.path]) {
    directoryLoadingPath.value = entry.path
    try {
      const result = await storagesApi.files(form.storage_id, entry.path)
      directoryEntries.value = {
        ...directoryEntries.value,
        [entry.path]: directoriesOnly(result.items),
      }
    } catch (err) {
      directoryError.value = (err as Error).message || '读取目录失败'
      return
    } finally {
      directoryLoadingPath.value = ''
    }
  }
  directoryExpanded.value = new Set(directoryExpanded.value).add(entry.path)
}

function closeDirectoryPicker() {
  directoryPickerOpen.value = false
  directoryError.value = ''
}

function confirmDirectory() {
  form.root_path = selectedDirectory.value
  closeDirectoryPicker()
}

async function save() {
  if (saving.value) return
  formError.value = ''
  if (!form.name.trim()) {
    formError.value = '请填写媒体库名称'
    return
  }
  if (!form.storage_id) {
    formError.value = '请选择存储位置'
    return
  }
  saving.value = true
  try {
    const payload = {
      name: form.name.trim(),
      description: form.description.trim(),
      storage_id: form.storage_id,
      root_path: form.root_path.trim(),
      scrape_source_id: form.scrape_source_id,
      media_type: form.media_type,
    }
    if (props.library) {
      await librariesApi.update(props.library.id, payload)
      ui.pushToast('媒体库已更新')
    } else {
      await librariesApi.create(payload)
      ui.pushToast('媒体库已创建')
    }
    emit('close')
    emit('saved')
  } catch (err) {
    formError.value = (err as Error).message
  } finally {
    saving.value = false
  }
}
</script>

<style scoped lang="scss">
.library-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.path-picker-input {
  cursor: pointer;
}

.directory-picker {
  min-height: 260px;
}

.directory-current {
  margin: 0 0 12px;
  color: var(--muted);
  overflow-wrap: anywhere;
}

.directory-tree {
  max-height: min(55vh, 480px);
  overflow: auto;
  border: 1px solid var(--line);
  border-radius: 8px;
}

.directory-row {
  display: flex;
  width: 100%;
  min-height: 40px;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border: 0;
  border-bottom: 1px solid var(--line);
  background: transparent;
  color: var(--text);
  text-align: left;
  cursor: pointer;
}

.directory-row:last-child {
  border-bottom: 0;
}

.directory-row:hover,
.directory-row.selected {
  background: var(--hover, rgb(255 255 255 / 6%));
}

.directory-row.selected {
  color: var(--accent);
}

.directory-row span:first-of-type {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.row-loading {
  margin-left: auto;
  color: var(--muted);
  font-size: var(--text-xs);
}

.directory-state {
  padding: 28px 12px;
  color: var(--muted);
  text-align: center;
}
</style>

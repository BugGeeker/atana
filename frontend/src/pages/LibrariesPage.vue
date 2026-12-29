<template>
  <section class="page">
    <div class="page-head">
      <div class="page-actions">
        <gk-button v-if="auth.isAdmin" type="button" class="replica-btn primary" @click="openCreate">
          <Icon name="plus" :size="14" />
          添加媒体库
        </gk-button>
      </div>
    </div>

    <p v-if="error" class="dialog-note error">{{ error }}</p>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载媒体库…</p>
    </div>
    <template v-else>
      <div v-if="libraries.length" class="library-grid">
        <article v-for="library in libraries" :key="library.id" class="library-card">
          <header class="lib-head">
            <span class="lib-icon"
              ><Icon :name="storageIcon(library.storage_type)" :size="19"
            /></span>
            <div class="lib-title">
              <h2>{{ library.name }}</h2>
              <p>{{ library.description || '暂无描述' }}</p>
            </div>
            <gk-badge class="badge blue">
              {{
                library.media_type === 'tv'
                  ? `${library.series_count || 0} 部剧集 · ${library.movie_count} 集`
                  : `${library.movie_count} 部影片`
              }}
            </gk-badge>
          </header>

          <dl class="lib-meta">
            <div>
              <dt>媒体类型</dt>
              <dd>{{ library.media_type === 'tv' ? '电视剧' : '影片' }}</dd>
            </div>
            <div>
              <dt>存储位置</dt>
              <dd>
                {{ library.storage_name || '—' }} ·
                {{ storageTypeLabels[library.storage_type] || library.storage_type }}
              </dd>
            </div>
            <div>
              <dt>根路径</dt>
              <dd class="mono">{{ library.root_path || '/' }}</dd>
            </div>
            <div>
              <dt>默认刮削源</dt>
              <dd>{{ scrapeSourceName(library.scrape_source_id) }}</dd>
            </div>
          </dl>

          <div v-if="scanMap[library.id]" class="scan-status" :class="scanMap[library.id].status">
            <span v-if="isScanning(library.id)" class="scan-spinner" />
            <Icon v-else-if="scanMap[library.id].status === 'done'" name="check" :size="14" />
            <Icon v-else-if="scanMap[library.id].status === 'failed'" name="alert" :size="14" />
            <Icon v-else name="info" :size="14" />
            <span>{{ scanMap[library.id].message }}</span>
          </div>

          <footer class="lib-actions">
            <gk-button
              v-if="auth.isAdmin"
              type="button"
              class="replica-btn small accent"
              :disabled="isScanning(library.id)"
              @click="scanLibrary(library)"
            >
              <Icon name="refresh" :size="13" />
              {{ isScanning(library.id) ? '扫描中…' : '扫描媒体库' }}
            </gk-button>
            <template v-if="auth.isAdmin">
              <gk-button type="button" class="replica-btn small" @click="openEdit(library)">
                <Icon name="edit" :size="12" />
                编辑
              </gk-button>
              <gk-button
                type="button"
                class="replica-btn small danger"
                @click="removeLibrary(library)"
              >
                <Icon name="trash" :size="12" />
                删除
              </gk-button>
            </template>
            <span v-else class="readonly">只读权限</span>
          </footer>
        </article>
      </div>

      <div v-else class="empty-state">
        <span><Icon name="layers" :size="26" /></span>
        <h3>还没有可访问的媒体库</h3>
        <p>
          {{
            auth.isAdmin
              ? '先配置存储位置，再创建媒体库并扫描影片。'
              : '请联系管理员为当前账号分配媒体库权限。'
          }}
        </p>
        <gk-button v-if="auth.isAdmin" type="button" class="replica-btn primary" @click="openCreate">
          <Icon name="plus" :size="14" />
          添加媒体库
        </gk-button>
      </div>
    </template>

    <ModalDialog
      :open="modalOpen"
      :title="editing ? '编辑媒体库' : '添加媒体库'"
      @close="modalOpen = false"
    >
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
            <gk-select v-model="form.media_type" class="select">
              <option value="movie">电影</option>
              <option value="tv">电视剧</option>
            </gk-select>
            <small>电视剧库会按 S01E01 / 第 1 集 等规则解析单集并刮削剧集信息。</small>
          </label>
          <label class="field">
            <span>存储位置 *</span>
            <gk-select v-model.number="form.storage_id" class="select" required>
              <option :value="0" disabled>请选择存储</option>
              <option v-for="storage in storages" :key="storage.id" :value="storage.id">
                {{ storage.name }}（{{ storageTypeLabels[storage.type] || storage.type }}）
              </option>
            </gk-select>
            <small v-if="!storages.length">暂无存储位置，请先由管理员在「存储位置」中添加。</small>
          </label>
          <label class="field">
            <span>媒体库根路径</span>
            <gk-input v-model="form.root_path" class="input" placeholder="相对于存储根目录，如 电影" />
          </label>
          <label class="field full">
            <span>默认刮削源</span>
            <gk-select v-model.number="form.scrape_source_id" class="select">
              <option :value="0">不指定（按刮削源优先级自动选择）</option>
              <option v-for="source in scrapeSources" :key="source.id" :value="source.id">
                {{ source.name }} · {{ scrapeTypeLabels[source.type] || source.type }}
              </option>
            </gk-select>
          </label>
        </div>
        <p v-if="formError" class="dialog-note error">{{ formError }}</p>
      </form>
      <template #footer>
        <gk-button type="button" class="replica-btn" :disabled="saving" @click="modalOpen = false">
          取消
        </gk-button>
        <gk-button type="button" class="replica-btn primary" :disabled="saving" @click="save">
          {{ saving ? '保存中…' : '保存' }}
        </gk-button>
      </template>
    </ModalDialog>
  </section>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import Icon from '../components/Icon.vue'
import ModalDialog from '../components/ModalDialog.vue'
import { librariesApi, scrapeSourcesApi, storagesApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Library, ScanStatus, ScrapeSource, StorageItem } from '../types'
import { scrapeTypeLabels, storageTypeLabels } from '../utils/format'

const auth = useAuthStore()
const ui = useUiStore()
const libraries = ref<Library[]>([])
const storages = ref<StorageItem[]>([])
const scrapeSources = ref<ScrapeSource[]>([])
const loading = ref(true)
const error = ref('')
const modalOpen = ref(false)
const editing = ref<Library | null>(null)
const saving = ref(false)
const formError = ref('')
const scanMap = reactive<Record<number, ScanStatus>>({})
const timers = new Map<number, number>()

const form = reactive({
  name: '',
  description: '',
  storage_id: 0,
  root_path: '',
  scrape_source_id: 0,
  media_type: 'movie' as 'movie' | 'tv',
})

function storageIcon(type: string): string {
  switch (type) {
    case 'local':
      return 'drive'
    case 'smb':
      return 'server'
    default:
      return 'globe'
  }
}

function scrapeSourceName(id: number): string {
  if (!id) return '自动选择'
  const source = scrapeSources.value.find((item) => item.id === id)
  return source ? source.name : `#${id}`
}

function isScanning(id: number): boolean {
  const status = scanMap[id]?.status
  return status === 'queued' || status === 'running'
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [libraryResult, sourceResult] = await Promise.all([
      librariesApi.list(),
      scrapeSourcesApi.list(),
    ])
    libraries.value = libraryResult.items
    scrapeSources.value = sourceResult.items
    if (auth.isAdmin) {
      try {
        const storageResult = await storagesApi.list()
        storages.value = storageResult.items
      } catch {
        storages.value = []
      }
    }
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  Object.assign(form, {
    name: '',
    description: '',
    storage_id: storages.value[0]?.id ?? 0,
    root_path: '',
    scrape_source_id: scrapeSources.value[0]?.id ?? 0,
    media_type: 'movie',
  })
  formError.value = ''
  modalOpen.value = true
}

function openEdit(library: Library) {
  editing.value = library
  Object.assign(form, {
    name: library.name,
    description: library.description,
    storage_id: library.storage_id,
    root_path: library.root_path,
    scrape_source_id: library.scrape_source_id,
    media_type: library.media_type === 'tv' ? 'tv' : 'movie',
  })
  formError.value = ''
  modalOpen.value = true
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
    if (editing.value) {
      await librariesApi.update(editing.value.id, payload)
      ui.pushToast('媒体库已更新')
    } else {
      await librariesApi.create(payload)
      ui.pushToast('媒体库已创建')
    }
    modalOpen.value = false
    await load()
  } catch (err) {
    formError.value = (err as Error).message
  } finally {
    saving.value = false
  }
}

async function removeLibrary(library: Library) {
  const confirmed = await ui.confirm(
    `确定删除媒体库「${library.name}」吗？其下的 ${library.movie_count} 部影片记录将一并删除（不会删除存储中的实际文件）。`,
    { title: '删除媒体库', confirmText: '删除' },
  )
  if (!confirmed) return
  try {
    await librariesApi.remove(library.id)
    ui.pushToast('媒体库已删除')
    await load()
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

function stopTimer(id: number) {
  const timer = timers.get(id)
  if (timer) {
    window.clearTimeout(timer)
    timers.delete(id)
  }
}

async function pollScan(id: number, attempt = 0) {
  try {
    const status = await librariesApi.scanStatus(id)
    scanMap[id] = status
    if (status.status === 'queued' || status.status === 'running') {
      if (attempt < 200) {
        timers.set(
          id,
          window.setTimeout(() => void pollScan(id, attempt + 1), 1200),
        )
        return
      }
      scanMap[id] = { ...status, status: 'failed', message: '扫描任务超时，请稍后刷新查看结果' }
      return
    }
    if (status.status === 'done') {
      ui.pushToast(status.message)
      await load()
    } else if (status.status === 'failed') {
      ui.pushToast(`扫描失败：${status.message}`)
    }
  } catch {
    if (attempt < 5) {
      timers.set(
        id,
        window.setTimeout(() => void pollScan(id, attempt + 1), 1500),
      )
    }
  }
}

async function scanLibrary(library: Library) {
  if (isScanning(library.id)) return
  try {
    await librariesApi.scan(library.id)
    scanMap[library.id] = {
      status: 'queued',
      message: '扫描任务已提交，等待执行…',
      imported: 0,
      updated: 0,
      skipped: 0,
      total: 0,
    }
    await pollScan(library.id)
  } catch (err) {
    scanMap[library.id] = {
      status: 'failed',
      message: (err as Error).message,
      imported: 0,
      updated: 0,
      skipped: 0,
      total: 0,
    }
  }
}

onMounted(async () => {
  await load()
  if (auth.isAdmin) {
    for (const library of libraries.value) {
      try {
        const status = await librariesApi.scanStatus(library.id)
        if (status.status !== 'idle') {
          scanMap[library.id] = status
          if (status.status === 'queued' || status.status === 'running') void pollScan(library.id)
        }
      } catch {
        // 忽略状态读取失败
      }
    }
  }
})

onBeforeUnmount(() => {
  for (const timer of timers.values()) window.clearTimeout(timer)
  timers.clear()
})
</script>

<style scoped lang="scss">
.library-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(340px, 1fr));
  gap: 14px;
}

.library-card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--panel);
}

.lib-head {
  display: flex;
  align-items: flex-start;
  gap: 11px;
}

.lib-icon {
  display: grid;
  width: 42px;
  height: 42px;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 12px;
  background: var(--accent-soft);
  color: var(--accent);
}

.lib-title {
  flex: 1 1 0%;
  min-width: 0;

  h2 {
    margin: 0;
    font-size: 1rem;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  p {
    margin: 3px 0 0;
    color: var(--muted);
    font-size: var(--text-xs);
    line-height: 1.5;
  }
}

.lib-meta {
  display: grid;
  gap: 6px;
  margin: 0;
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.02);

  > div {
    display: flex;
    gap: 8px;
    align-items: baseline;
    font-size: var(--text-xs);
  }

  dt {
    width: 76px;
    flex: 0 0 auto;
    color: var(--muted);
  }

  dd {
    margin: 0;
    min-width: 0;
    overflow-wrap: anywhere;
  }

  .mono {
    font-family: var(--font-mono);
  }
}

.scan-status {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  padding: 8px 10px;
  border-radius: 9px;
  background: var(--blue-soft);
  color: rgb(190, 208, 255);
  font-size: var(--text-xs);
  line-height: 1.5;

  &.done {
    background: var(--success-soft);
    color: var(--success);
  }

  &.failed {
    background: var(--danger-soft);
    color: var(--danger);
  }

  &.running,
  &.queued {
    background: var(--warn-soft);
    color: var(--warn);
  }
}

.scan-spinner {
  width: 12px;
  height: 12px;
  margin-top: 3px;
  flex: 0 0 auto;
  border: 2px solid rgba(255, 169, 92, 0.35);
  border-top-color: var(--warn);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.lib-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 7px;
  margin-top: auto;
  padding-top: 10px;
  border-top: 1px solid var(--line);
}

.readonly {
  color: var(--muted);
  font-size: var(--text-xs);
}

.library-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

@media (width <= 760px) {
  .library-grid {
    grid-template-columns: 1fr;
  }
}
</style>

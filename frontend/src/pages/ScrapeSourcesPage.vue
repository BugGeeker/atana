<template>
  <section class="page">
    <div class="page-head">
      <div>
        <h1>刮削源</h1>
        <p>配置 TheMovieDB、TheTvDB 与 Stash CommunityScrapers YAML 刮削器，优先级数字越小越优先</p>
      </div>
      <div class="page-actions">
        <button type="button" class="replica-btn" :disabled="loading" @click="load">
          <Icon name="refresh" :size="14" />
          刷新
        </button>
        <button type="button" class="replica-btn primary" @click="openCreate">
          <Icon name="plus" :size="14" />
          添加刮削源
        </button>
      </div>
    </div>

    <p v-if="notice" class="dialog-note" :class="notice.ok ? 'success' : 'error'">{{ notice.message }}</p>
    <p v-if="error" class="dialog-note error">{{ error }}</p>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载刮削源…</p>
    </div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th>刮削源</th>
            <th>类型</th>
            <th>配置摘要</th>
            <th>启用</th>
            <th style="text-align: right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="source in sources" :key="source.id">
            <td>
              <div class="cell-main">
                <span class="type-icon"><Icon name="sparkles" :size="16" /></span>
                <div class="cell-title">
                  <b>{{ source.name }}</b>
                  <small>优先级 {{ source.priority }} · #{{ source.id }}</small>
                </div>
              </div>
            </td>
            <td>
              <span class="badge accent">{{ scrapeTypeLabels[source.type] || source.type }}</span>
            </td>
            <td class="summary">{{ summaryOf(source) }}</td>
            <td>
              <button
                type="button"
                class="switch"
                :class="{ on: source.enabled }"
                role="switch"
                :aria-checked="source.enabled"
                :aria-label="`切换 ${source.name} 启用状态`"
                @click="toggleEnabled(source)"
              >
                <i />
              </button>
            </td>
            <td>
              <div class="actions">
                <button
                  type="button"
                  class="replica-btn small"
                  :disabled="testingId === source.id"
                  @click="testSource(source)"
                >
                  <Icon name="wave" :size="12" />
                  {{ testingId === source.id ? '测试中…' : '测试' }}
                </button>
                <button type="button" class="replica-btn small" @click="openEdit(source)">
                  <Icon name="edit" :size="12" />
                  编辑
                </button>
                <button type="button" class="replica-btn small danger" @click="removeSource(source)">
                  <Icon name="trash" :size="12" />
                  删除
                </button>
              </div>
            </td>
          </tr>
          <tr v-if="!sources.length">
            <td colspan="5">
              <div class="table-empty">还没有刮削源，点击右上角「添加刮削源」进行配置。</div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <ModalDialog :open="modalOpen" :title="editing ? '编辑刮削源' : '添加刮削源'" @close="modalOpen = false">
      <form class="source-form" @submit.prevent="save">
        <div class="form-grid">
          <label class="field">
            <span>名称 *</span>
            <input v-model="form.name" class="input" placeholder="如 TheMovieDB" required />
          </label>
          <label class="field">
            <span>类型 *</span>
            <select v-model="form.type" class="select" @change="onTypeChange">
              <option v-for="(label, type) in scrapeTypeLabels" :key="type" :value="type">
                {{ label }}
              </option>
            </select>
          </label>
          <label v-for="field in fields" :key="field.key" class="field" :class="{ full: field.key === 'yaml' }">
            <span>{{ field.label }}</span>
            <textarea
              v-if="field.key === 'yaml'"
              v-model="form.config[field.key]"
              class="textarea mono"
              :placeholder="field.placeholder || ''"
            />
            <input
              v-else
              class="input"
              :type="field.secret ? 'password' : 'text'"
              :placeholder="field.placeholder || ''"
              :value="fieldValue(field)"
              autocomplete="off"
              @input="setFieldValue(field, ($event.target as HTMLInputElement).value)"
            />
          </label>
          <label class="field">
            <span>优先级</span>
            <input v-model.number="form.priority" class="input" type="number" min="1" step="1" />
          </label>
          <div class="field enabled-row">
            <span>启用刮削源</span>
            <button
              type="button"
              class="switch"
              :class="{ on: form.enabled }"
              role="switch"
              :aria-checked="form.enabled"
              @click="form.enabled = !form.enabled"
            >
              <i />
            </button>
          </div>
        </div>
        <p class="dialog-note">
          刮削源配置保存在服务端；测试会向对应服务发起一次轻量请求以校验凭据。
        </p>
        <p v-if="formError" class="dialog-note error">{{ formError }}</p>
      </form>
      <template #footer>
        <button type="button" class="replica-btn" :disabled="saving" @click="modalOpen = false">取消</button>
        <button type="button" class="replica-btn primary" :disabled="saving" @click="save">
          {{ saving ? '保存中…' : '保存' }}
        </button>
      </template>
    </ModalDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import Icon from '../components/Icon.vue'
import ModalDialog from '../components/ModalDialog.vue'
import { scrapeSourcesApi } from '../services/api'
import { useUiStore } from '../stores/ui'
import type { ScrapeSource } from '../types'
import { scrapeFields, scrapeTypeLabels, type FieldDef } from '../utils/format'

const ui = useUiStore()
const sources = ref<ScrapeSource[]>([])
const loading = ref(true)
const error = ref('')
const notice = ref<{ ok: boolean; message: string } | null>(null)
const testingId = ref(0)
const modalOpen = ref(false)
const editing = ref<ScrapeSource | null>(null)
const saving = ref(false)
const formError = ref('')
const form = reactive<{
  name: string
  type: string
  base_url: string
  api_key: string
  config: Record<string, string>
  enabled: boolean
  priority: number
}>({
  name: '',
  type: 'tmdb',
  base_url: '',
  api_key: '',
  config: {},
  enabled: true,
  priority: 1,
})

const fields = computed<FieldDef[]>(() => scrapeFields[form.type] || [])

function defaultValueFor(type: string): Record<string, string> {
  if (type === 'tmdb' || type === 'tvdb') return { language: type === 'tmdb' ? 'zh-CN' : 'zho' }
  if (type === 'stash') return { scraper_dir: './scrapers' }
  return {}
}

function fieldValue(field: FieldDef): string {
  if (field.target === 'apiKey') return form.api_key
  if (field.target === 'baseUrl') return form.base_url
  return form.config[field.key] ?? ''
}

function setFieldValue(field: FieldDef, value: string) {
  if (field.target === 'apiKey') form.api_key = value
  else if (field.target === 'baseUrl') form.base_url = value
  else form.config[field.key] = value
}

function summaryOf(source: ScrapeSource): string {
  const defs = scrapeFields[source.type] || []
  const parts: string[] = []
  for (const def of defs) {
    const value =
      def.target === 'apiKey'
        ? source.api_key
        : def.target === 'baseUrl'
          ? source.base_url
          : source.config?.[def.key]
    if (!value) continue
    const shown = def.secret ? '••••••' : def.key === 'yaml' ? `${value.slice(0, 40)}…` : value
    parts.push(`${def.label}：${shown}`)
  }
  return parts.length ? parts.join(' · ') : '未配置参数'
}

function onTypeChange() {
  form.config = defaultValueFor(form.type)
  form.base_url = ''
  form.api_key = ''
  formError.value = ''
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const result = await scrapeSourcesApi.list()
    sources.value = result.items
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  form.name = ''
  form.type = 'tmdb'
  form.base_url = ''
  form.api_key = ''
  form.config = defaultValueFor('tmdb')
  form.enabled = true
  form.priority = sources.value.reduce((max, item) => Math.max(max, item.priority), 0) + 1
  formError.value = ''
  modalOpen.value = true
}

function openEdit(source: ScrapeSource) {
  editing.value = source
  form.name = source.name
  form.type = source.type
  form.base_url = source.base_url
  form.api_key = source.api_key
  form.config = { ...defaultValueFor(source.type), ...(source.config || {}) }
  form.enabled = source.enabled
  form.priority = source.priority
  formError.value = ''
  modalOpen.value = true
}

function buildConfig(): Record<string, string> {
  const config: Record<string, string> = {}
  for (const def of fields.value) {
    if (def.target === 'apiKey' || def.target === 'baseUrl') continue
    const value = (form.config[def.key] ?? '').trim()
    if (value) config[def.key] = value
  }
  return config
}

async function save() {
  if (saving.value) return
  formError.value = ''
  if (!form.name.trim()) {
    formError.value = '请填写刮削源名称'
    return
  }
  saving.value = true
  try {
    const payload = {
      name: form.name.trim(),
      type: form.type,
      base_url: form.base_url.trim(),
      api_key: form.api_key.trim(),
      config: buildConfig(),
      enabled: form.enabled,
      priority: Number(form.priority) || 0,
    }
    if (editing.value) {
      await scrapeSourcesApi.update(editing.value.id, payload)
      ui.pushToast('刮削源已更新')
    } else {
      await scrapeSourcesApi.create(payload)
      ui.pushToast('刮削源已添加')
    }
    modalOpen.value = false
    await load()
  } catch (err) {
    formError.value = (err as Error).message
  } finally {
    saving.value = false
  }
}

async function toggleEnabled(source: ScrapeSource) {
  try {
    await scrapeSourcesApi.update(source.id, {
      name: source.name,
      type: source.type,
      base_url: source.base_url,
      api_key: source.api_key,
      config: source.config || {},
      enabled: !source.enabled,
      priority: source.priority,
    })
    source.enabled = !source.enabled
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

async function testSource(source: ScrapeSource) {
  if (testingId.value) return
  testingId.value = source.id
  notice.value = null
  try {
    const result = await scrapeSourcesApi.test(source.id)
    notice.value = { ok: result.ok, message: `${source.name}：${result.message}` }
    ui.pushToast(result.ok ? '刮削源可用' : '刮削源测试失败')
  } catch (err) {
    notice.value = { ok: false, message: `${source.name}：${(err as Error).message}` }
  } finally {
    testingId.value = 0
  }
}

async function removeSource(source: ScrapeSource) {
  const confirmed = await ui.confirm(`确定删除刮削源「${source.name}」吗？`, {
    title: '删除刮削源',
    confirmText: '删除',
  })
  if (!confirmed) return
  try {
    await scrapeSourcesApi.remove(source.id)
    ui.pushToast('刮削源已删除')
    await load()
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.type-icon {
  display: grid;
  width: 34px;
  height: 34px;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 9px;
  background: var(--chip);
  color: var(--muted);
}

.summary {
  max-width: 380px;
  color: var(--muted);
  font-size: var(--text-xs);
  overflow-wrap: anywhere;
}

.table-empty {
  padding: 28px 0;
  color: var(--muted);
  text-align: center;
}

.source-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.enabled-row {
  flex-direction: row;
  align-items: center;
  justify-content: space-between;
}

.mono {
  font-family: var(--font-mono);
  font-size: var(--text-xs);
}

:deep(.input[type='number']) {
  max-width: 140px;
}
</style>

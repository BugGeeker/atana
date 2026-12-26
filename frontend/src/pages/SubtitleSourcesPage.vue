<template>
  <section class="page">
    <div class="page-head">
      <div>
        <h1>字幕源</h1>
        <p>配置 Thunder（迅雷字幕）、Subtitle Cat 与自定义 JSON 字幕源，用于在线搜索并下载字幕</p>
      </div>
      <div class="page-actions">
        <button type="button" class="replica-btn" :disabled="loading" @click="load">
          <Icon name="refresh" :size="14" />
          刷新
        </button>
        <button type="button" class="replica-btn primary" @click="openCreate">
          <Icon name="plus" :size="14" />
          添加字幕源
        </button>
      </div>
    </div>

    <p v-if="notice" class="dialog-note" :class="notice.ok ? 'success' : 'error'">{{ notice.message }}</p>
    <p v-if="error" class="dialog-note error">{{ error }}</p>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载字幕源…</p>
    </div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th>字幕源</th>
            <th>类型</th>
            <th>配置</th>
            <th>启用</th>
            <th style="text-align: right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="source in sources" :key="source.id">
            <td>
              <div class="cell-main">
                <span class="type-icon"><Icon name="subtitles" :size="16" /></span>
                <div class="cell-title">
                  <b>{{ source.name }}</b>
                  <small>#{{ source.id }}</small>
                </div>
              </div>
            </td>
            <td>
              <span class="badge blue">{{ subtitleTypeLabels[source.type] || source.type }}</span>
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
              <div class="table-empty">还没有字幕源，点击右上角「添加字幕源」进行配置。</div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <ModalDialog :open="modalOpen" :title="editing ? '编辑字幕源' : '添加字幕源'" @close="modalOpen = false">
      <form class="source-form" @submit.prevent="save">
        <div class="form-grid">
          <label class="field">
            <span>名称 *</span>
            <input v-model="form.name" class="input" placeholder="如 Subtitle Cat" required />
          </label>
          <label class="field">
            <span>类型 *</span>
            <select v-model="form.type" class="select" @change="onTypeChange">
              <option v-for="(label, type) in subtitleTypeLabels" :key="type" :value="type">
                {{ label }}
              </option>
            </select>
          </label>
          <label v-for="field in fields" :key="field.key" class="field" :class="{ full: field.key === 'search_url' }">
            <span>{{ field.label }}</span>
            <input
              v-model="form.config[field.key]"
              class="input"
              :type="field.secret ? 'password' : 'text'"
              :placeholder="field.placeholder || ''"
              autocomplete="off"
            />
          </label>
          <div class="field full enabled-row">
            <span>启用字幕源</span>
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
          自定义字幕源需返回 JSON：{"items":[{"title":"...","language":"zh","format":"srt","url":"..."}]}，地址支持 {query} 占位符。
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
import { subtitleSourcesApi } from '../services/api'
import { useUiStore } from '../stores/ui'
import type { SubtitleSource } from '../types'
import { subtitleFields, subtitleTypeLabels, type FieldDef } from '../utils/format'

const ui = useUiStore()
const sources = ref<SubtitleSource[]>([])
const loading = ref(true)
const error = ref('')
const notice = ref<{ ok: boolean; message: string } | null>(null)
const testingId = ref(0)
const modalOpen = ref(false)
const editing = ref<SubtitleSource | null>(null)
const saving = ref(false)
const formError = ref('')
const form = reactive<{ name: string; type: string; config: Record<string, string>; enabled: boolean }>({
  name: '',
  type: 'thunder',
  config: {},
  enabled: true,
})

const fields = computed<FieldDef[]>(() => subtitleFields[form.type] || [])

function defaultsFor(type: string): Record<string, string> {
  if (type === 'subtitlecat') return { base_url: 'https://subtitlecat.com' }
  if (type === 'custom') return { search_url: '', api_key: '' }
  return {}
}

function summaryOf(source: SubtitleSource): string {
  const defs = subtitleFields[source.type] || []
  const parts: string[] = []
  for (const def of defs) {
    const value = source.config?.[def.key]
    if (!value) continue
    parts.push(`${def.label}：${def.secret ? '••••••' : value}`)
  }
  return parts.length ? parts.join(' · ') : '使用默认接口'
}

function onTypeChange() {
  form.config = defaultsFor(form.type)
  formError.value = ''
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const result = await subtitleSourcesApi.list()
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
  form.type = 'thunder'
  form.config = defaultsFor('thunder')
  form.enabled = true
  formError.value = ''
  modalOpen.value = true
}

function openEdit(source: SubtitleSource) {
  editing.value = source
  form.name = source.name
  form.type = source.type
  form.config = { ...defaultsFor(source.type), ...(source.config || {}) }
  form.enabled = source.enabled
  formError.value = ''
  modalOpen.value = true
}

function buildConfig(): Record<string, string> {
  const config: Record<string, string> = {}
  for (const def of fields.value) {
    const value = (form.config[def.key] ?? '').trim()
    if (value) config[def.key] = value
  }
  return config
}

async function save() {
  if (saving.value) return
  formError.value = ''
  if (!form.name.trim()) {
    formError.value = '请填写字幕源名称'
    return
  }
  saving.value = true
  try {
    const payload = {
      name: form.name.trim(),
      type: form.type,
      config: buildConfig(),
      enabled: form.enabled,
    }
    if (editing.value) {
      await subtitleSourcesApi.update(editing.value.id, payload)
      ui.pushToast('字幕源已更新')
    } else {
      await subtitleSourcesApi.create(payload)
      ui.pushToast('字幕源已添加')
    }
    modalOpen.value = false
    await load()
  } catch (err) {
    formError.value = (err as Error).message
  } finally {
    saving.value = false
  }
}

async function toggleEnabled(source: SubtitleSource) {
  try {
    await subtitleSourcesApi.update(source.id, {
      name: source.name,
      type: source.type,
      config: source.config || {},
      enabled: !source.enabled,
    })
    source.enabled = !source.enabled
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

async function testSource(source: SubtitleSource) {
  if (testingId.value) return
  testingId.value = source.id
  notice.value = null
  try {
    const result = await subtitleSourcesApi.test(source.id)
    notice.value = { ok: result.ok, message: `${source.name}：${result.message}` }
    ui.pushToast(result.ok ? '字幕源可用' : '字幕源测试失败')
  } catch (err) {
    notice.value = { ok: false, message: `${source.name}：${(err as Error).message}` }
  } finally {
    testingId.value = 0
  }
}

async function removeSource(source: SubtitleSource) {
  const confirmed = await ui.confirm(`确定删除字幕源「${source.name}」吗？`, {
    title: '删除字幕源',
    confirmText: '删除',
  })
  if (!confirmed) return
  try {
    await subtitleSourcesApi.remove(source.id)
    ui.pushToast('字幕源已删除')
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
  max-width: 360px;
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
</style>

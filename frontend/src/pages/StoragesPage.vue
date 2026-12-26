<template>
  <section class="page">
    <div class="page-head">
      <div>
        <h1>存储位置</h1>
        <p>配置本地存储、SMB 共享、OpenList / Alist、阿里云盘、115 网盘与光鸭云盘等存储后端</p>
      </div>
      <div class="page-actions">
        <button type="button" class="replica-btn" :disabled="loading" @click="load">
          <Icon name="refresh" :size="14" />
          刷新
        </button>
        <button type="button" class="replica-btn primary" @click="openCreate">
          <Icon name="plus" :size="14" />
          添加存储
        </button>
      </div>
    </div>

    <p v-if="notice" class="dialog-note" :class="notice.ok ? 'success' : 'error'">{{ notice.message }}</p>
    <p v-if="error" class="dialog-note error">{{ error }}</p>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载存储位置…</p>
    </div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th>名称</th>
            <th>类型</th>
            <th>配置摘要</th>
            <th>启用</th>
            <th style="text-align: right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="storage in storages" :key="storage.id">
            <td>
              <div class="cell-main">
                <span class="type-icon"><Icon :name="storageIcon(storage.type)" :size="16" /></span>
                <div class="cell-title">
                  <b>{{ storage.name }}</b>
                  <small>#{{ storage.id }} · {{ formatDateTime(storage.created_at) }}</small>
                </div>
              </div>
            </td>
            <td>
              <span class="badge blue">{{ storageTypeLabels[storage.type] || storage.type }}</span>
            </td>
            <td class="summary">{{ configSummary(storage) }}</td>
            <td>
              <button
                type="button"
                class="switch"
                :class="{ on: storage.enabled }"
                role="switch"
                :aria-checked="storage.enabled"
                :aria-label="`切换 ${storage.name} 启用状态`"
                @click="toggleEnabled(storage)"
              >
                <i />
              </button>
            </td>
            <td>
              <div class="actions">
                <button
                  type="button"
                  class="replica-btn small"
                  :disabled="testingId === storage.id"
                  @click="testStorage(storage)"
                >
                  <Icon name="wave" :size="12" />
                  {{ testingId === storage.id ? '测试中…' : '测试' }}
                </button>
                <button type="button" class="replica-btn small" @click="openEdit(storage)">
                  <Icon name="edit" :size="12" />
                  编辑
                </button>
                <button type="button" class="replica-btn small danger" @click="removeStorage(storage)">
                  <Icon name="trash" :size="12" />
                  删除
                </button>
              </div>
            </td>
          </tr>
          <tr v-if="!storages.length">
            <td colspan="5">
              <div class="table-empty">还没有存储位置，点击右上角「添加存储」开始配置。</div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <ModalDialog :open="modalOpen" :title="editing ? '编辑存储' : '添加存储'" @close="modalOpen = false">
      <form class="storage-form" @submit.prevent="save">
        <div class="form-grid">
          <label class="field">
            <span>名称 *</span>
            <input v-model="form.name" class="input" placeholder="如 家庭 NAS" required />
          </label>
          <label class="field">
            <span>存储类型 *</span>
            <select v-model="form.type" class="select">
              <option v-for="(label, type) in storageTypeLabels" :key="type" :value="type">
                {{ label }}
              </option>
            </select>
          </label>
          <label v-for="field in fields" :key="field.key" class="field" :class="{ full: field.key === 'yaml' }">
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
            <span>启用存储</span>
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
        <p class="dialog-note">修改配置后可先保存，再在列表中点击「测试」验证连接。</p>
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
import { storagesApi } from '../services/api'
import { useUiStore } from '../stores/ui'
import type { StorageItem } from '../types'
import {
  formatDateTime,
  storageFields,
  storageTypeLabels,
  type FieldDef,
} from '../utils/format'

const ui = useUiStore()
const storages = ref<StorageItem[]>([])
const loading = ref(true)
const error = ref('')
const notice = ref<{ ok: boolean; message: string } | null>(null)
const testingId = ref(0)
const modalOpen = ref(false)
const editing = ref<StorageItem | null>(null)
const saving = ref(false)
const formError = ref('')
const form = reactive<{ name: string; type: string; config: Record<string, string>; enabled: boolean }>({
  name: '',
  type: 'local',
  config: {},
  enabled: true,
})

const fields = computed<FieldDef[]>(() => storageFields[form.type] || [])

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

function configSummary(storage: StorageItem): string {
  const defs = storageFields[storage.type] || []
  const parts: string[] = []
  for (const def of defs) {
    const value = storage.config?.[def.key]
    if (!value) continue
    parts.push(`${def.label}：${def.secret ? '••••••' : value}`)
  }
  return parts.length ? parts.join(' · ') : '未配置参数'
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const result = await storagesApi.list()
    storages.value = result.items
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  form.name = ''
  form.type = 'local'
  form.config = { root: '' }
  form.enabled = true
  formError.value = ''
  modalOpen.value = true
}

function openEdit(storage: StorageItem) {
  editing.value = storage
  form.name = storage.name
  form.type = storage.type
  form.config = { ...storage.config }
  form.enabled = storage.enabled
  formError.value = ''
  modalOpen.value = true
}

function cleanConfig(): Record<string, string> {
  const config: Record<string, string> = {}
  for (const def of fields.value) {
    const value = (form.config[def.key] || '').trim()
    if (value) config[def.key] = value
  }
  return config
}

async function save() {
  if (saving.value) return
  formError.value = ''
  if (!form.name.trim()) {
    formError.value = '请填写存储名称'
    return
  }
  saving.value = true
  try {
    const payload = {
      name: form.name.trim(),
      type: form.type,
      config: cleanConfig(),
      enabled: form.enabled,
    }
    if (editing.value) {
      await storagesApi.update(editing.value.id, payload)
      ui.pushToast('存储已更新')
    } else {
      await storagesApi.create(payload)
      ui.pushToast('存储已添加')
    }
    modalOpen.value = false
    await load()
  } catch (err) {
    formError.value = (err as Error).message
  } finally {
    saving.value = false
  }
}

async function toggleEnabled(storage: StorageItem) {
  try {
    await storagesApi.update(storage.id, {
      name: storage.name,
      type: storage.type,
      config: storage.config || {},
      enabled: !storage.enabled,
    })
    storage.enabled = !storage.enabled
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

async function testStorage(storage: StorageItem) {
  if (testingId.value) return
  testingId.value = storage.id
  notice.value = null
  try {
    const result = await storagesApi.test(storage.id)
    notice.value = { ok: result.ok, message: `${storage.name}：${result.message}` }
    ui.pushToast(result.ok ? '连接测试成功' : '连接测试失败')
  } catch (err) {
    notice.value = { ok: false, message: `${storage.name}：${(err as Error).message}` }
  } finally {
    testingId.value = 0
  }
}

async function removeStorage(storage: StorageItem) {
  const confirmed = await ui.confirm(
    `确定删除存储「${storage.name}」吗？被媒体库引用的存储无法删除。`,
    { title: '删除存储', confirmText: '删除' },
  )
  if (!confirmed) return
  try {
    await storagesApi.remove(storage.id)
    ui.pushToast('存储已删除')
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

.storage-form {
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

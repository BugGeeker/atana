<template>
  <section class="page">
    <div class="page-head">
      <div>
        <h1>分类</h1>
        <p>维护视频分类的原始名、显示名与可见性，并批量翻译尚未本地化的分类</p>
      </div>
      <div class="page-actions">
        <button type="button" class="replica-btn" :disabled="loading" @click="load">
          <Icon name="refresh" :size="14" />
          刷新
        </button>
        <button v-if="auth.isAdmin" type="button" class="replica-btn primary" @click="openCreate">
          <Icon name="plus" :size="14" />
          添加分类
        </button>
      </div>
    </div>

    <div class="toolbar">
      <div class="search-box">
        <Icon name="search" :size="15" />
        <input v-model="keyword" class="input" placeholder="搜索分类名…" />
      </div>
      <div v-if="auth.isAdmin" class="translate-bar">
        <Icon name="translate" :size="15" />
        <select v-model.number="providerId" class="select provider-select" :disabled="translating">
          <option :value="0">默认翻译服务</option>
          <option v-for="provider in providers" :key="provider.id" :value="provider.id" :disabled="!provider.enabled">
            {{ provider.name }}{{ provider.enabled ? '' : '（已停用）' }}
          </option>
        </select>
        <button type="button" class="replica-btn accent small" :disabled="translating" @click="translateAll">
          {{ translating ? '翻译中…' : '翻译未本地化分类' }}
        </button>
      </div>
      <span class="count">共 <b>{{ filtered.length }}</b> 个分类</span>
    </div>

    <p v-if="notice" class="dialog-note success">{{ notice }}</p>
    <p v-if="error" class="dialog-note error">{{ error }}</p>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载分类…</p>
    </div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th>原始分类名</th>
            <th>显示分类名</th>
            <th>影片数</th>
            <th>可见</th>
            <th style="text-align: right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="category in filtered" :key="category.id">
            <td>
              <code class="raw-name">{{ category.raw_name }}</code>
            </td>
            <td>
              <b>{{ category.display_name || category.raw_name }}</b>
              <span v-if="category.display_name === category.raw_name" class="badge warn untranslated">未翻译</span>
            </td>
            <td class="muted">{{ category.movie_count ?? 0 }}</td>
            <td>
              <button
                type="button"
                class="switch"
                :class="{ on: category.visible }"
                role="switch"
                :aria-checked="category.visible"
                :aria-label="`切换 ${category.raw_name} 可见性`"
                :disabled="!auth.isAdmin || togglingId === category.id"
                @click="toggleVisible(category)"
              >
                <i />
              </button>
            </td>
            <td>
              <div v-if="auth.isAdmin" class="actions">
                <button type="button" class="replica-btn small" @click="openEdit(category)">
                  <Icon name="edit" :size="12" />
                  编辑
                </button>
                <button type="button" class="replica-btn small danger" @click="removeCategory(category)">
                  <Icon name="trash" :size="12" />
                  删除
                </button>
              </div>
              <span v-else class="muted">只读</span>
            </td>
          </tr>
          <tr v-if="!filtered.length">
            <td colspan="5">
              <div class="table-empty">没有匹配的分类</div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <ModalDialog :open="modalOpen" :title="editing ? '编辑分类' : '添加分类'" dialog-class="small" @close="modalOpen = false">
      <form class="category-form" @submit.prevent="save">
        <label class="field">
          <span>原始分类名 *</span>
          <input v-model="form.raw_name" class="input" placeholder="如 Sci-Fi" required />
          <small>刮削源返回的分类名会与此字段匹配（忽略大小写敏感差异请保持一致）。</small>
        </label>
        <label class="field">
          <span>显示分类名</span>
          <input v-model="form.display_name" class="input" placeholder="留空则与原始分类名相同" />
        </label>
        <div class="visible-row">
          <span>在筛选与展示中可见</span>
          <button
            type="button"
            class="switch"
            :class="{ on: form.visible }"
            role="switch"
            :aria-checked="form.visible"
            @click="form.visible = !form.visible"
          >
            <i />
          </button>
        </div>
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
import { categoriesApi, translateProvidersApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Category, TranslateProvider } from '../types'

const auth = useAuthStore()
const ui = useUiStore()
const categories = ref<Category[]>([])
const providers = ref<TranslateProvider[]>([])
const keyword = ref('')
const providerId = ref(0)
const loading = ref(true)
const translating = ref(false)
const togglingId = ref(0)
const error = ref('')
const notice = ref('')
const modalOpen = ref(false)
const editing = ref<Category | null>(null)
const saving = ref(false)
const formError = ref('')
const form = reactive({ raw_name: '', display_name: '', visible: true })

const filtered = computed(() => {
  const query = keyword.value.trim().toLowerCase()
  if (!query) return categories.value
  return categories.value.filter(
    (category) =>
      category.raw_name.toLowerCase().includes(query) ||
      category.display_name.toLowerCase().includes(query),
  )
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [categoryResult, providerResult] = await Promise.all([
      categoriesApi.list(),
      translateProvidersApi.list(),
    ])
    categories.value = categoryResult.items
    providers.value = providerResult.items
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  Object.assign(form, { raw_name: '', display_name: '', visible: true })
  formError.value = ''
  modalOpen.value = true
}

function openEdit(category: Category) {
  editing.value = category
  Object.assign(form, {
    raw_name: category.raw_name,
    display_name: category.display_name,
    visible: category.visible,
  })
  formError.value = ''
  modalOpen.value = true
}

async function save() {
  if (saving.value) return
  formError.value = ''
  if (!form.raw_name.trim()) {
    formError.value = '请填写原始分类名'
    return
  }
  saving.value = true
  try {
    const payload = {
      raw_name: form.raw_name.trim(),
      display_name: form.display_name.trim() || form.raw_name.trim(),
      visible: form.visible,
    }
    if (editing.value) {
      await categoriesApi.update(editing.value.id, payload)
      ui.pushToast('分类已更新')
    } else {
      await categoriesApi.create(payload)
      ui.pushToast('分类已添加')
    }
    modalOpen.value = false
    await load()
  } catch (err) {
    formError.value = (err as Error).message
  } finally {
    saving.value = false
  }
}

async function toggleVisible(category: Category) {
  if (!auth.isAdmin || togglingId.value) return
  togglingId.value = category.id
  try {
    await categoriesApi.update(category.id, {
      raw_name: category.raw_name,
      display_name: category.display_name,
      visible: !category.visible,
    })
    category.visible = !category.visible
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    togglingId.value = 0
  }
}

async function removeCategory(category: Category) {
  const confirmed = await ui.confirm(
    `确定删除分类「${category.display_name || category.raw_name}」吗？关联影片将解除该分类。`,
    { title: '删除分类', confirmText: '删除' },
  )
  if (!confirmed) return
  try {
    await categoriesApi.remove(category.id)
    ui.pushToast('分类已删除')
    await load()
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

async function translateAll() {
  if (translating.value) return
  translating.value = true
  error.value = ''
  notice.value = ''
  try {
    const result = await categoriesApi.translate({
      provider_id: providerId.value || undefined,
      target_lang: 'zh-CN',
    })
    categories.value = result.items
    notice.value = `已通过「${result.provider}」翻译 ${result.updated} 个尚未本地化的分类。`
    ui.pushToast('分类翻译完成')
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    translating.value = false
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.toolbar .search-box {
  position: relative;
  display: flex;
  max-width: 280px;
  flex: 1 1 200px;
  align-items: center;

  .icon {
    position: absolute;
    left: 12px;
    color: var(--muted);
    pointer-events: none;
  }

  .input {
    padding-left: 34px;
  }
}

.translate-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  color: var(--muted);
}

.provider-select {
  width: 190px;
  min-height: 32px;
}

.count {
  margin-left: auto;
  font-size: var(--text-sm);

  b {
    color: var(--text);
    font-weight: 600;
  }
}

.raw-name {
  padding: 2px 7px;
  border-radius: 6px;
  background: var(--chip);
  color: var(--text);
  font-family: var(--font-mono);
  font-size: var(--text-xs);
}

.untranslated {
  margin-left: 8px;
  height: 20px;
  font-weight: 500;
}

.table-empty {
  padding: 28px 0;
  color: var(--muted);
  text-align: center;
}

.category-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.visible-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  color: var(--muted);
  font-size: var(--text-xs);
}

@media (width <= 760px) {
  .count {
    margin-left: 0;
  }

  .provider-select {
    width: 150px;
  }
}
</style>

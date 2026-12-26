<template>
  <section class="page">
    <div class="page-head">
      <div>
        <h1>翻译服务</h1>
        <p>配置片名、简介与分类名翻译所使用的翻译服务（Google、微软、百度、有道与 OpenAI 兼容 AI）</p>
      </div>
      <div class="page-actions">
        <button type="button" class="replica-btn" :disabled="loading" @click="load">
          <Icon name="refresh" :size="14" />
          刷新
        </button>
        <button type="button" class="replica-btn primary" @click="openCreate">
          <Icon name="plus" :size="14" />
          添加翻译服务
        </button>
      </div>
    </div>

    <div class="panel test-panel">
      <div class="test-head">
        <span class="test-icon"><Icon name="translate" :size="17" /></span>
        <div>
          <b>快速翻译测试</b>
          <p>选择翻译服务并输入文本，验证配置是否可用。</p>
        </div>
      </div>
      <div class="test-controls">
        <select v-model.number="testProviderId" class="select test-provider" :disabled="testBusy">
          <option :value="0">默认（第一个启用的服务）</option>
          <option v-for="provider in providers" :key="provider.id" :value="provider.id">
            {{ provider.name }}{{ provider.enabled ? '' : '（已停用）' }}
          </option>
        </select>
        <select v-model="testTarget" class="select test-lang" :disabled="testBusy">
          <option value="zh-CN">简体中文</option>
          <option value="en">英语</option>
          <option value="ja">日语</option>
          <option value="ko">韩语</option>
        </select>
        <input
          v-model="testText"
          class="input test-input"
          placeholder="输入需要翻译的文本"
          :disabled="testBusy"
          @keydown.enter="runTest"
        />
        <button type="button" class="replica-btn primary" :disabled="testBusy || !testText.trim()" @click="runTest">
          {{ testBusy ? '翻译中…' : '翻译测试' }}
        </button>
      </div>
      <p v-if="testResult" class="dialog-note success">译文：{{ testResult }}</p>
      <p v-if="testError" class="dialog-note error">{{ testError }}</p>
    </div>

    <p v-if="notice" class="dialog-note" :class="notice.ok ? 'success' : 'error'">{{ notice.message }}</p>
    <p v-if="error" class="dialog-note error">{{ error }}</p>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载翻译服务…</p>
    </div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th>服务名称</th>
            <th>类型</th>
            <th>配置摘要</th>
            <th>启用</th>
            <th style="text-align: right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="provider in providers" :key="provider.id">
            <td>
              <div class="cell-main">
                <span class="type-icon"><Icon name="globe" :size="16" /></span>
                <div class="cell-title">
                  <b>{{ provider.name }}</b>
                  <small>#{{ provider.id }}</small>
                </div>
              </div>
            </td>
            <td>
              <span class="badge accent">{{ translateTypeLabels[provider.type] || provider.type }}</span>
            </td>
            <td class="summary">{{ summaryOf(provider) }}</td>
            <td>
              <button
                type="button"
                class="switch"
                :class="{ on: provider.enabled }"
                role="switch"
                :aria-checked="provider.enabled"
                :aria-label="`切换 ${provider.name} 启用状态`"
                @click="toggleEnabled(provider)"
              >
                <i />
              </button>
            </td>
            <td>
              <div class="actions">
                <button
                  type="button"
                  class="replica-btn small"
                  :disabled="testingId === provider.id"
                  @click="testProvider(provider)"
                >
                  <Icon name="wave" :size="12" />
                  {{ testingId === provider.id ? '测试中…' : '测试' }}
                </button>
                <button type="button" class="replica-btn small" @click="openEdit(provider)">
                  <Icon name="edit" :size="12" />
                  编辑
                </button>
                <button type="button" class="replica-btn small danger" @click="removeProvider(provider)">
                  <Icon name="trash" :size="12" />
                  删除
                </button>
              </div>
            </td>
          </tr>
          <tr v-if="!providers.length">
            <td colspan="5">
              <div class="table-empty">还没有翻译服务，点击右上角「添加翻译服务」进行配置。</div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <ModalDialog :open="modalOpen" :title="editing ? '编辑翻译服务' : '添加翻译服务'" @close="modalOpen = false">
      <form class="source-form" @submit.prevent="save">
        <div class="form-grid">
          <label class="field">
            <span>名称 *</span>
            <input v-model="form.name" class="input" placeholder="如 Google 翻译" required />
          </label>
          <label class="field">
            <span>类型 *</span>
            <select v-model="form.type" class="select" @change="onTypeChange">
              <option v-for="(label, type) in translateTypeLabels" :key="type" :value="type">
                {{ label }}
              </option>
            </select>
          </label>
          <label v-for="field in fields" :key="field.key" class="field">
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
            <span>启用翻译服务</span>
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
        <p class="dialog-note">Google 翻译使用公共接口无需密钥；其余服务的密钥请参考各平台开放平台文档获取。</p>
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
import { translateProvidersApi } from '../services/api'
import { useUiStore } from '../stores/ui'
import type { TranslateProvider } from '../types'
import { translateFields, translateTypeLabels, type FieldDef } from '../utils/format'

const ui = useUiStore()
const providers = ref<TranslateProvider[]>([])
const loading = ref(true)
const error = ref('')
const notice = ref<{ ok: boolean; message: string } | null>(null)
const testingId = ref(0)
const modalOpen = ref(false)
const editing = ref<TranslateProvider | null>(null)
const saving = ref(false)
const formError = ref('')
const form = reactive<{ name: string; type: string; config: Record<string, string>; enabled: boolean }>({
  name: '',
  type: 'google',
  config: {},
  enabled: true,
})

const testProviderId = ref(0)
const testTarget = ref('zh-CN')
const testText = ref('Hello, Atana movie manager!')
const testBusy = ref(false)
const testResult = ref('')
const testError = ref('')

const fields = computed<FieldDef[]>(() => translateFields[form.type] || [])

function defaultsFor(type: string): Record<string, string> {
  if (type === 'ai') return { base_url: 'https://api.openai.com/v1', model: 'gpt-4o-mini' }
  if (type === 'microsoft') return { region: 'eastasia' }
  return {}
}

function summaryOf(provider: TranslateProvider): string {
  const defs = translateFields[provider.type] || []
  const parts: string[] = []
  for (const def of defs) {
    const value = provider.config?.[def.key]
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
    const result = await translateProvidersApi.list()
    providers.value = result.items
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  form.name = ''
  form.type = 'google'
  form.config = defaultsFor('google')
  form.enabled = true
  formError.value = ''
  modalOpen.value = true
}

function openEdit(provider: TranslateProvider) {
  editing.value = provider
  form.name = provider.name
  form.type = provider.type
  form.config = { ...defaultsFor(provider.type), ...(provider.config || {}) }
  form.enabled = provider.enabled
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
    formError.value = '请填写翻译服务名称'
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
      await translateProvidersApi.update(editing.value.id, payload)
      ui.pushToast('翻译服务已更新')
    } else {
      await translateProvidersApi.create(payload)
      ui.pushToast('翻译服务已添加')
    }
    modalOpen.value = false
    await load()
  } catch (err) {
    formError.value = (err as Error).message
  } finally {
    saving.value = false
  }
}

async function toggleEnabled(provider: TranslateProvider) {
  try {
    await translateProvidersApi.update(provider.id, {
      name: provider.name,
      type: provider.type,
      config: provider.config || {},
      enabled: !provider.enabled,
    })
    provider.enabled = !provider.enabled
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

async function testProvider(provider: TranslateProvider) {
  if (testingId.value) return
  testingId.value = provider.id
  notice.value = null
  try {
    const result = await translateProvidersApi.test(provider.id)
    notice.value = { ok: result.ok, message: `${provider.name}：${result.message}` }
    ui.pushToast(result.ok ? '翻译服务可用' : '翻译服务测试失败')
  } catch (err) {
    notice.value = { ok: false, message: `${provider.name}：${(err as Error).message}` }
  } finally {
    testingId.value = 0
  }
}

async function removeProvider(provider: TranslateProvider) {
  const confirmed = await ui.confirm(`确定删除翻译服务「${provider.name}」吗？`, {
    title: '删除翻译服务',
    confirmText: '删除',
  })
  if (!confirmed) return
  try {
    await translateProvidersApi.remove(provider.id)
    ui.pushToast('翻译服务已删除')
    await load()
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

async function runTest() {
  if (testBusy.value || !testText.value.trim()) return
  testBusy.value = true
  testResult.value = ''
  testError.value = ''
  try {
    const result = await translateProvidersApi.translate({
      provider_id: testProviderId.value || undefined,
      texts: [testText.value.trim()],
      target_lang: testTarget.value,
    })
    testResult.value = result.translations[0] || ''
  } catch (err) {
    testError.value = (err as Error).message
  } finally {
    testBusy.value = false
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.test-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
}

.test-head {
  display: flex;
  align-items: center;
  gap: 11px;

  .test-icon {
    display: grid;
    width: 38px;
    height: 38px;
    place-items: center;
    border-radius: 10px;
    background: var(--blue-soft);
    color: var(--blue);
  }

  b {
    font-size: var(--text-sm);
  }

  p {
    margin: 2px 0 0;
    color: var(--muted);
    font-size: var(--text-xs);
  }
}

.test-controls {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;

  .test-provider {
    flex: 0 1 190px;
  }

  .test-lang {
    flex: 0 1 120px;
  }

  .test-input {
    flex: 1 1 220px;
  }
}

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

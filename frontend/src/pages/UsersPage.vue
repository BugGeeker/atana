<template>
  <section class="page">
    <div class="page-head">
      <div class="page-actions">
        <GkButton type="button" class="replica-btn primary" @click="openCreate">
          <Icon name="plus" :size="14" />
          添加用户
        </GkButton>
      </div>
    </div>

    <p v-if="error" class="dialog-note error">{{ error }}</p>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载用户…</p>
    </div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th>用户</th>
            <th>角色</th>
            <th>媒体库权限</th>
            <th>创建时间</th>
            <th style="text-align: right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="user in users" :key="user.id">
            <td>
              <div class="cell-main">
                <span class="user-avatar">{{ initialOf(user) }}</span>
                <div class="cell-title">
                  <b>{{ user.display_name || user.username }}</b>
                  <small
                    >@{{ user.username }}{{ user.id === auth.user?.id ? ' · 当前账号' : '' }}</small
                  >
                </div>
              </div>
            </td>
            <td>
              <GkTag :variant="user.role === 'admin' ? 'accent' : 'blue'">
                {{ user.role === 'admin' ? '管理员' : '普通用户' }}
              </GkTag>
            </td>
            <td>
              <div v-if="user.role === 'admin'" class="perm-chips">
                <GkTag variant="success">全部媒体库</GkTag>
              </div>
              <div v-else-if="user.library_ids.length" class="perm-chips">
                <GkTag
                  v-for="libraryId in user.library_ids"
                  :key="libraryId"
                  class="permission-tag"
                >
                  {{ libraryName(libraryId) }}
                </GkTag>
              </div>
              <span v-else class="muted">未授权任何媒体库</span>
            </td>
            <td class="muted">{{ formatDate(user.created_at) }}</td>
            <td>
              <div class="actions">
                <GkButton type="button" class="replica-btn small" @click="openEdit(user)">
                  <Icon name="edit" :size="12" />
                  编辑
                </GkButton>
                <GkButton
                  v-if="user.id !== auth.user?.id"
                  type="button"
                  class="replica-btn small danger"
                  @click="removeUser(user)"
                >
                  <Icon name="trash" :size="12" />
                  删除
                </GkButton>
              </div>
            </td>
          </tr>
          <tr v-if="!users.length">
            <td colspan="5">
              <div class="table-empty">暂无用户</div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <GkDialog
      :open="modalOpen"
      :title="editing ? '编辑用户' : '添加用户'"
      @close="modalOpen = false"
    >
      <form class="user-form" @submit.prevent="save">
        <div class="form-grid">
          <label class="field">
            <span>用户名 *</span>
            <input
              v-model="form.username"
              class="input"
              placeholder="至少 3 个字符"
              :disabled="Boolean(editing)"
              required
            />
          </label>
          <label class="field">
            <span>显示名称</span>
            <input v-model="form.display_name" class="input" placeholder="展示名称" />
          </label>
          <label class="field">
            <span>{{ editing ? '重置密码（可选）' : '密码 *' }}</span>
            <input
              v-model="form.password"
              class="input"
              type="password"
              :placeholder="editing ? '留空则不修改密码' : '至少 6 个字符'"
              autocomplete="new-password"
            />
          </label>
          <label class="field">
            <span>角色 *</span>
            <gk-select v-model="form.role">
              <gk-select-option value="user">普通用户</gk-select-option>
              <gk-select-option value="admin">管理员</gk-select-option>
            </gk-select>
          </label>
        </div>

        <div class="form-section">
          <h3>媒体库权限</h3>
          <p v-if="form.role === 'admin'" class="dialog-note">
            管理员默认拥有全部媒体库的访问权限，无需单独分配。
          </p>
          <div v-else class="lib-perms">
            <label v-for="library in libraries" :key="library.id" class="perm-option">
              <input
                type="checkbox"
                :checked="form.library_ids.includes(library.id)"
                @change="toggleLibrary(library.id)"
              />
              <span>{{ library.name }}</span>
              <small>{{ library.movie_count }} 部影片</small>
            </label>
            <p v-if="!libraries.length" class="muted">暂无可分配的媒体库</p>
          </div>
        </div>

        <p v-if="formError" class="dialog-note error">{{ formError }}</p>
      </form>
      <template #footer>
        <GkButton type="button" class="replica-btn" :disabled="saving" @click="modalOpen = false"
          >取消</GkButton
        >
        <GkButton type="button" class="replica-btn primary" :disabled="saving" @click="save">
          {{ saving ? '保存中…' : '保存' }}
        </GkButton>
      </template>
    </GkDialog>
  </section>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import Icon from '../components/Icon.vue'
import GkButton from '../components/geek-ui/GkButton.vue'
import GkTag from '../components/geek-ui/GkTag.vue'
import GkDialog from '../components/geek-ui/GkDialog.vue'
import { librariesApi, usersApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Library, User } from '../types'
import { formatDate } from '../utils/format'

const auth = useAuthStore()
const ui = useUiStore()
const users = ref<User[]>([])
const libraries = ref<Library[]>([])
const loading = ref(true)
const error = ref('')
const modalOpen = ref(false)
const editing = ref<User | null>(null)
const saving = ref(false)
const formError = ref('')
const form = reactive({
  username: '',
  password: '',
  display_name: '',
  role: 'user',
  library_ids: [] as number[],
})

function initialOf(user: User): string {
  return (user.display_name || user.username || '?').slice(0, 1).toUpperCase()
}

function libraryName(id: number): string {
  return libraries.value.find((item) => item.id === id)?.name ?? `#${id}`
}

function toggleLibrary(id: number) {
  const index = form.library_ids.indexOf(id)
  if (index >= 0) form.library_ids.splice(index, 1)
  else form.library_ids.push(id)
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [userResult, libraryResult] = await Promise.all([usersApi.list(), librariesApi.list()])
    users.value = userResult.items
    libraries.value = libraryResult.items
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  Object.assign(form, {
    username: '',
    password: '',
    display_name: '',
    role: 'user',
    library_ids: [] as number[],
  })
  formError.value = ''
  modalOpen.value = true
}

function openEdit(user: User) {
  editing.value = user
  Object.assign(form, {
    username: user.username,
    password: '',
    display_name: user.display_name,
    role: user.role,
    library_ids: [...user.library_ids],
  })
  formError.value = ''
  modalOpen.value = true
}

async function save() {
  if (saving.value) return
  formError.value = ''
  if (!editing.value) {
    if (form.username.trim().length < 3) {
      formError.value = '用户名至少 3 个字符'
      return
    }
    if (form.password.length < 6) {
      formError.value = '密码至少 6 个字符'
      return
    }
  } else if (form.password && form.password.length < 6) {
    formError.value = '新密码至少 6 个字符'
    return
  }
  saving.value = true
  try {
    const libraryIds = form.role === 'admin' ? [] : [...form.library_ids]
    if (editing.value) {
      await usersApi.update(editing.value.id, {
        password: form.password || undefined,
        display_name: form.display_name.trim(),
        role: form.role,
        library_ids: libraryIds,
      })
      ui.pushToast('用户已更新')
    } else {
      await usersApi.create({
        username: form.username.trim(),
        password: form.password,
        display_name: form.display_name.trim(),
        role: form.role,
        library_ids: libraryIds,
      })
      ui.pushToast('用户已创建')
    }
    modalOpen.value = false
    await load()
  } catch (err) {
    formError.value = (err as Error).message
  } finally {
    saving.value = false
  }
}

async function removeUser(user: User) {
  const confirmed = await ui.confirm(`确定删除用户「${user.display_name || user.username}」吗？`, {
    title: '删除用户',
    confirmText: '删除',
  })
  if (!confirmed) return
  try {
    await usersApi.remove(user.id)
    ui.pushToast('用户已删除')
    await load()
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.user-avatar {
  display: grid;
  width: 34px;
  height: 34px;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 50%;
  background: var(--accent-soft);
  color: var(--accent);
  font-size: var(--text-xs);
  font-weight: 700;
}

.perm-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.perm-chips :deep(.permission-tag) {
  border-radius: 999px;
  color: var(--text);
}

.table-empty {
  padding: 28px 0;
  color: var(--muted);
  text-align: center;
}

.user-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.lib-perms {
  display: grid;
  gap: 7px;
}

.perm-option {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 8px 11px;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: rgba(255, 255, 255, 0.02);
  font-size: var(--text-sm);
  cursor: pointer;

  input {
    accent-color: var(--accent);
  }

  small {
    margin-left: auto;
    color: var(--muted);
    font-size: var(--text-xs);
  }
}

.muted {
  color: var(--muted);
  font-size: var(--text-xs);
}
</style>

<template>
  <section class="page">
    <div class="toolbar">
      <div class="search-box">
        <Icon name="search" :size="15" />
        <gk-input
          v-model="keyword"
          class="input"
          placeholder="搜索演员中文名或原名…"
          @keydown.enter="load"
        />
      </div>
      <gk-button type="button" class="replica-btn small" @click="load">搜索</gk-button>
      <span class="count"
        >共 <b>{{ actors.length }}</b> 位演职人员</span
      >
    </div>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载演员…</p>
    </div>
    <div v-else-if="error" class="error-state">
      <span><Icon name="alert" :size="24" /></span>
      <p>加载失败</p>
      <small>{{ error }}</small>
      <gk-button type="button" class="replica-btn primary" @click="load">重试</gk-button>
    </div>
    <template v-else>
      <div v-if="actors.length" class="actor-grid">
        <article v-for="actor in actors" :key="actor.id" class="actor-card">
          <div class="avatar">
            <img
              v-if="actor.avatar"
              :src="mediaUrl(actor.avatar)"
              alt=""
              referrerpolicy="no-referrer"
            />
            <template v-else>{{ avatarInitial(actor.name_cn || actor.name_original) }}</template>
          </div>
          <div class="actor-info">
            <div class="names">
              <b :title="actor.name_cn">{{ actor.name_cn || '未命名' }}</b>
              <small v-if="actor.name_original" :title="actor.name_original">
                {{ actor.name_original }}
              </small>
            </div>
            <gk-badge class="badge blue">{{ actor.movie_count }} 部影片</gk-badge>
          </div>
          <div v-if="actor.characters.length" class="characters">
            <gk-tag
              v-for="role in actor.characters.slice(0, 3)"
              :key="role"
              class="char-chip"
              :title="role"
            >
              饰 {{ role }}
            </gk-tag>
            <span v-if="actor.characters.length > 3" class="char-more">
              +{{ actor.characters.length - 3 }}
            </span>
          </div>
          <div class="card-actions">
            <gk-button
              type="button"
              class="icon-btn"
              :class="{ favorite: actor.favorite }"
              :title="actor.favorite ? '取消收藏' : '收藏演员'"
              :aria-label="actor.favorite ? '取消收藏' : '收藏演员'"
              @click="toggleFavorite(actor)"
            >
              <Icon name="heart" :size="14" :filled="actor.favorite" />
            </gk-button>
            <template v-if="auth.isAdmin">
              <gk-button
                type="button"
                class="icon-btn"
                title="编辑演员"
                aria-label="编辑演员"
                @click="openEdit(actor)"
              >
                <Icon name="edit" :size="14" />
              </gk-button>
              <gk-button
                type="button"
                class="icon-btn danger"
                title="删除演员"
                aria-label="删除演员"
                @click="removeActor(actor)"
              >
                <Icon name="trash" :size="14" />
              </gk-button>
            </template>
          </div>
        </article>
      </div>

      <div v-else class="empty-state">
        <span><Icon name="users" :size="26" /></span>
        <h3>还没有演员</h3>
      </div>
    </template>

    <GkDialog
      :open="modalOpen"
      :title="editing ? '编辑演员' : '添加演员'"
      size="small"
      @close="modalOpen = false"
    >
      <form class="actor-form" @submit.prevent="save">
        <label class="field">
          <span>头像地址</span>
          <gk-input v-model="form.avatar" class="input" placeholder="https://..." />
        </label>
        <label class="field">
          <span>中文名</span>
          <gk-input v-model="form.name_cn" class="input" placeholder="如 林夏" />
        </label>
        <label class="field">
          <span>原名</span>
          <gk-input v-model="form.name_original" class="input" placeholder="如 Lin Xia" />
        </label>
        <label class="field">
          <span>简介</span>
          <textarea v-model="form.overview" class="textarea" rows="5" placeholder="演职人员简介" />
        </label>
        <p class="dialog-note">中文名与原名至少填写一项。</p>
        <p v-if="formError" class="dialog-note error">{{ formError }}</p>
      </form>
      <template #footer>
        <gk-button type="button" class="replica-btn" :disabled="saving" @click="modalOpen = false"
          >取消</gk-button
        >
        <gk-button type="button" class="replica-btn primary" :disabled="saving" @click="save">
          {{ saving ? '保存中…' : '保存' }}
        </gk-button>
      </template>
    </GkDialog>
  </section>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import Icon from '../components/Icon.vue'
import GkDialog from '../components/geek-ui/GkDialog.vue'
import { actorsApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Actor } from '../types'
import { avatarInitial, mediaUrl } from '../utils/format'

const auth = useAuthStore()
const ui = useUiStore()
const actors = ref<Actor[]>([])
const keyword = ref('')
const loading = ref(true)
const error = ref('')
const modalOpen = ref(false)
const editing = ref<Actor | null>(null)
const saving = ref(false)
const formError = ref('')
const form = reactive({ avatar: '', name_cn: '', name_original: '', overview: '' })

async function load() {
  loading.value = true
  error.value = ''
  try {
    const result = await actorsApi.list(keyword.value.trim())
    actors.value = result.items
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

async function toggleFavorite(actor: Actor) {
  try {
    const updated = await actorsApi.setFavorite(actor.id, !actor.favorite)
    const target = actors.value.find((item) => item.id === actor.id)
    if (target) target.favorite = updated.favorite
    ui.pushToast(updated.favorite ? '已收藏演员' : '已取消收藏')
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

function openEdit(actor: Actor) {
  editing.value = actor
  Object.assign(form, {
    avatar: actor.avatar,
    name_cn: actor.name_cn,
    name_original: actor.name_original,
    overview: actor.overview,
  })
  formError.value = ''
  modalOpen.value = true
}

async function save() {
  if (saving.value) return
  formError.value = ''
  if (!form.name_cn.trim() && !form.name_original.trim()) {
    formError.value = '中文名与原名至少填写一项'
    return
  }
  saving.value = true
  try {
    if (editing.value) {
      await actorsApi.update(editing.value.id, { ...form })
      ui.pushToast('演员已更新')
    } else {
      await actorsApi.create({ ...form })
      ui.pushToast('演员已添加')
    }
    modalOpen.value = false
    await load()
  } catch (err) {
    formError.value = (err as Error).message
  } finally {
    saving.value = false
  }
}

async function removeActor(actor: Actor) {
  const confirmed = await ui.confirm(
    `确定删除演员「${actor.name_cn || actor.name_original}」吗？将同时移除其与影片的关联。`,
    { title: '删除演员', confirmText: '删除' },
  )
  if (!confirmed) return
  try {
    await actorsApi.remove(actor.id)
    ui.pushToast('演员已删除')
    await load()
  } catch (err) {
    ui.pushToast((err as Error).message)
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.toolbar .search-box {
  position: relative;
  display: flex;
  flex: 1 1 240px;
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

.count {
  margin-left: auto;
  font-size: var(--text-sm);

  b {
    color: var(--text);
    font-weight: 600;
  }
}

.actor-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 12px;
}

.actor-card {
  position: relative;
  display: grid;
  grid-template-columns: 52px 1fr;
  align-items: center;
  gap: 10px 12px;
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--panel);
  transition: border-color 0.15s;

  &:hover {
    border-color: var(--line-strong);
  }
}

.avatar {
  display: grid;
  width: 52px;
  height: 52px;
  place-items: center;
  overflow: hidden;
  border-radius: 50%;
  background: var(--chip);
  color: var(--accent);
  font-size: 1.125rem;
  font-weight: 700;

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
}

.names {
  display: grid;
  gap: 2px;
  min-width: 0;

  b {
    font-size: var(--text-base);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  small {
    color: var(--muted);
    font-size: var(--text-xs);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.actor-info {
  display: flex;
  min-width: 0;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.characters {
  display: flex;
  grid-column: 1 / -1;
  flex-wrap: wrap;
  gap: 5px;
}

.char-chip {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
}
.char-more {
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--chip);
  color: var(--muted);
  font-size: var(--text-2xs);
  white-space: nowrap;
}

.card-actions {
  display: flex;
  grid-column: 1 / -1;
  justify-content: flex-end;
  gap: 6px;
  padding-top: 8px;
  border-top: 1px solid var(--line);
}

.actor-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

@media (width <= 760px) {
  .count {
    margin-left: 0;
  }
}
</style>

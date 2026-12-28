<template>
  <section class="page">
    <div class="toolbar">
      <div class="search-box">
        <Icon name="search" :size="15" />
        <input v-model="keyword" class="input" placeholder="搜索合集名称…" />
      </div>
      <span class="count"
        >共 <b>{{ filtered.length }}</b> 个合集</span
      >
    </div>

    <p v-if="notice" class="dialog-note success">{{ notice }}</p>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载合集…</p>
    </div>
    <div v-else-if="error" class="error-state">
      <span><Icon name="alert" :size="24" /></span>
      <p>合集加载失败</p>
      <small>{{ error }}</small>
      <button type="button" class="replica-btn primary" @click="load">重试</button>
    </div>
    <div v-else-if="filtered.length" class="collection-grid">
      <RouterLink
        v-for="collection in filtered"
        :key="collection.id"
        class="collection-card"
        :to="{ name: 'collection-detail', params: { id: collection.id } }"
      >
        <div class="cover">
          <img
            v-if="coverUrl(collection)"
            :src="coverUrl(collection)"
            alt=""
            loading="lazy"
            referrerpolicy="no-referrer"
          />
          <span v-else class="cover-ph"><Icon name="collection" :size="34" /></span>
          <span class="cover-count">{{ collection.movie_count }} 部影片</span>
        </div>
        <div class="body">
          <h3 :title="collection.name">{{ collection.name }}</h3>
          <small>{{ sourceLabel(collection) }}</small>
        </div>
      </RouterLink>
    </div>
    <div v-else class="empty-state">
      <span><Icon name="collection" :size="26" /></span>
      <h3>{{ keyword.trim() ? '没有匹配的合集' : '还没有合集' }}</h3>
      <p>{{ keyword.trim() ? '尝试更换关键词。' : '影片刮削到合集信息后会自动归类到这里。' }}</p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import Icon from '../components/Icon.vue'
import { collectionsApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'
import type { Collection } from '../types'
import { mediaUrl } from '../utils/format'

const auth = useAuthStore()
const ui = useUiStore()
const collections = ref<Collection[]>([])
const keyword = ref('')
const loading = ref(true)
const syncing = ref(false)
const notice = ref('')
const error = ref('')

const filtered = computed(() => {
  const query = keyword.value.trim().toLowerCase()
  if (!query) return collections.value
  return collections.value.filter((collection) => collection.name.toLowerCase().includes(query))
})

function coverUrl(collection: Collection) {
  return mediaUrl(collection.backdrop || collection.poster)
}

function sourceLabel(collection: Collection) {
  if (collection.source === 'tmdb') return 'TheMovieDB'
  return collection.source || '自动归类'
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const result = await collectionsApi.list()
    collections.value = result.items
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

async function syncCollections() {
  if (syncing.value) return
  syncing.value = true
  notice.value = ''
  try {
    const result = await collectionsApi.sync()
    notice.value = result.message
    ui.pushToast(result.failed > 0 ? '合集同步部分完成' : '合集同步完成')
    await load()
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    syncing.value = false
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

.count {
  margin-left: auto;
  font-size: var(--text-sm);

  b {
    color: var(--text);
    font-weight: 600;
  }
}

.collection-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(230px, 1fr));
  gap: 16px;
}

.collection-card {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--card);
  color: inherit;
  text-decoration: none;
  transition:
    border-color 0.2s,
    transform 0.2s;

  &:hover {
    border-color: var(--line-strong);
    transform: translateY(-2px);
  }

  .cover {
    position: relative;
    aspect-ratio: 16 / 9;
    overflow: hidden;
    background: rgb(18, 19, 23);

    img {
      display: block;
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
  }

  .cover-ph {
    position: absolute;
    inset: 0;
    display: grid;
    place-items: center;
    color: rgb(70, 73, 84);
  }

  .cover-count {
    position: absolute;
    right: 10px;
    bottom: 10px;
    height: 22px;
    padding: 0 8px;
    border-radius: 6px;
    background: rgba(0, 0, 0, 0.72);
    color: #fff;
    font-size: var(--text-xs);
    line-height: 22px;
  }

  .body {
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding: 12px 14px 14px;

    h3 {
      margin: 0;
      overflow: hidden;
      font-size: var(--text-base);
      font-weight: 600;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    small {
      color: var(--muted);
      font-size: var(--text-xs);
    }
  }
}

@media (width <= 760px) {
  .count {
    margin-left: 0;
  }

  .collection-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 10px;
  }
}
</style>

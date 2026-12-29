<template>
  <section class="page">
    <div class="toolbar">
      <form class="search" @submit.prevent="applySearch">
        <Icon name="search" :size="14" />
        <input v-model="keyword" class="input" type="search" placeholder="搜索剧名" />
        <GkButton type="submit" class="replica-btn small">搜索</GkButton>
      </form>
      <div class="bar-end">
        <span class="result"
          >共 <b>{{ total }}</b> 部剧集</span
        >
      </div>
    </div>

    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载剧集…</p>
    </div>

    <div v-else-if="error" class="error-state">
      <span><Icon name="alert" :size="24" /></span>
      <p>剧集加载失败</p>
      <small>{{ error }}</small>
      <GkButton type="button" class="replica-btn primary" @click="load">重试</GkButton>
    </div>

    <template v-else-if="items.length">
      <div class="series-grid">
        <article
          v-for="item in items"
          :key="item.id"
          class="series-card"
          @click="goDetail(item.id)"
        >
          <div class="cover">
            <div v-if="!item.cover" class="ph" aria-hidden="true">
              {{ avatarInitial(item.title) }}
            </div>
            <img
              v-else
              :src="mediaUrl(item.cover)"
              alt=""
              loading="lazy"
              referrerpolicy="no-referrer"
            />
            <span v-if="item.rating" class="score">
              <Icon name="star" :size="11" filled />
              {{ item.rating.toFixed(1) }}
            </span>
          </div>
          <div class="body">
            <h3 class="title" :title="item.title">{{ item.title || '未命名剧集' }}</h3>
            <div class="sub">
              <span>{{ item.first_air_date ? item.first_air_date.slice(0, 4) : '未知年份' }}</span>
              <span v-if="item.episode_count">
                {{ item.season_count }} 季 · {{ item.episode_count }} 集
              </span>
            </div>
          </div>
        </article>
      </div>

      <div class="pagination">
        <GkButton
          type="button"
          class="replica-btn"
          :disabled="page <= 1 || loading"
          @click="goPage(page - 1)"
        >
          <Icon name="chevronLeft" :size="14" />
          上一页
        </GkButton>
        <span class="page-info">第 {{ page }} / {{ totalPages }} 页</span>
        <GkButton
          type="button"
          class="replica-btn"
          :disabled="page >= totalPages || loading"
          @click="goPage(page + 1)"
        >
          下一页
          <Icon name="chevronRight" :size="14" />
        </GkButton>
      </div>
    </template>

    <div v-else class="empty-state">
      <span><Icon name="collection" :size="26" /></span>
      <h3>还没有剧集</h3>
      <p>把媒体库类型设为「电视剧」并扫描目录，单集文件会按剧集自动归类。</p>
      <RouterLink class="replica-btn primary" to="/libraries">前往媒体库</RouterLink>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import Icon from '../components/Icon.vue'
import GkButton from '../components/geek-ui/GkButton.vue'
import { seriesApi } from '../services/api'
import type { Series } from '../types'
import { avatarInitial, mediaUrl } from '../utils/format'

const router = useRouter()
const route = useRoute()
const pageSize = 24
const items = ref<Series[]>([])
const total = ref(0)
const page = ref(1)
const keyword = ref('')
const appliedKeyword = ref('')
const loading = ref(true)
const error = ref('')

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

async function load() {
  loading.value = true
  error.value = ''
  try {
    const params: Record<string, string | number> = { page: page.value, page_size: pageSize }
    if (appliedKeyword.value) params.query = appliedKeyword.value
    if (typeof route.query.library_id === 'string' && route.query.library_id) {
      params.library_id = route.query.library_id
    }
    const result = await seriesApi.list(params)
    items.value = result.items
    total.value = result.total
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

function applySearch() {
  appliedKeyword.value = keyword.value.trim()
  page.value = 1
  void load()
}

function goPage(target: number) {
  if (target < 1 || target > totalPages.value) return
  page.value = target
  void load()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function goDetail(id: number) {
  void router.push({ name: 'series-detail', params: { id } })
}

watch(
  () => route.query.library_id,
  () => {
    page.value = 1
    void load()
  },
)

onMounted(load)
</script>

<style scoped lang="scss">
@use '../styles/mixins' as *;

.search {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--muted);

  .input {
    width: 220px;
  }
}

.bar-end {
  display: flex;
  margin-left: auto;
  align-items: center;
  gap: 8px 14px;
  font-variant-numeric: tabular-nums;

  .result b {
    color: var(--text);
    font-weight: 600;
  }
}

.series-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 16px;
}

.series-card {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--card);
  cursor: pointer;
  transition: border-color 0.2s;

  &:hover {
    border-color: var(--line-strong);
  }
}

.series-card .cover {
  position: relative;
  aspect-ratio: 0.7 / 1;
  overflow: hidden;
  background: rgb(18, 19, 23);

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .ph {
    display: grid;
    width: 100%;
    height: 100%;
    place-items: center;
    color: rgb(44, 46, 55);
    font-size: 2.5rem;
    font-weight: 800;
  }

  .score {
    position: absolute;
    right: 8px;
    bottom: 8px;
    display: inline-flex;
    height: 22px;
    align-items: center;
    gap: 3px;
    padding: 0 8px;
    border-radius: 6px;
    background: rgba(0, 0, 0, 0.72);
    color: var(--gold);
    font-size: var(--text-xs);
    font-weight: 600;
  }
}

.series-card .body {
  display: flex;
  flex: 1 1 0%;
  flex-direction: column;
  gap: 7px;
  padding: 12px;

  .title {
    display: -webkit-box;
    min-height: 2.9em;
    margin: 0;
    overflow: hidden;
    font-size: var(--text-base);
    font-weight: 600;
    line-height: 1.45;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
  }

  .sub {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 8px;
    color: var(--muted);
    font-size: var(--text-xs);
    font-variant-numeric: tabular-nums;
  }
}

.pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 14px;
  padding: 6px 0 4px;
}

.page-info {
  color: var(--muted);
  font-size: var(--text-sm);
  font-variant-numeric: tabular-nums;
}

@include mobile {
  .search .input {
    width: 140px;
  }

  .series-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 10px;
  }

  .bar-end {
    margin-left: 0;
  }
}
</style>

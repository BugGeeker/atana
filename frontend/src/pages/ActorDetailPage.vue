<template>
  <section class="page actor-detail-page">
    <div v-if="loading" class="loading-state">
      <span class="spinner" />
      <p>正在加载演职人员…</p>
    </div>
    <div v-else-if="error" class="error-state">
      <span><Icon name="alert" :size="24" /></span>
      <p>演职人员加载失败</p>
      <small>{{ error }}</small>
      <GkButton @click="load">重试</GkButton>
    </div>
    <template v-else-if="actor">
      <section class="profile">
        <div class="avatar">
          <img
            v-if="actor.avatar"
            :src="mediaUrl(actor.avatar)"
            alt=""
            referrerpolicy="no-referrer"
          />
          <template v-else>{{ avatarInitial(actor.name_cn || actor.name_original) }}</template>
        </div>
        <div class="profile-info">
          <div class="identity">
            <h1>{{ actor.name_cn || actor.name_original }}</h1>
            <p v-if="actor.name_original && actor.name_original !== actor.name_cn" class="original">
              {{ actor.name_original }}
            </p>
            <p class="overview">{{ actor.overview || '暂无简介' }}</p>
          </div>
          <GkButton
            class="favorite"
            shape="circle"
            size="large"
            :variant="actor.favorite ? 'accent' : 'default'"
            :disabled="saving"
            :aria-pressed="actor.favorite"
            :title="actor.favorite ? '取消收藏' : '收藏'"
            @click="toggleFavorite"
          >
            <template #icon><Icon name="heart" :size="24" :filled="actor.favorite" /></template>
          </GkButton>
        </div>
      </section>
      <section v-for="group in groups" :key="group.job" class="credits">
        <header>
          <h2>作为{{ group.job }}</h2>
          <span>{{ group.items.length }} 部</span>
        </header>
        <div class="credit-grid">
          <RouterLink
            v-for="item in group.items"
            :key="`${item.media_type}-${item.media_id}`"
            class="credit-card"
            :to="
              item.media_type === 'series'
                ? { name: 'series-detail', params: { id: item.media_id } }
                : { name: 'movie-detail', params: { id: item.media_id } }
            "
          >
            <div class="cover">
              <img
                v-if="item.cover"
                :src="mediaUrl(item.cover)"
                alt=""
                referrerpolicy="no-referrer"
              /><Icon v-else name="movie" :size="24" />
            </div>
            <b :title="item.title">{{ item.title }}</b>
            <small>{{
              item.character
                ? `饰 ${item.character}`
                : item.media_type === 'series'
                  ? '剧集'
                  : '影片'
            }}</small>
          </RouterLink>
        </div>
      </section>
      <section v-if="!groups.length" class="panel empty">
        <Icon name="movie" :size="24" />
        <p>暂无关联影片或剧集</p>
      </section>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, RouterLink, useRoute } from 'vue-router'
import Icon from '../components/Icon.vue'
import GkButton from '../components/geek-ui/GkButton.vue'
import { actorsApi } from '../services/api'
import { useUiStore } from '../stores/ui'
import type { Actor, ActorCredit } from '../types'
import { avatarInitial, mediaUrl } from '../utils/format'

const route = useRoute()
const ui = useUiStore()
const actor = ref<Actor | null>(null)
const credits = ref<ActorCredit[]>([])
const loading = ref(true)
const error = ref('')
const saving = ref(false)
const groups = computed(() => {
  const result = new Map<string, ActorCredit[]>()
  for (const item of credits.value) {
    const job = item.job?.trim() || '演员'
    const items = result.get(job) || []
    items.push(item)
    result.set(job, items)
  }
  return [...result].map(([job, items]) => ({ job, items }))
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    const result = await actorsApi.get(Number(route.params.id))
    actor.value = result.actor
    credits.value = result.credits
    document.title = `${result.actor.name_cn || result.actor.name_original} · Atana`
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}
async function toggleFavorite() {
  if (!actor.value || saving.value) return
  saving.value = true
  try {
    actor.value = await actorsApi.setFavorite(actor.value.id, !actor.value.favorite)
    ui.pushToast(actor.value.favorite ? '已收藏演职人员' : '已取消收藏')
  } catch (err) {
    ui.pushToast((err as Error).message)
  } finally {
    saving.value = false
  }
}
watch(
  () => route.params.id,
  () => void load(),
  { immediate: true },
)

onBeforeRouteLeave(() => ui.setHeaderBackVisible(false))
onMounted(() => ui.setHeaderBackVisible(true))
</script>

<style scoped lang="scss">
.page {
  display: flex;
  flex-direction: column;
  gap: 18px;
}
.panel {
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--panel);
}
.profile {
  display: flex;
  align-items: flex-start;
  gap: 24px;
}
.profile-info {
  display: flex;
  min-width: 0;
  flex: 1;
  flex-direction: column;
  align-items: flex-start;
  gap: 18px;
}
.avatar {
  display: grid;
  width: 214px;
  height: 320px;
  flex: 0 0 auto;
  place-items: center;
  overflow: hidden;
  border-radius: 12px;
  background: var(--chip);
  color: var(--accent);
  font-size: 3rem;
  font-weight: 700;
  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
}
.identity {
  min-width: 0;
  flex: 1;
}
h1 {
  margin: 0;
  font-size: 2rem;
}
.original {
  margin: 5px 0 0;
  color: var(--muted);
}
.overview {
  max-width: 850px;
  margin: 14px 0 0;
  color: var(--text);
  line-height: 1.7;
  white-space: pre-wrap;
}
.favorite {
  flex: 0 0 auto;
}
.credits {
  margin-top: 18px;
}
.credits header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.credits h2 {
  margin: 0;
  font-size: var(--text-lg);
}
.credits header span,
.credit-card small {
  color: var(--muted);
  font-size: var(--text-xs);
}
.credit-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 16px;
}
.credit-card {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 5px;
  color: var(--text);
  text-decoration: none;
}
.cover {
  display: grid;
  aspect-ratio: 2 / 3;
  place-items: center;
  overflow: hidden;
  border-radius: 8px;
  background: var(--chip);
  color: var(--muted);
  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
}
.credit-card b,
.credit-card small {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.credit-card:hover b {
  color: var(--accent);
}
.empty {
  display: grid;
  justify-items: center;
  padding: 36px;
  color: var(--muted);
}
@media (width <= 760px) {
  .profile {
    align-items: flex-start;
    flex-wrap: wrap;
    padding: 18px;
    gap: 16px;
  }
  .avatar {
    max-width: 100%;
    font-size: 2rem;
  }
  h1 {
    font-size: 1.5rem;
  }
}
</style>

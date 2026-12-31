<template>
  <GkDialog :open="open" title="编辑影片" size="xlarge" @close="emit('close')">
    <form class="movie-form" @submit.prevent="submit">
      <section class="form-section">
        <h3>基本信息</h3>
        <div class="form-grid">
          <label class="field">
            <span>片名 *</span>
            <gk-input v-model="form.title" class="input" placeholder="影片显示片名" required />
          </label>
          <label class="field">
            <span>原始片名</span>
            <gk-input v-model="form.original_title" class="input" placeholder="原名 / 外文名" />
          </label>
          <label class="field">
            <span>番号（仅 JAV 影片）</span>
            <gk-input v-model="form.code" class="input" placeholder="如 SSIS-123，普通影视留空" />
          </label>
          <label class="field">
            <span>所属媒体库 *</span>
            <gk-select v-model.number="form.library_id" required>
              <gk-select-option :value="0" disabled>请选择媒体库</gk-select-option>
              <gk-select-option v-for="library in libraries" :key="library.id" :value="library.id">
                {{ library.name }}
              </gk-select-option>
            </gk-select>
          </label>
          <label class="field">
            <span>上映日期</span>
            <gk-input v-model="form.release_date" class="input" type="date" />
          </label>
          <label class="field">
            <span>国家 / 地区</span>
            <gk-input v-model="form.country" class="input" placeholder="如 中国大陆 / 日本" />
          </label>
          <label class="field">
            <span>分级</span>
            <gk-input v-model="form.certification" class="input" placeholder="如 PG-13 / R" />
          </label>
          <label class="field">
            <span>评分（0 - 10）</span>
            <gk-input
              v-model.number="form.rating"
              class="input"
              type="number"
              min="0"
              max="10"
              step="0.1"
            />
          </label>
          <label class="field full">
            <span>简介</span>
            <textarea v-model="form.overview" class="textarea" placeholder="影片剧情简介" />
          </label>
        </div>
      </section>

      <section class="form-section">
        <h3>图片素材</h3>
        <div class="form-grid">
          <label class="field full">
            <span>封面地址</span>
            <gk-input
              v-model="form.cover"
              class="input"
              placeholder="https://example.com/poster.jpg"
            />
          </label>
          <label class="field">
            <span>背景图地址</span>
            <gk-input v-model="form.backdrop" class="input" placeholder="https://..." />
          </label>
          <label class="field">
            <span>LOGO 地址</span>
            <gk-input v-model="form.logo" class="input" placeholder="https://..." />
          </label>
        </div>
      </section>

      <section class="form-section">
        <h3>媒体文件</h3>
        <div class="form-grid">
          <label class="field full">
            <span>文件路径（相对于媒体库根目录）</span>
            <gk-input v-model="form.file_path" class="input" placeholder="如 movies/ABC-123.mp4" />
            <small>留空表示仅登记元数据；文件存在时可直接播放。</small>
          </label>
        </div>
      </section>

      <section class="form-section">
        <h3>分类</h3>
        <div class="pick-chips">
          <button
            v-for="category in categories"
            :key="category.id"
            type="button"
            class="pick-chip"
            :class="{ on: form.category_ids.includes(category.id) }"
            @click="toggleCategory(category.id)"
          >
            {{ category.display_name || category.raw_name }}
          </button>
          <span v-if="!categories.length" class="muted-tip">暂无分类，可先在「分类」页面创建</span>
        </div>
      </section>

      <section class="form-section">
        <div class="section-head">
          <h3>演员与职能</h3>
          <button type="button" class="replica-btn small" @click="addActor">
            <Icon name="plus" :size="13" />
            添加演员
          </button>
        </div>
        <div v-if="form.actors.length" class="actor-rows">
          <div v-for="(actor, index) in form.actors" :key="index" class="actor-row">
            <gk-input v-model="actor.name_cn" class="input" placeholder="中文名" />
            <gk-input v-model="actor.name_original" class="input" placeholder="原名" />
            <gk-input v-model="actor.character" class="input" placeholder="饰演角色" />
            <gk-select v-model="actor.job">
              <gk-select-option value="演员">演员</gk-select-option>
              <gk-select-option value="导演">导演</gk-select-option>
              <gk-select-option value="编剧">编剧</gk-select-option>
              <gk-select-option value="制片人">制片人</gk-select-option>
              <gk-select-option value="摄影">摄影</gk-select-option>
              <gk-select-option value="剪辑">剪辑</gk-select-option>
            </gk-select>
            <button
              type="button"
              class="icon-btn danger"
              title="移除"
              aria-label="移除演员"
              @click="form.actors.splice(index, 1)"
            >
              <Icon name="trash" :size="14" />
            </button>
          </div>
        </div>
        <p v-else class="muted-tip">暂无演员，可点击右上角「添加演员」或通过刮削自动填充。</p>
      </section>

      <p v-if="error" class="dialog-note error">{{ error }}</p>
    </form>

    <template #footer>
      <button type="button" class="replica-btn" :disabled="saving" @click="emit('close')">
        取消
      </button>
      <button type="button" class="replica-btn primary" :disabled="saving" @click="submit">
        <span v-if="saving" class="mini-spinner" />
        {{ saving ? '保存中…' : '保存影片' }}
      </button>
    </template>
  </GkDialog>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import GkDialog from './geek-ui/GkDialog.vue'
import Icon from './Icon.vue'
import { moviesApi } from '../services/api'
import type { Category, Library, Movie, MovieActorInput, MovieInput } from '../types'

const props = defineProps<{
  open: boolean
  movie: Movie | null
  libraries: Library[]
  categories: Category[]
}>()

const emit = defineEmits<{
  close: []
  saved: [movie: Movie]
}>()

interface FormState {
  library_id: number
  title: string
  original_title: string
  code: string
  cover: string
  backdrop: string
  logo: string
  overview: string
  rating: number
  release_date: string
  certification: string
  country: string
  file_path: string
  scrape_source: string
  scrape_source_id: string
  scrape_source_url: string
  category_ids: number[]
  actors: MovieActorInput[]
}

const form = reactive<FormState>(emptyForm())
const saving = ref(false)
const error = ref('')

function emptyForm(): FormState {
  return {
    library_id: 0,
    title: '',
    original_title: '',
    code: '',
    cover: '',
    backdrop: '',
    logo: '',
    overview: '',
    rating: 0,
    release_date: '',
    certification: '',
    country: '',
    file_path: '',
    scrape_source: '',
    scrape_source_id: '',
    scrape_source_url: '',
    category_ids: [],
    actors: [],
  }
}

watch(
  () => props.open,
  (open) => {
    const movie = props.movie
    if (!open || !movie) return
    error.value = ''
    Object.assign(form, {
      library_id: movie.library_id,
      title: movie.title,
      original_title: movie.original_title,
      code: movie.code,
      cover: movie.cover,
      backdrop: movie.backdrop,
      logo: movie.logo,
      overview: movie.overview,
      rating: movie.rating,
      release_date: movie.release_date,
      certification: movie.certification,
      country: movie.country,
      file_path: movie.file_path,
      scrape_source: movie.scrape_source,
      scrape_source_id: movie.scrape_source_id,
      scrape_source_url: movie.scrape_source_url,
      category_ids: movie.categories.map((category) => category.id),
      actors: movie.actors.map((actor) => ({
        actor_id: actor.actor_id,
        name_cn: actor.name_cn,
        name_original: actor.name_original,
        avatar: actor.avatar,
        character: actor.character,
        job: actor.job || '演员',
      })),
    } satisfies FormState)
  },
)

function toggleCategory(id: number) {
  const index = form.category_ids.indexOf(id)
  if (index >= 0) form.category_ids.splice(index, 1)
  else form.category_ids.push(id)
}

function addActor() {
  form.actors.push({ name_cn: '', name_original: '', character: '', job: '演员' })
}

async function submit() {
  if (saving.value) return
  const movie = props.movie
  if (!movie) {
    error.value = '缺少要编辑的影片'
    return
  }
  error.value = ''
  if (!form.title.trim()) {
    error.value = '请填写片名'
    return
  }
  if (!form.library_id) {
    error.value = '请选择所属媒体库'
    return
  }
  const payload: MovieInput = {
    library_id: form.library_id,
    title: form.title.trim(),
    original_title: form.original_title.trim(),
    code: form.code.trim(),
    cover: form.cover.trim(),
    backdrop: form.backdrop.trim(),
    logo: form.logo.trim(),
    overview: form.overview,
    rating: Number(form.rating) || 0,
    release_date: form.release_date,
    country: form.country.trim(),
    certification: form.certification.trim(),
    scrape_source: form.scrape_source,
    scrape_source_id: form.scrape_source_id,
    scrape_source_url: form.scrape_source_url,
    file_path: form.file_path.trim(),
    category_ids: [...form.category_ids],
    actors: form.actors
      .filter((actor) => actor.name_cn.trim() || actor.name_original.trim())
      .map((actor) => ({
        actor_id: actor.actor_id,
        name_cn: actor.name_cn.trim(),
        name_original: actor.name_original.trim(),
        avatar: actor.avatar,
        character: actor.character.trim(),
        job: actor.job,
      })),
  }
  saving.value = true
  try {
    const saved = await moviesApi.update(movie.id, payload)
    emit('saved', saved)
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    saving.value = false
  }
}
</script>

<style scoped lang="scss">
.movie-form {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.pick-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.pick-chip {
  height: 32px;
  padding: 0 12px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.02);
  color: var(--muted);
  font-size: var(--text-xs);
  font-weight: 500;
  cursor: pointer;
  transition:
    border-color 0.15s,
    color 0.15s,
    background 0.15s;

  &:hover {
    border-color: var(--line-strong);
    color: var(--text);
  }

  &.on {
    border-color: rgba(255, 92, 122, 0.42);
    background: var(--accent-soft);
    color: var(--text);
    font-weight: 600;
  }
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.actor-rows {
  display: grid;
  gap: 8px;
}

.actor-row {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr 108px 34px;
  gap: 8px;
  align-items: center;

  .input {
    min-height: 34px;
    padding: 0 10px;
  }

  .gk-select {
    min-height: 34px;
  }
  .gk-select :deep(.gk-select-trigger) {
    min-height: 34px;
    padding: 0 10px;
  }
}

.muted-tip {
  margin: 0;
  color: var(--muted);
  font-size: var(--text-xs);
}

.mini-spinner {
  width: 13px;
  height: 13px;
  border: 2px solid rgba(255, 255, 255, 0.35);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

@media (width <= 760px) {
  .actor-row {
    grid-template-columns: 1fr 1fr;
  }
}
</style>

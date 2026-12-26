<template>
  <ModalDialog :open="open" title="筛选与排序" dialog-class="small" @close="emit('close')">
    <div class="filter-form">
      <label class="field">
        <span>媒体库</span>
        <select v-model.number="form.library_id" class="select">
          <option :value="0">全部媒体库</option>
          <option v-for="library in libraries" :key="library.id" :value="library.id">
            {{ library.name }}
          </option>
        </select>
      </label>

      <label class="field">
        <span>分类</span>
        <select v-model.number="form.category_id" class="select">
          <option :value="0">全部分类</option>
          <option v-for="category in categories" :key="category.id" :value="category.id">
            {{ category.display_name || category.raw_name }}{{ category.visible ? '' : '（隐藏）' }}
          </option>
        </select>
      </label>

      <label class="field">
        <span>演员</span>
        <select v-model.number="form.actor_id" class="select">
          <option :value="0">全部演员</option>
          <option v-for="actor in actors" :key="actor.id" :value="actor.id">
            {{ actor.name_cn || actor.name_original }}
          </option>
        </select>
      </label>

      <div class="form-grid">
        <label class="field">
          <span>国家 / 地区</span>
          <input v-model="form.country" class="input" placeholder="如 日本" />
        </label>
        <label class="field">
          <span>刮削状态</span>
          <select v-model="form.scraped" class="select">
            <option value="">全部</option>
            <option value="yes">已刮削</option>
            <option value="no">未刮削</option>
          </select>
        </label>
        <label class="field">
          <span>排序字段</span>
          <select v-model="form.sort" class="select">
            <option value="added">入库时间</option>
            <option value="date">上映日期</option>
            <option value="score">评分</option>
            <option value="title">片名</option>
            <option value="code">影片代码</option>
            <option value="updated">更新时间</option>
          </select>
        </label>
        <label class="field">
          <span>排序方向</span>
          <select v-model="form.order" class="select">
            <option value="desc">降序</option>
            <option value="asc">升序</option>
          </select>
        </label>
      </div>
    </div>

    <template #footer>
      <button type="button" class="replica-btn ghost footer-left" @click="reset">清空条件</button>
      <button type="button" class="replica-btn" @click="emit('close')">取消</button>
      <button type="button" class="replica-btn primary" @click="apply">应用筛选</button>
    </template>
  </ModalDialog>
</template>

<script setup lang="ts">
import { reactive, watch } from 'vue'
import ModalDialog from './ModalDialog.vue'
import type { Actor, Category, Library, MovieFilters } from '../types'

const props = defineProps<{
  open: boolean
  filters: MovieFilters
  libraries: Library[]
  categories: Category[]
  actors: Actor[]
}>()

const emit = defineEmits<{
  close: []
  apply: [filters: MovieFilters]
}>()

const form = reactive<MovieFilters>({ ...props.filters })

watch(
  () => props.open,
  (open) => {
    if (open) Object.assign(form, props.filters)
  },
)

function reset() {
  Object.assign(form, {
    query: props.filters.query,
    library_id: 0,
    category_id: 0,
    actor_id: 0,
    country: '',
    scraped: '',
    sort: 'added',
    order: 'desc',
  } satisfies MovieFilters)
}

function apply() {
  emit('apply', { ...form, query: props.filters.query })
  emit('close')
}
</script>

<style scoped lang="scss">
.filter-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.footer-left {
  margin-right: auto;
}
</style>

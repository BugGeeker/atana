<template>
  <div v-if="open" class="filter-panel" @click.stop>
    <div v-for="row in rows" :key="row.key" class="filter-row">
      <span class="filter-label">{{ row.label }}</span>
      <div class="filter-options">
        <button
          type="button"
          class="filter-opt"
          :class="{ on: filters[row.key] === row.default }"
          @click="select(row.key, row.default)"
        >
          全部
        </button>
        <button
          v-for="option in row.options"
          :key="option.value"
          type="button"
          class="filter-opt"
          :class="{ on: String(filters[row.key]) === String(option.value) }"
          @click="select(row.key, option.value)"
        >
          {{ option.label }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Category, MovieFilters } from '../types'

const props = defineProps<{
  open: boolean
  filters: MovieFilters
  categories: Category[]
  countries: string[]
  years: string[]
}>()

const emit = defineEmits<{
  update: [key: keyof MovieFilters, value: string | number]
}>()

interface FilterOption {
  value: string | number
  label: string
}

interface FilterRow {
  key: keyof MovieFilters
  label: string
  default: string | number
  options: FilterOption[]
}

const rows = computed<FilterRow[]>(() => [
  {
    key: 'category_id',
    label: '影片类型',
    default: 0,
    options: props.categories.map((category) => ({
      value: category.id,
      label: category.display_name || category.raw_name,
    })),
  },
  {
    key: 'resolution',
    label: '分辨率',
    default: '',
    options: ['4K', '1080P', '720P', '480P'].map((value) => ({ value, label: value })),
  },
  {
    key: 'video_range',
    label: '视频动态范围',
    default: '',
    options: ['SDR', 'HDR10', 'HDR10+', '杜比视界'].map((value) => ({ value, label: value })),
  },
  {
    key: 'audio_spec',
    label: '音频规格',
    default: '',
    options: ['杜比全景声', 'TrueHD', 'DTS-HD', 'DTS', 'DDP', 'AC3', 'AAC'].map((value) => ({
      value,
      label: value,
    })),
  },
  {
    key: 'country',
    label: '国家 / 地区',
    default: '',
    options: props.countries.map((value) => ({ value, label: value })),
  },
  {
    key: 'year',
    label: '发行年份',
    default: '',
    options: props.years.map((value) => ({ value, label: value })),
  },
  {
    key: 'watched',
    label: '是否已观看',
    default: '',
    options: [
      { value: 'yes', label: '已观看' },
      { value: 'no', label: '未观看' },
    ],
  },
  {
    key: 'favorite',
    label: '是否收藏',
    default: '',
    options: [
      { value: 'yes', label: '已收藏' },
      { value: 'no', label: '未收藏' },
    ],
  },
])

function select(key: keyof MovieFilters, value: string | number) {
  if (key === 'category_id') emit('update', key, Number(value))
  else emit('update', key, String(value))
}
</script>

<style scoped lang="scss">
.filter-panel {
  display: flex;
  flex: 1 1 100%;
  max-height: 340px;
  flex-direction: column;
  gap: 2px;
  padding: 12px 16px;
  overflow: auto;
  border: 1px solid var(--line);
  border-radius: 14px;
  background: var(--panel);
  animation: filter-panel-in 0.16s ease-out;
}

@keyframes filter-panel-in {
  from {
    opacity: 0;
    translate: 0 -4px;
  }

  to {
    opacity: 1;
    translate: 0 0;
  }
}

.filter-row {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  padding: 4px 0;
}

.filter-label {
  flex: 0 0 84px;
  padding-top: 5px;
  color: var(--muted);
  font-size: var(--text-xs);
  font-weight: 600;
  letter-spacing: 0.03em;
}

.filter-options {
  display: flex;
  min-width: 0;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px 4px;
}

.filter-opt {
  padding: 4px 8px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--text);
  font-size: var(--text-sm);
  line-height: 1.4;
  white-space: nowrap;
  cursor: pointer;
  transition:
    background-color 0.12s,
    color 0.12s;

  &:hover {
    background: var(--control);
    color: var(--accent);
  }

  &.on {
    color: var(--accent);
    font-weight: 600;
  }
}

@media (width <= 760px) {
  .filter-row {
    flex-direction: column;
    gap: 4px;
  }

  .filter-label {
    flex-basis: auto;
    padding-top: 0;
  }
}
</style>

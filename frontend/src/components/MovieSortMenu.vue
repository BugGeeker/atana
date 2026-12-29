<template>
  <GkDropdownMenu
    v-model:open="menuOpen"
    :items="items"
    placement="left"
    @select="selectItem"
  >
    <template #trigger>
      <button
        type="button"
        class="tool"
        :class="{ on: menuOpen }"
        aria-haspopup="menu"
        :aria-expanded="menuOpen"
      >
        {{ currentLabel }}
        <Icon name="chevronDown" :size="13" />
      </button>
    </template>

    <template #item="{ item }">
      <span>{{ item.label }}</span>
      <Icon v-if="isSelected(item.value)" name="check" :size="14" class="sort-check" />
    </template>
  </GkDropdownMenu>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import GkDropdownMenu, { type GkDropdownItem } from './geek-ui/GkDropdownMenu.vue'
import Icon from './Icon.vue'

const props = defineProps<{
  sort: string
  order: 'asc' | 'desc'
}>()

const emit = defineEmits<{
  update: [key: 'sort' | 'order', value: string]
}>()

const fields = [
  { value: 'added', label: '添加日期' },
  { value: 'date', label: '发行日期' },
  { value: 'title', label: '标题' },
  { value: 'score', label: '评分' },
]

const directions = [
  { value: 'asc', label: '升序' },
  { value: 'desc', label: '降序' },
] as const

const menuOpen = ref(false)
const items = computed<GkDropdownItem[]>(() => [
  ...fields.map((field) => ({ label: field.label, value: `sort:${field.value}` })),
  { divider: true },
  ...directions.map((direction) => ({
    label: direction.label,
    value: `order:${direction.value}`,
  })),
])

const currentLabel = computed(() => {
  const field = fields.find((item) => item.value === props.sort)
  return field ? field.label : '添加日期'
})

function isSelected(value: unknown) {
  if (typeof value !== 'string') return false
  if (value.startsWith('sort:')) return props.sort === value.slice('sort:'.length)
  if (value.startsWith('order:')) return props.order === value.slice('order:'.length)
  return false
}

function selectItem(item: GkDropdownItem) {
  if (typeof item.value !== 'string') return
  const [key, value] = item.value.split(':')
  if ((key === 'sort' || key === 'order') && value) emit('update', key, value)
}
</script>

<style scoped lang="scss">
.sort-check {
  margin-left: auto;
  color: var(--accent);
}
</style>

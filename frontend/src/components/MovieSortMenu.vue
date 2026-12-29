<template>
  <div ref="root" class="sort-wrap">
    <gk-button
      type="button"
      class="tool"
      :class="{ on: menuOpen }"
      aria-haspopup="menu"
      :aria-expanded="menuOpen"
      @click="menuOpen = !menuOpen"
    >
      {{ currentLabel }}
      <Icon name="chevronDown" :size="13" />
    </gk-button>
    <div v-if="menuOpen" class="sort-menu" role="menu">
      <gk-button
        v-for="field in fields"
        :key="field.value"
        type="button"
        class="sort-item"
        role="menuitemradio"
        :aria-checked="sort === field.value"
        @click="emit('update', 'sort', field.value)"
      >
        {{ field.label }}
        <Icon v-if="sort === field.value" name="check" :size="14" class="sort-check" />
      </gk-button>
      <div class="sort-sep" aria-hidden="true" />
      <gk-button
        v-for="direction in directions"
        :key="direction.value"
        type="button"
        class="sort-item"
        role="menuitemradio"
        :aria-checked="order === direction.value"
        @click="emit('update', 'order', direction.value)"
      >
        {{ direction.label }}
        <Icon v-if="order === direction.value" name="check" :size="14" class="sort-check" />
      </gk-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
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
]

const root = ref<HTMLElement | null>(null)
const menuOpen = ref(false)

const currentLabel = computed(() => {
  const field = fields.find((item) => item.value === props.sort)
  return field ? field.label : '添加日期'
})

function onDocumentMouseDown(event: MouseEvent) {
  if (!menuOpen.value) return
  const target = event.target as Node | null
  if (target && root.value && !root.value.contains(target)) menuOpen.value = false
}

function onDocumentKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') menuOpen.value = false
}

onMounted(() => {
  document.addEventListener('mousedown', onDocumentMouseDown)
  document.addEventListener('keydown', onDocumentKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onDocumentMouseDown)
  document.removeEventListener('keydown', onDocumentKeydown)
})
</script>

<style scoped lang="scss">
.sort-wrap {
  position: relative;
}

.sort-menu {
  position: absolute;
  z-index: 30;
  top: calc(100% + 8px);
  left: 0;
  display: flex;
  width: 200px;
  flex-direction: column;
  gap: 2px;
  padding: 6px;
  border: 1px solid var(--line-strong);
  border-radius: 12px;
  background: var(--float, var(--panel));
  box-shadow: 0 18px 40px rgba(0, 0, 0, 0.45);
  animation: sort-menu-in 0.14s ease-out;
}

@keyframes sort-menu-in {
  from {
    opacity: 0;
    translate: 0 -4px;
  }

  to {
    opacity: 1;
    translate: 0 0;
  }
}

.sort-item {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 9px;
  padding: 9px 10px;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: var(--text);
  font-size: var(--text-sm);
  text-align: left;
  cursor: pointer;
  transition:
    background-color 0.15s,
    color 0.15s;

  &:hover {
    background: var(--control);
  }
}

.sort-check {
  margin-left: auto;
  color: var(--accent);
}

.sort-sep {
  height: 1px;
  margin: 4px 0;
  background: var(--line);
}
</style>

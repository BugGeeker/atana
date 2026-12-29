<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

export interface GkDropdownItem {
  label?: string
  value?: unknown
  description?: string
  hint?: string | number
  disabled?: boolean
  danger?: boolean
  divider?: boolean
}

const props = withDefaults(
  defineProps<{
    items?: GkDropdownItem[]
    placement?: 'left' | 'right'
    open?: boolean
  }>(),
  {
    items: () => [],
    placement: 'left',
    open: false,
  },
)

const emit = defineEmits<{
  select: [item: GkDropdownItem]
  'update:open': [value: boolean]
}>()

const root = ref<HTMLElement | null>(null)
const menu = ref<HTMLElement | null>(null)
const open = ref(props.open)
const direction = ref<'down' | 'up'>('down')
const menuMaxHeight = ref('')

watch(
  () => props.open,
  (value) => {
    open.value = value
    if (value) void updateDirection()
  },
)

function setOpen(value: boolean) {
  open.value = value
  emit('update:open', value)
}

async function updateDirection() {
  if (!open.value) return
  await nextTick()
  if (!root.value || !menu.value) return
  const triggerRect = root.value.getBoundingClientRect()
  const menuHeight = menu.value.scrollHeight
  const margin = 12
  const gap = 10
  const bottomSpace = window.innerHeight - triggerRect.bottom - margin
  const topSpace = triggerRect.top - margin
  const shouldOpenUp = bottomSpace < menuHeight + gap && topSpace > bottomSpace
  direction.value = shouldOpenUp ? 'up' : 'down'
  const availableHeight = shouldOpenUp ? topSpace - gap : bottomSpace - gap
  menuMaxHeight.value = menuHeight > availableHeight ? `${Math.max(1, availableHeight)}px` : ''
}

function toggle() {
  setOpen(!open.value)
  if (open.value) void updateDirection()
}

function choose(item: GkDropdownItem) {
  if (item.disabled || item.divider) return
  emit('select', item)
  setOpen(false)
}

function outside(event: MouseEvent) {
  if (root.value && !root.value.contains(event.target as Node)) setOpen(false)
}

function escape(event: KeyboardEvent) {
  if (event.key === 'Escape' && open.value) setOpen(false)
}


onMounted(() => {
  document.addEventListener('mousedown', outside)
  document.addEventListener('keydown', escape)
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', outside)
  document.removeEventListener('keydown', escape)
})
</script>

<template>
  <div ref="root" class="gk-dropdown">
    <div @click.stop="toggle">
      <slot name="trigger">
        <button class="gk-trigger" type="button" :aria-expanded="open" aria-haspopup="menu">
          菜单
        </button>
      </slot>
    </div>
    <div
      v-if="open"
      ref="menu"
      class="gk-menu"
      :class="[`is-${placement}`, `is-${direction}`]"
      :style="{ maxHeight: menuMaxHeight }"
      role="menu"
    >
      <slot name="header" />
      <template v-for="(item, index) in items" :key="index">
        <div v-if="item.divider" class="gk-divider" role="separator" />
        <button
          v-else
          type="button"
          class="gk-item"
          :class="{ 'is-danger': item.danger }"
          :disabled="item.disabled"
          role="menuitem"
          @click="choose(item)"
        >
          <slot name="item" :item="item">
            <span class="gk-item-main">
              <span class="gk-item-label">{{ item.label }}</span>
              <small v-if="item.description" class="gk-item-description">{{ item.description }}</small>
            </span>
            <span v-if="item.hint !== undefined" class="gk-item-hint">{{ item.hint }}</span>
          </slot>
        </button>
      </template>
      <slot />
    </div>
  </div>
</template>

<style scoped lang="scss">
.gk-dropdown {
  position: relative;
  display: inline-block;
}

.gk-trigger {
  min-height: 36px;
  padding: 0 14px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: var(--panel);
  color: var(--text);
  cursor: pointer;
}

.gk-menu {
  position: absolute;
  z-index: 30;
  top: calc(100% + 10px);
  min-width: 224px;
  padding: 8px;
  border: 1px solid var(--line-strong);
  border-radius: 14px;
  background: var(--float, var(--panel));
  box-shadow: 0 18px 40px rgb(0 0 0 / 45%);
  animation: gk-dropdown-in 0.14s ease-out;
}

.is-left { left: 0; }
.is-right { right: 0; }
.is-up { top: auto; bottom: calc(100% + 10px); }

.gk-menu {
  overflow-y: auto;
}

.gk-item {
  display: flex;
  width: 100%;
  min-height: 38px;
  align-items: center;
  gap: 9px;
  padding: 8px 10px;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: var(--text);
  font-size: var(--text-sm);
  text-align: left;
  cursor: pointer;
  transition: background-color 0.15s, color 0.15s;

  &:hover:not(:disabled) { background: var(--control); }
  &:disabled { opacity: 0.45; cursor: not-allowed; }
  &.is-danger:hover:not(:disabled) { background: var(--danger-soft); color: var(--danger); }
}

.gk-item-main {
  display: flex;
  min-width: 0;
  flex: 1;
  flex-direction: column;
  gap: 1px;
}

.gk-item-label { line-height: 1.4; }
.gk-item-description { color: var(--muted); font-size: var(--text-2xs); line-height: 1.4; }
.gk-item-hint {
  min-width: 18px;
  margin-left: auto;
  padding: 0 5px;
  border-radius: 999px;
  background: var(--accent);
  color: var(--on-accent);
  font-size: var(--text-2xs);
  font-variant-numeric: tabular-nums;
  line-height: 18px;
  text-align: center;
}

.gk-divider {
  height: 1px;
  margin: 6px 2px;
  background: var(--line-strong);
}

@keyframes gk-dropdown-in {
  from { opacity: 0; translate: 0 -4px; }
  to { opacity: 1; translate: 0 0; }
}
</style>

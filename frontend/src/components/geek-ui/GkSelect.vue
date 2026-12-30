<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useSlots, watch } from 'vue'
import { isVNode } from 'vue'
import type { VNode } from 'vue'
import { IconCheck, IconChevronDown, IconX } from '@tabler/icons-vue'
import GkSelectOptionComponent from './GkSelectOption.vue'
import GkTag from './GkTag.vue'

export type GkSelectValue = string | number

export interface GkSelectItem {
  label: string
  value: GkSelectValue
  disabled?: boolean
  description?: string
  hint?: string | number
}

export interface GkSelectGroup {
  label: string
  options: GkSelectItem[]
  disabled?: boolean
}

export type GkSelectEntry = GkSelectItem | GkSelectGroup

type GkSelectModel = GkSelectValue | GkSelectValue[]

defineOptions({ inheritAttrs: false })

const props = withDefaults(
  defineProps<{
    modelValue?: GkSelectModel
    modelModifiers?: Record<string, boolean>
    options?: GkSelectEntry[]
    multiple?: boolean
    disabled?: boolean
    required?: boolean
    placeholder?: string
    placement?: 'left' | 'right'
    menuWidth?: 'trigger' | 'content' | string | number
  }>(),
  {
    options: undefined,
    multiple: false,
    disabled: false,
    required: false,
    placeholder: '请选择',
    placement: 'left',
    menuWidth: 'trigger',
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: GkSelectModel]
  change: [value: GkSelectModel]
}>()

const slots = useSlots()
const root = ref<HTMLElement | null>(null)
const menu = ref<HTMLElement | null>(null)
const portalTarget = ref<HTMLElement>()
const open = ref(false)
const direction = ref<'down' | 'up'>('down')
const menuMaxHeight = ref('')
const menuStyle = ref<Record<string, string>>({})

function resolveMenuWidth(triggerWidth: number) {
  if (props.menuWidth === 'trigger') return `${triggerWidth}px`
  if (props.menuWidth === 'content') return 'max-content'
  return typeof props.menuWidth === 'number' ? `${props.menuWidth}px` : props.menuWidth
}

function nodeText(node: unknown): string {
  if (typeof node === 'string' || typeof node === 'number') return String(node)
  if (!isVNode(node)) return ''
  if (typeof node.children === 'string' || typeof node.children === 'number') {
    return String(node.children)
  }
  if (Array.isArray(node.children)) return node.children.map(nodeText).join('')
  if (node.children && typeof node.children === 'object' && 'default' in node.children) {
    const slot = node.children.default
    return typeof slot === 'function' ? (slot() as unknown[]).map(nodeText).join('') : ''
  }
  return ''
}

function isDisabled(props: Record<string, unknown>) {
  return props.disabled !== undefined && props.disabled !== false
}

function isSelectOptionNode(node: VNode) {
  if (node.type === GkSelectOptionComponent) return true
  if (typeof node.type !== 'object' || node.type === null) return false
  const component = node.type as { __name?: string; name?: string }
  return component.__name === 'GkSelectOption' || component.name === 'GkSelectOption'
}

function readSlotOptions(nodes: VNode[] = []): GkSelectEntry[] {
  const entries: GkSelectEntry[] = []
  for (const node of nodes) {
    if (!isSelectOptionNode(node)) {
      if (Array.isArray(node.children)) {
        entries.push(...readSlotOptions(node.children.filter(isVNode)))
      }
      continue
    }
    const nodeProps = (node.props || {}) as Record<string, unknown>
    const option: GkSelectItem = {
      label: String(nodeProps.label || nodeText(node)),
      value: (nodeProps.value ?? '') as GkSelectValue,
      disabled: isDisabled(nodeProps),
      description: nodeProps.description ? String(nodeProps.description) : undefined,
      hint: nodeProps.hint as string | number | undefined,
    }
    const group = String(nodeProps.group || '')
    if (!group) {
      entries.push(option)
      continue
    }
    const last = entries.at(-1)
    if (last && 'options' in last && last.label === group) {
      last.options.push(option)
    } else {
      entries.push({
        label: group,
        options: [option],
        disabled: isDisabled({ disabled: nodeProps.groupDisabled }),
      })
    }
  }
  return entries
}

const entries = computed(() => props.options ?? readSlotOptions(slots.default?.()))
const flatOptions = computed(() =>
  entries.value.flatMap((entry) => ('options' in entry ? entry.options : [entry])),
)
const selectedValues = computed<GkSelectValue[]>(() => {
  if (props.multiple) return Array.isArray(props.modelValue) ? props.modelValue : []
  return props.modelValue === undefined || Array.isArray(props.modelValue) ? [] : [props.modelValue]
})
const selectedOptions = computed(() =>
  selectedValues.value
    .map((value) => flatOptions.value.find((option) => option.value === value))
    .filter((option): option is GkSelectItem => Boolean(option)),
)
const singleLabel = computed(
  () =>
    selectedOptions.value[0]?.label ||
    (props.modelValue === '' ? '' : String(props.modelValue ?? '')),
)

watch(
  () => props.disabled,
  (disabled) => {
    if (disabled) setOpen(false)
  },
)

function emitValue(value: GkSelectModel) {
  emit('update:modelValue', value)
  emit('change', value)
}

function normalize(value: GkSelectValue): GkSelectValue {
  return props.modelModifiers?.number && typeof value === 'string' ? Number(value) : value
}

function isSelected(value: GkSelectValue) {
  return selectedValues.value.some((selected) => selected === value)
}

function toggleOption(option: GkSelectItem, groupDisabled = false) {
  if (props.disabled || option.disabled || groupDisabled) return
  if (props.multiple) {
    const next = isSelected(option.value)
      ? selectedValues.value.filter((value) => value !== option.value)
      : [...selectedValues.value, normalize(option.value)]
    emitValue(next)
    return
  }
  emitValue(normalize(option.value))
  setOpen(false)
}

function removeOption(value: GkSelectValue, event: MouseEvent) {
  event.stopPropagation()
  if (props.disabled) return
  emitValue(selectedValues.value.filter((selected) => selected !== value))
}

async function updateDirection() {
  if (!open.value) return
  await nextTick()
  if (!open.value || !root.value || !menu.value) return

  const triggerRect = root.value.getBoundingClientRect()
  const margin = 12
  const gap = 10
  const width = resolveMenuWidth(triggerRect.width)
  const maxWidth = `${Math.max(1, window.innerWidth - margin * 2)}px`
  menuStyle.value = {
    position: 'fixed',
    top: `${triggerRect.bottom + gap}px`,
    left: `${triggerRect.left}px`,
    width,
    minWidth: props.menuWidth === 'content' ? `${Math.max(224, triggerRect.width)}px` : '0',
    maxWidth,
    zIndex: '2000',
  }

  await nextTick()
  if (!open.value || !menu.value) return
  const menuHeight = menu.value.scrollHeight
  const menuWidth = menu.value.getBoundingClientRect().width
  const bottomSpace = window.innerHeight - triggerRect.bottom - margin
  const topSpace = triggerRect.top - margin
  const shouldOpenUp = bottomSpace < menuHeight + gap && topSpace > bottomSpace
  direction.value = shouldOpenUp ? 'up' : 'down'
  const availableHeight = Math.max(1, (shouldOpenUp ? topSpace : bottomSpace) - gap)
  const left = props.placement === 'right' ? triggerRect.right - menuWidth : triggerRect.left
  const clampedLeft = Math.max(margin, Math.min(left, window.innerWidth - margin - menuWidth))
  menuMaxHeight.value = menuHeight > availableHeight ? `${availableHeight}px` : ''
  menuStyle.value = {
    ...menuStyle.value,
    top: shouldOpenUp ? 'auto' : `${triggerRect.bottom + gap}px`,
    bottom: shouldOpenUp ? `${window.innerHeight - triggerRect.top + gap}px` : 'auto',
    left: `${clampedLeft}px`,
    maxHeight: menuMaxHeight.value,
  }
}

function setOpen(value: boolean) {
  if (props.disabled && value) return
  if (value) {
    portalTarget.value = root.value?.closest('dialog') ?? document.body
  }
  open.value = value
  if (value) void updateDirection()
}

function toggle() {
  setOpen(!open.value)
}

function onOutside(event: MouseEvent) {
  const target = event.target as Node
  if (root.value?.contains(target) || menu.value?.contains(target)) return
  setOpen(false)
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && open.value) {
    setOpen(false)
    return
  }
  if ((event.key === 'Enter' || event.key === ' ') && !open.value && !props.disabled) {
    event.preventDefault()
    setOpen(true)
  }
  if (event.key === 'ArrowDown' && !open.value && !props.disabled) {
    event.preventDefault()
    setOpen(true)
  }
}

onMounted(() => {
  document.addEventListener('mousedown', onOutside)
  document.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onOutside)
  document.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <div
    ref="root"
    class="gk-select"
    :class="{ 'is-open': open, 'is-disabled': disabled, 'is-multiple': multiple }"
    v-bind="$attrs"
  >
    <button
      v-if="!multiple"
      type="button"
      class="gk-select-trigger"
      :disabled="disabled"
      :aria-expanded="open"
      aria-haspopup="listbox"
      :aria-required="required || undefined"
      @click="toggle"
    >
      <span :class="{ 'is-placeholder': !singleLabel }">{{ singleLabel || placeholder }}</span>
      <IconChevronDown class="gk-select-chevron" :size="16" :stroke-width="2" aria-hidden="true" />
    </button>

    <div
      v-else
      class="gk-select-trigger gk-select-multiple-trigger"
      :class="{ 'is-placeholder': !selectedOptions.length }"
      role="combobox"
      tabindex="0"
      :aria-expanded="open"
      aria-haspopup="listbox"
      :aria-disabled="disabled"
      :aria-required="required || undefined"
      @click="toggle"
      @keydown.enter.prevent="toggle"
      @keydown.space.prevent="toggle"
    >
      <div v-if="selectedOptions.length" class="gk-select-tags">
        <GkTag
          v-for="option in selectedOptions"
          :key="option.value"
          class="gk-select-tag"
          :title="option.label"
        >
          <span class="gk-select-tag-label">{{ option.label }}</span>
          <button
            type="button"
            class="gk-select-tag-remove"
            :aria-label="`取消选择：${option.label}`"
            :disabled="disabled"
            @click="removeOption(option.value, $event)"
          >
            <IconX :size="12" :stroke-width="2.5" aria-hidden="true" />
          </button>
        </GkTag>
      </div>
      <span v-else>{{ placeholder }}</span>
      <IconChevronDown class="gk-select-chevron" :size="16" :stroke-width="2" aria-hidden="true" />
    </div>

    <input
      v-if="required"
      type="text"
      class="gk-select-validation"
      :value="multiple ? (selectedValues.length ? 'selected' : '') : singleLabel ? 'selected' : ''"
      :required="required"
      :disabled="disabled"
      tabindex="-1"
      aria-hidden="true"
    />

    <Teleport v-if="open" :to="portalTarget || 'body'">
      <div
        ref="menu"
        class="gk-select-menu"
        :class="[`is-${placement}`, `is-${direction}`]"
        :style="menuStyle"
        role="listbox"
        :aria-multiselectable="multiple || undefined"
      >
        <template
          v-for="(entry, index) in entries"
          :key="'options' in entry ? `group-${index}` : entry.value"
        >
          <template v-if="'options' in entry">
            <div v-if="entry.label" class="gk-select-group-label" role="presentation">
              {{ entry.label }}
            </div>
            <button
              v-for="option in entry.options"
              :key="option.value"
              type="button"
              class="gk-select-option"
              :class="{ 'is-selected': isSelected(option.value) }"
              :disabled="disabled || entry.disabled || option.disabled"
              role="option"
              :aria-selected="isSelected(option.value)"
              @click="toggleOption(option, entry.disabled)"
            >
              <span class="gk-select-option-main">
                <span class="gk-select-option-label">{{ option.label }}</span>
                <small v-if="option.description" class="gk-select-option-description">{{
                  option.description
                }}</small>
              </span>
              <span v-if="option.hint !== undefined" class="gk-select-option-hint">{{
                option.hint
              }}</span>
              <IconCheck
                v-if="isSelected(option.value)"
                class="gk-select-check"
                :size="15"
                :stroke-width="2.5"
                aria-hidden="true"
              />
            </button>
          </template>
          <button
            v-else
            type="button"
            class="gk-select-option"
            :class="{ 'is-selected': isSelected(entry.value) }"
            :disabled="disabled || entry.disabled"
            role="option"
            :aria-selected="isSelected(entry.value)"
            @click="toggleOption(entry)"
          >
            <span class="gk-select-option-main">
              <span class="gk-select-option-label">{{ entry.label }}</span>
              <small v-if="entry.description" class="gk-select-option-description">{{
                entry.description
              }}</small>
            </span>
            <span v-if="entry.hint !== undefined" class="gk-select-option-hint">{{
              entry.hint
            }}</span>
            <IconCheck
              v-if="isSelected(entry.value)"
              class="gk-select-check"
              :size="15"
              :stroke-width="2.5"
              aria-hidden="true"
            />
          </button>
        </template>
        <div v-if="!flatOptions.length" class="gk-select-empty">暂无选项</div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped lang="scss">
.gk-select {
  position: relative;
  display: inline-block;
  width: 100%;
  min-width: 0;
  color: var(--text);
}

.gk-select-trigger {
  display: flex;
  width: 100%;
  min-height: 38px;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 6px 12px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--panel);
  color: var(--text);
  font: inherit;
  font-size: var(--text-sm);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s;

  &:hover,
  &[aria-expanded='true'] {
    border-color: var(--line-strong);
  }
  &:focus-visible {
    border-color: var(--accent);
    outline: 2px solid var(--accent-soft);
    outline-offset: 1px;
  }
  &:disabled {
    opacity: 0.55;
    cursor: not-allowed;
  }
}

.gk-select-trigger .is-placeholder {
  color: var(--muted);
}
.gk-select-chevron {
  flex: 0 0 auto;
  color: var(--muted);
  font-size: 18px;
  line-height: 1;
  transition: transform 0.18s ease;
}
.gk-select.is-open .gk-select-chevron {
  transform: rotate(180deg);
}
@media (prefers-reduced-motion: reduce) {
  .gk-select-chevron {
    transition: none;
  }
}
.gk-select-multiple-trigger {
  min-height: 38px;
  cursor: pointer;
}
.gk-select-multiple-trigger.is-placeholder > span:first-child {
  color: var(--muted);
}
.gk-select-multiple-trigger[aria-disabled='true'] {
  opacity: 0.55;
  cursor: not-allowed;
}
.gk-select-tags {
  display: flex;
  min-width: 0;
  flex: 1;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
}
.gk-select-tag {
  max-width: 100%;
  gap: 3px;
  padding-right: 4px;
  color: var(--text);
}
.gk-select-tag-label {
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
}
.gk-select-tag-remove {
  display: inline-grid;
  width: 16px;
  height: 16px;
  flex: 0 0 auto;
  place-items: center;
  padding: 0;
  border: 0;
  border-radius: 50%;
  background: transparent;
  color: inherit;
  font: inherit;
  line-height: 1;
  cursor: pointer;

  &:hover:not(:disabled) {
    background: rgb(0 0 0 / 12%);
  }
  &:disabled {
    cursor: not-allowed;
  }
}

.gk-select-menu {
  position: fixed;
  z-index: 2000;
  padding: 8px;
  overflow-y: auto;
  border: 1px solid var(--line-strong);
  border-radius: 14px;
  background: var(--float, var(--panel));
  box-shadow: 0 18px 40px rgb(0 0 0 / 45%);
  animation: gk-select-in 0.14s ease-out;
}
.gk-select-option {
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
  transition:
    background-color 0.15s,
    color 0.15s;

  &:hover:not(:disabled) {
    background: var(--control);
  }
  &:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
  &.is-selected {
    background: var(--accent-soft);
    color: var(--accent);
  }
}
.gk-select-option-main {
  display: flex;
  min-width: 0;
  flex: 1;
  flex-direction: column;
  gap: 1px;
}
.gk-select-option-label {
  line-height: 1.4;
}
.gk-select-option-description {
  color: var(--muted);
  font-size: var(--text-2xs);
  line-height: 1.4;
}
.gk-select-option-hint {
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
.gk-select-check {
  color: var(--accent);
  font-weight: 700;
}
.gk-select-group-label {
  padding: 8px 10px 4px;
  color: var(--muted);
  font-size: var(--text-2xs);
  font-weight: 700;
}
.gk-select-empty {
  padding: 12px 10px;
  color: var(--muted);
  font-size: var(--text-sm);
  text-align: center;
}
.gk-select-validation {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  overflow: hidden;
  border: 0;
  opacity: 0;
  pointer-events: none;
}

@keyframes gk-select-in {
  from {
    opacity: 0;
    translate: 0 -4px;
  }
  to {
    opacity: 1;
    translate: 0 0;
  }
}
</style>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    modelValue?: boolean
    disabled?: boolean
    ariaLabel?: string
  }>(),
  {
    modelValue: false,
    disabled: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  change: [value: boolean]
}>()

const checked = computed(() => props.modelValue)

function toggle() {
  if (props.disabled) return
  const value = !checked.value
  emit('update:modelValue', value)
  emit('change', value)
}
</script>

<template>
  <button
    type="button"
    class="gk-switch"
    :class="{ 'is-on': checked }"
    role="switch"
    :aria-checked="checked"
    :aria-label="ariaLabel"
    :disabled="disabled"
    @click="toggle"
  >
    <span class="gk-switch-thumb" aria-hidden="true" />
  </button>
</template>

<style scoped lang="scss">
.gk-switch {
  position: relative;
  display: inline-flex;
  width: 38px;
  height: 22px;
  flex: 0 0 auto;
  align-items: center;
  padding: 2px;
  border: 0;
  border-radius: 999px;
  background: var(--line-strong);
  cursor: pointer;
  transition: background-color 0.16s;

  &:hover:not(:disabled) {
    background: var(--line-strong);
  }

  &:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  &.is-on {
    background: var(--accent);
  }
}

.gk-switch-thumb {
  display: block;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: #fff;
  transition: transform 0.16s;

  .is-on & {
    transform: translateX(16px);
  }
}
</style>

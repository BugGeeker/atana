<script setup lang="ts">
import { computed, ref } from 'vue'
const props = defineProps<{
  modelValue?: string | number
  modelModifiers?: Record<string, boolean>
}>()
const emit = defineEmits<{ 'update:modelValue': [value: string | number] }>()
const input = ref<HTMLInputElement | null>(null)
const value = computed({
  get: () => props.modelValue ?? '',
  set: (next: string) => {
    emit('update:modelValue', props.modelModifiers?.number ? Number(next) : next)
  },
})

function focus(options?: FocusOptions) {
  input.value?.focus(options)
}

function select() {
  input.value?.select()
}

defineExpose({ focus, select })
</script>
<template><input ref="input" v-model="value" class="gk-input" v-bind="$attrs" /></template>
<style scoped lang="scss">
.gk-input {
  width: 100%;
  min-height: 38px;
  padding: 0 12px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--bg);
  color: var(--text);
  font-size: var(--text-sm);
  outline: none;
  transition: border-color 0.15s;
}
.gk-input:focus {
  border-color: var(--accent);
}
.gk-input:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}
</style>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  modelValue?: string | number
  modelModifiers?: Record<string, boolean>
}>()
const emit = defineEmits<{ 'update:modelValue': [value: string | number] }>()
const value = computed({
  get: () => props.modelValue ?? '',
  set: (next: string) => {
    emit('update:modelValue', props.modelModifiers?.number ? Number(next) : next)
  },
})
</script>
<template><select v-model="value" class="gk-select" v-bind="$attrs"><slot /></select></template>
<style scoped lang="scss">
.gk-select { width:100%; min-height:38px; padding:0 12px; border:1px solid var(--line); border-radius:12px; background:var(--bg); color:var(--text); font-size:var(--text-sm); cursor:pointer; outline:none; }
.gk-select:focus { border-color:var(--accent); }
.gk-select:disabled { opacity:.55; cursor:not-allowed; }
</style>
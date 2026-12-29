<script setup lang="ts">
import { provide, computed } from 'vue'
const props = withDefaults(defineProps<{ modelValue?: unknown[]; options?: unknown[] }>(), { modelValue: () => [] })
const emit = defineEmits<{ 'update:modelValue': [value: unknown[]]; change: [value: unknown[]] }>()
const selected = computed(() => props.modelValue || [])
function has(value: unknown) { return selected.value.some(item => Object.is(item, value)) }
function toggle(value: unknown) { const next = has(value) ? selected.value.filter(item => !Object.is(item, value)) : [...selected.value, value]; emit('update:modelValue', next); emit('change', next) }
provide('gk-checkbox-group', { has, toggle })
</script>
<template><div class="gk-checkbox-group"><slot /></div></template>
<style scoped lang="scss">.gk-checkbox-group { display:flex; flex-wrap:wrap; gap:12px; }</style>
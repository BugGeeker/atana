<script setup lang="ts">
import { provide } from 'vue'
const props = defineProps<{ modelValue?: unknown }>()
const emit = defineEmits<{ 'update:modelValue': [value: unknown]; change: [value: unknown] }>()
function select(value: unknown) { emit('update:modelValue', value); emit('change', value) }
provide('gk-radio-group', { current: () => props.modelValue, select })
</script>
<template><div class="gk-radio-group"><slot /></div></template>
<style scoped lang="scss">.gk-radio-group { display:flex; flex-wrap:wrap; gap:12px; }</style>
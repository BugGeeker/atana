<script setup lang="ts">
import { computed, inject } from 'vue'
const props = defineProps<{ modelValue?: unknown; value?: unknown; label?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: unknown]; change: [value: unknown] }>()
const group = inject<{ select: (value: unknown) => void; current: () => unknown } | null>('gk-radio-group', null)
const checked = computed(() => group && props.value !== undefined ? Object.is(group.current(), props.value) : Object.is(props.modelValue, props.value))
function update() { if (group && props.value !== undefined) group.select(props.value); else { emit('update:modelValue', props.value); emit('change', props.value) } }
</script>
<template><label class="gk-radio"><input type="radio" :checked="checked" @change="update" v-bind="$attrs" /><span class="gk-dot" /><span v-if="label || $slots.default"><slot>{{ label }}</slot></span></label></template>
<style scoped lang="scss">
.gk-radio { display:inline-flex; align-items:center; gap:8px; color:var(--text); cursor:pointer; }
.gk-radio input { position:absolute; opacity:0; pointer-events:none; }
.gk-dot { width:17px; height:17px; border:1px solid var(--line-strong); border-radius:50%; background:var(--bg); }
.gk-radio input:checked + .gk-dot { border:5px solid var(--accent); }
.gk-radio input:focus-visible + .gk-dot { outline:2px solid var(--accent); outline-offset:2px; }
</style>
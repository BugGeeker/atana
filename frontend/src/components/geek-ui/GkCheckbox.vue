<script setup lang="ts">
import { computed, inject } from 'vue'
const props = defineProps<{ modelValue?: boolean; value?: unknown; label?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: boolean]; change: [value: boolean] }>()
const group = inject<{ toggle: (value: unknown) => void; has: (value: unknown) => boolean } | null>('gk-checkbox-group', null)
const checked = computed(() => group && props.value !== undefined ? group.has(props.value) : !!props.modelValue)
function update(event: Event) { const next = (event.target as HTMLInputElement).checked; if (group && props.value !== undefined) group.toggle(props.value); else { emit('update:modelValue', next); emit('change', next) } }
</script>
<template><label class="gk-check"><input type="checkbox" :checked="checked" @change="update" v-bind="$attrs" /><span class="gk-box" /><span v-if="label || $slots.default"><slot>{{ label }}</slot></span></label></template>
<style scoped lang="scss">
.gk-check { display:inline-flex; align-items:center; gap:8px; color:var(--text); cursor:pointer; }
.gk-check input { position:absolute; opacity:0; pointer-events:none; }
.gk-box { width:17px; height:17px; border:1px solid var(--line-strong); border-radius:5px; background:var(--bg); transition:.15s; }
.gk-check input:checked + .gk-box { border-color:var(--accent); background:var(--accent); box-shadow:inset 0 0 0 4px var(--accent); }
.gk-check input:focus-visible + .gk-box { outline:2px solid var(--accent); outline-offset:2px; }
</style>
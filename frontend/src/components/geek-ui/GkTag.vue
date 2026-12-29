<script setup lang="ts">withDefaults(defineProps<{ variant?: 'default' | 'accent' | 'blue' | 'success' | 'warn' | 'danger' }>(), { variant: 'default' })</script>
<template><span class="gk-tag" :class="`is-${variant}`"><slot /></span></template>
<style scoped lang="scss">
.gk-tag { display:inline-flex; min-height:22px; align-items:center; padding:0 8px; border-radius:6px; background:var(--chip); color:var(--muted); font-size:var(--text-xs); font-weight:600; white-space:nowrap; }
.is-accent { background:var(--accent-soft); color:var(--accent); }.is-blue { background:var(--blue-soft); color:var(--blue); }.is-success { background:var(--success-soft); color:var(--success); }.is-warn { background:var(--warn-soft); color:var(--warn); }.is-danger { background:var(--danger-soft); color:var(--danger); }
</style>
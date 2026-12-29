<script setup lang="ts">withDefaults(defineProps<{ variant?: 'default' | 'accent' | 'blue' | 'success' | 'warn' | 'danger' }>(), { variant: 'default' })</script>
<template><span class="gk-badge" :class="`is-${variant}`"><slot /></span></template>
<style scoped lang="scss">
.gk-badge { display:inline-flex; min-width:20px; min-height:20px; align-items:center; justify-content:center; padding:0 7px; border-radius:999px; background:var(--chip); color:var(--muted); font-size:var(--text-xs); font-weight:600; white-space:nowrap; }
.is-accent { background:var(--accent-soft); color:var(--accent); }.is-blue { background:var(--blue-soft); color:var(--blue); }.is-success { background:var(--success-soft); color:var(--success); }.is-warn { background:var(--warn-soft); color:var(--warn); }.is-danger { background:var(--danger-soft); color:var(--danger); }
</style>
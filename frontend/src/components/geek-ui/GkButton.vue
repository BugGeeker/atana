<script setup lang="ts">
import type { ButtonHTMLAttributes } from 'vue'

const props = withDefaults(
  defineProps<{
    variant?: 'default' | 'primary' | 'accent' | 'danger' | 'ghost'
    size?: 'small' | 'medium' | 'large'
    shape?: 'default' | 'circle' | 'round'
    type?: ButtonHTMLAttributes['type']
    loading?: boolean
  }>(),
  {
    variant: 'default',
    size: 'medium',
    shape: 'default',
    type: 'button',
    loading: false,
  },
)
</script>

<template>
  <button
    class="gk-button"
    :class="[`is-${variant}`, `is-${size}`, `is-${shape}`, { 'is-loading': loading }]"
    :type="type"
    :disabled="props.loading || $attrs.disabled !== undefined"
    :aria-busy="loading || undefined"
    v-bind="$attrs"
  >
    <span v-if="loading" class="gk-button-spinner" aria-hidden="true" />
    <span v-else-if="$slots.icon" class="gk-button-icon"><slot name="icon" /></span>
    <slot />
  </button>
</template>

<style scoped lang="scss">
.gk-button { display:inline-flex; min-height:36px; align-items:center; justify-content:center; gap:7px; padding:0 15px; border:1px solid var(--line); border-radius:8px; background:var(--panel); color:var(--text); font-size:var(--text-sm); white-space:nowrap; cursor:pointer; transition:.15s; }
.gk-button:hover:not(:disabled) { border-color:var(--line-strong); background:var(--control); }
.gk-button:active:not(:disabled) { transform:scale(.96); }
.gk-button:disabled { opacity:.5; cursor:not-allowed; }
.is-primary { border-color:var(--primary); background:var(--primary); color:#fff; font-weight:600; }
.is-primary:hover:not(:disabled) { border-color:var(--primary-hover); background:var(--primary-hover); }
.is-accent { border-color:var(--accent); background:var(--accent-soft); color:var(--accent); font-weight:600; }
.is-danger { border-color:rgb(255 123 123 / 40%); background:var(--danger-soft); color:var(--danger); }
.is-ghost { border-color:transparent; background:transparent; color:var(--muted); }
.is-small { min-height:30px; padding:0 11px; font-size:var(--text-xs); }
.is-large { min-height:52px; padding:0 20px; font-size:var(--text-base); }
.is-round { border-radius:999px; }
.is-circle { width:36px; height:36px; padding:0; border-radius:50%; }
.is-circle.is-small { width:30px; height:30px; }
.is-circle.is-large { width:52px; height:52px; }
.gk-button-icon { display:inline-flex; align-items:center; }
.gk-button-spinner { width:1em; height:1em; border:2px solid currentColor; border-right-color:transparent; border-radius:50%; animation:gk-button-spin .7s linear infinite; }
@keyframes gk-button-spin { to { transform:rotate(360deg); } }
</style>
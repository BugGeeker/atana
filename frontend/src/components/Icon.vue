<template>
  <svg
    class="icon"
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    :fill="filled ? 'currentColor' : 'none'"
    stroke="currentColor"
    :stroke-width="strokeWidth"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <use :href="`#i-${name}`" />
  </svg>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    name: string
    size?: number
    filled?: boolean
    strokeWidth?: number
  }>(),
  {
    size: 16,
    filled: false,
    strokeWidth: 2,
  },
)
</script>

<style scoped lang="scss">
.icon {
  display: block;
  flex: 0 0 auto;
}
</style>

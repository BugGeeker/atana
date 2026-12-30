<script setup lang="ts">
import type { GkSelectValue } from './GkSelect.vue'

defineProps<{
  value: GkSelectValue
  label?: string
  disabled?: boolean
  description?: string
  hint?: string | number
  group?: string
  groupDisabled?: boolean
}>()
</script>

<template>
  <slot />
</template>

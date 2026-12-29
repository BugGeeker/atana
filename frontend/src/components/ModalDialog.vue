<template>
  <GkDialog
    :open="open"
    :title="title"
    :size="dialogClass === 'wide' ? 'large' : dialogClass === 'small' ? 'small' : 'medium'"
    class="replica-modal"
    :class="dialogClass"
    @close="emit('close')"
  >
    <slot />
    <template v-if="$slots.footer" #footer><slot name="footer" /></template>
  </GkDialog>
</template>

<script setup lang="ts">
import GkDialog from './geek-ui/GkDialog.vue'

const props = defineProps<{ 
  open: boolean
  title: string
  dialogClass?: string
}>()

const emit = defineEmits<{
  close: []
}>()


</script>

<style scoped lang="scss">
.replica-modal.gk-dialog { width:min(980px, calc(100vw - 32px)); max-height:min(86dvh, 860px); border-radius:18px; background:var(--panel); box-shadow:0 28px 90px rgba(0,0,0,.7); }
.replica-modal.gk-dialog.small { width:min(460px, calc(100vw - 32px)); }
.replica-modal.gk-dialog :deep(.gk-body) { max-height:calc(86dvh - 126px); overflow:auto; overscroll-behavior:contain; }
.replica-modal.gk-dialog :deep(.gk-header) { min-height:62px; }
.replica-modal.gk-dialog :deep(.gk-footer) { min-height:64px; }
@media (width <= 760px) { .replica-modal.gk-dialog { width:calc(100vw - 20px); max-height:90dvh; border-radius:16px; } }
</style>

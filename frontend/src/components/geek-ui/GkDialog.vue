<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
const props = withDefaults(
  defineProps<{
    open?: boolean
    title?: string
    size?: 'small' | 'medium' | 'large' | 'xlarge'
  }>(),
  { size: 'medium' },
)
const emit = defineEmits<{ 'update:open': [value: boolean]; close: [] }>()
const dialog = ref<HTMLDialogElement>()
function show() {
  nextTick(() => {
    if (props.open && dialog.value && !dialog.value.open) dialog.value.showModal()
  })
}
function close() {
  if (dialog.value?.open) dialog.value.close()
  emit('update:open', false)
  emit('close')
}
watch(
  () => props.open,
  (value) => (value ? show() : dialog.value?.close()),
  { immediate: true },
)
function backdrop(event: MouseEvent) {
  if (event.target === dialog.value) close()
}
</script>
<template>
  <dialog
    ref="dialog"
    class="gk-dialog"
    :class="`is-${size}`"
    @click="backdrop"
    @cancel.prevent="close"
  >
    <header class="gk-header">
      <slot name="header"
        ><h2>{{ title }}</h2></slot
      ><button class="gk-close" type="button" aria-label="关闭" @click="close">×</button>
    </header>
    <section class="gk-body"><slot /></section>
    <footer v-if="$slots.footer" class="gk-footer"><slot name="footer" /></footer>
  </dialog>
</template>
<style scoped lang="scss">
.gk-dialog {
  width: calc(100% - 32px);
  max-width: 520px;
  max-height: calc(100dvh - 32px);
  margin: auto;
  padding: 0;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--panel);
  color: var(--text);
  box-shadow: 0 20px 60px rgb(0 0 0 / 45%);
  overflow: hidden;
}
.gk-dialog[open] {
  display: flex;
  flex-direction: column;
}
.gk-dialog.is-small {
  max-width: 360px;
}
.gk-dialog.is-large {
  max-width: 760px;
}
.gk-dialog.is-xlarge {
  max-width: 1040px;
}
.gk-dialog::backdrop {
  background: rgb(0 0 0 / 65%);
}
.gk-header {
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 18px 20px 14px;
  border-bottom: 1px solid var(--line);
}
.gk-header h2 {
  margin: 0;
  font-size: var(--text-lg);
}
.gk-close {
  border: 0;
  background: transparent;
  color: var(--muted);
  font-size: 22px;
  cursor: pointer;
}
.gk-body {
  flex: 1 1 auto;
  min-height: 0;
  overflow-y: auto;
  padding: 20px;
}
.gk-footer {
  flex: 0 0 auto;
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding: 14px 20px 18px;
  border-top: 1px solid var(--line);
}
</style>

<script setup lang="ts">
import GkDialog from './GkDialog.vue'
import GkButton from './GkButton.vue'
const props = withDefaults(defineProps<{ open?: boolean; title?: string; message?: string; danger?: boolean; confirmText?: string; cancelText?: string }>(), { title: '确认操作', confirmText: '确认', cancelText: '取消', danger: false })
const emit = defineEmits<{ 'update:open': [value: boolean]; confirm: []; cancel: [] }>()
function cancel() { emit('update:open', false); emit('cancel') }
function confirm() { emit('update:open', false); emit('confirm') }
</script>
<template><GkDialog :open="props.open" :title="props.title" size="small" @update:open="value => !value && cancel()" @close="cancel"><p class="gk-message">{{ props.message }}</p><template #footer><GkButton variant="ghost" @click="cancel">{{ props.cancelText }}</GkButton><GkButton :variant="props.danger ? 'danger' : 'primary'" @click="confirm">{{ props.confirmText }}</GkButton></template></GkDialog></template>
<style scoped lang="scss">.gk-message { margin:0; color:var(--muted); line-height:1.7; }</style>
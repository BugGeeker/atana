<template>
  <ModalDialog
    :open="ui.confirmState.open"
    :title="ui.confirmState.title"
    dialog-class="small"
    @close="ui.answerConfirm(false)"
  >
    <p class="confirm-text">{{ ui.confirmState.message }}</p>
    <template #footer>
      <button type="button" class="replica-btn" @click="ui.answerConfirm(false)">取消</button>
      <button
        type="button"
        class="replica-btn"
        :class="ui.confirmState.danger ? 'danger' : 'primary'"
        @click="ui.answerConfirm(true)"
      >
        {{ ui.confirmState.confirmText }}
      </button>
    </template>
  </ModalDialog>
</template>

<script setup lang="ts">
import ModalDialog from './ModalDialog.vue'
import { useUiStore } from '../stores/ui'

const ui = useUiStore()
</script>

<style scoped lang="scss">
.confirm-text {
  margin: 0;
  color: var(--text);
  font-size: var(--text-base);
  line-height: 1.7;
  overflow-wrap: anywhere;
}
</style>

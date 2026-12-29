<template>
  <GkConfirm
    :open="ui.confirmState.open"
    :title="ui.confirmState.title"
    :message="ui.confirmState.message"
    :danger="ui.confirmState.danger"
    :confirm-text="ui.confirmState.confirmText"
    @confirm="ui.answerConfirm(true)"
    @cancel="ui.answerConfirm(false)"
  />
</template>

<script setup lang="ts">
import GkConfirm from './geek-ui/GkConfirm.vue'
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

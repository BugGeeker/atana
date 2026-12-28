<template>
  <dialog
    ref="dialog"
    class="replica-modal"
    :class="dialogClass"
    :aria-label="title"
    @close="emit('close')"
    @click="onBackdrop"
  >
    <div v-if="open" class="replica-modal-card" @click.stop>
      <header class="replica-modal-head">
        <h2>{{ title }}</h2>
        <button type="button" aria-label="关闭" @click="close">
          <Icon name="close" :size="17" />
        </button>
      </header>
      <div class="replica-modal-body">
        <slot />
      </div>
      <footer v-if="$slots.footer" class="replica-modal-foot">
        <slot name="footer" />
      </footer>
    </div>
  </dialog>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import Icon from './Icon.vue'

const props = defineProps<{
  open: boolean
  title: string
  dialogClass?: string
}>()

const emit = defineEmits<{
  close: []
}>()

const dialog = ref<HTMLDialogElement | null>(null)

watch(
  () => props.open,
  async (open) => {
    await nextTick()
    const element = dialog.value
    if (!element) return
    if (open && !element.open) element.showModal()
    if (!open && element.open) element.close()
  },
  { immediate: true },
)

function close() {
  if (dialog.value?.open) dialog.value.close()
  emit('close')
}

function onBackdrop(event: MouseEvent) {
  if (event.target === dialog.value) close()
}

onBeforeUnmount(() => {
  if (dialog.value?.open) dialog.value.close()
})
</script>

<style scoped lang="scss">
@use '../styles/mixins' as *;

.replica-modal {
  width: min(720px, calc(100vw - 32px));
  max-height: min(86dvh, 860px);
  padding: 0;
  overflow: hidden;
  border: 1px solid var(--line-strong);
  border-radius: 18px;
  background: var(--panel);
  color: var(--text);
  box-shadow: 0 28px 90px rgba(0, 0, 0, 0.7);

  &::backdrop {
    background: rgba(0, 0, 0, 0.68);
    backdrop-filter: blur(7px);
  }

  &.wide {
    width: min(980px, calc(100vw - 32px));
  }

  &.small {
    width: min(460px, calc(100vw - 32px));
  }

  &.fullscreen-player {
    position: fixed;
    inset: 0;
    width: 100vw;
    height: 100dvh;
    max-height: none;
    margin: 0;
    border: 0;
    border-radius: 0;
    background: #000;
    box-shadow: none;

    &::backdrop {
      background: #000;
      backdrop-filter: none;
    }

    .replica-modal-card {
      width: 100%;
      height: 100%;
      max-height: none;
    }

    .replica-modal-head {
      flex: 0 0 52px;
      min-height: 52px;
      padding: 0 20px;
      border-bottom: 0;
      background: #000;

      h2 {
        font-size: var(--text-base);
        font-weight: 500;
      }
    }

    .replica-modal-head button {
      width: 32px;
      height: 32px;
      border: 0;
      background: transparent;
    }

    .replica-modal-body {
      display: flex;
      min-height: 0;
      flex: 1;
      padding: 0;
      overflow: hidden;
    }
  }
}

.replica-modal-card {
  display: flex;
  max-height: inherit;
  flex-direction: column;
}

.replica-modal-head {
  display: flex;
  min-height: 62px;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 0 18px 0 22px;
  border-bottom: 1px solid var(--line);

  h2 {
    margin: 0;
    font-size: var(--text-xl);
  }

  button {
    display: grid;
    width: 36px;
    height: 36px;
    place-items: center;
    border: 1px solid var(--line);
    border-radius: 50%;
    background: var(--panel);
    color: var(--muted);
    cursor: pointer;

    &:hover {
      border-color: var(--line-strong);
      color: var(--text);
    }
  }
}

.replica-modal-body {
  padding: 20px 22px;
  overflow: auto;
  overscroll-behavior: contain;
}

.replica-modal-foot {
  display: flex;
  min-height: 64px;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  padding: 12px 22px;
  border-top: 1px solid var(--line);
}

@include mobile {
  .replica-modal {
    width: calc(100vw - 20px);
    max-height: 90dvh;
    border-radius: 16px;
  }

  .replica-modal-head {
    min-height: 56px;
    padding: 0 12px 0 16px;
  }

  .replica-modal-body {
    padding: 16px;
  }

  .replica-modal-foot {
    padding: 10px 12px;
  }
}
</style>

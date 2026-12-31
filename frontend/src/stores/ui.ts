import { ref } from 'vue'
import { defineStore } from 'pinia'

interface ConfirmState {
  open: boolean
  title: string
  message: string
  confirmText: string
  danger: boolean
  resolve: ((value: boolean) => void) | null
}

export const useUiStore = defineStore('ui', () => {
  const toast = ref('')
  const sidebarOpen = ref(false)
  const headerBackVisible = ref(false)

  function setHeaderBackVisible(visible: boolean) {
    headerBackVisible.value = visible
  }
  const confirmState = ref<ConfirmState>({
    open: false,
    title: '',
    message: '',
    confirmText: '确认',
    danger: false,
    resolve: null,
  })
  let toastTimer: number | undefined

  function pushToast(message: string) {
    toast.value = message
    window.clearTimeout(toastTimer)
    toastTimer = window.setTimeout(() => {
      toast.value = ''
    }, 2800)
  }

  function confirm(
    message: string,
    options: { title?: string; confirmText?: string; danger?: boolean } = {},
  ) {
    return new Promise<boolean>((resolve) => {
      confirmState.value = {
        open: true,
        title: options.title ?? '确认操作',
        message,
        confirmText: options.confirmText ?? '确认',
        danger: options.danger ?? true,
        resolve,
      }
    })
  }

  function answerConfirm(value: boolean) {
    confirmState.value.resolve?.(value)
    confirmState.value.open = false
    confirmState.value.resolve = null
  }

  return {
    toast,
    sidebarOpen,
    headerBackVisible,
    setHeaderBackVisible,
    confirmState,
    pushToast,
    confirm,
    answerConfirm,
  }
})

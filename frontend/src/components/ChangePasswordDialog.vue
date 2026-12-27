<template>
  <ModalDialog :open="open" title="修改密码" dialog-class="small" @close="emit('close')">
    <form class="password-form" @submit.prevent="submit">
      <p class="dialog-note">请输入当前密码并设置至少 6 位的新密码。</p>
      <label class="field">
        <span>当前密码</span>
        <input
          v-model="oldPassword"
          class="input"
          type="password"
          autocomplete="current-password"
          placeholder="请输入当前密码"
          :disabled="saving"
        />
      </label>
      <label class="field">
        <span>新密码</span>
        <input
          v-model="newPassword"
          class="input"
          type="password"
          autocomplete="new-password"
          placeholder="至少 6 个字符"
          :disabled="saving"
        />
      </label>
      <label class="field">
        <span>确认新密码</span>
        <input
          v-model="confirmPassword"
          class="input"
          type="password"
          autocomplete="new-password"
          placeholder="再次输入新密码"
          :disabled="saving"
        />
      </label>
      <p v-if="error" class="dialog-note error">{{ error }}</p>
    </form>

    <template #footer>
      <button type="button" class="replica-btn" :disabled="saving" @click="emit('close')">取消</button>
      <button type="button" class="replica-btn primary" :disabled="saving" @click="submit">
        {{ saving ? '提交中…' : '确认修改' }}
      </button>
    </template>
  </ModalDialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import ModalDialog from './ModalDialog.vue'
import { authApi } from '../services/api'
import { useUiStore } from '../stores/ui'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  close: []
}>()

const ui = useUiStore()
const oldPassword = ref('')
const newPassword = ref('')
const confirmPassword = ref('')
const error = ref('')
const saving = ref(false)

watch(
  () => props.open,
  (open) => {
    if (!open) return
    oldPassword.value = ''
    newPassword.value = ''
    confirmPassword.value = ''
    error.value = ''
    saving.value = false
  },
)

async function submit() {
  if (saving.value) return
  error.value = ''
  if (!oldPassword.value) {
    error.value = '请输入当前密码'
    return
  }
  if (newPassword.value.length < 6) {
    error.value = '新密码至少 6 个字符'
    return
  }
  if (newPassword.value !== confirmPassword.value) {
    error.value = '两次输入的新密码不一致'
    return
  }
  if (newPassword.value === oldPassword.value) {
    error.value = '新密码不能与当前密码相同'
    return
  }
  saving.value = true
  try {
    await authApi.changePassword({
      old_password: oldPassword.value,
      new_password: newPassword.value,
    })
    ui.pushToast('密码修改成功')
    emit('close')
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    saving.value = false
  }
}
</script>

<style scoped lang="scss">
.password-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
</style>

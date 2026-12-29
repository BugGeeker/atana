<template>
  <div class="login-page">
    <div class="login-bg" aria-hidden="true" />
    <div class="login-card">
      <div class="brand">
        <span class="mark">ATANA</span>
        <span class="name">影片管理系统</span>
      </div>

      <div v-if="checking" class="checking">
        <span class="spinner" />
        <p>正在检查系统初始化状态…</p>
      </div>

      <template v-else>
        <h1>{{ heading }}</h1>
        <p class="lead">{{ lead }}</p>

        <form class="form" @submit.prevent="submit">
          <label v-if="mode !== 'login'" class="field">
            <span>显示名称</span>
            <gk-input
              v-model="displayName"
              class="input"
              :placeholder="mode === 'setup' ? '留空则使用“管理员”' : '展示给其他用户的名称'"
            />
          </label>
          <label class="field">
            <span>用户名</span>
            <gk-input
              v-model="username"
              class="input"
              autocomplete="username"
              placeholder="至少 3 个字符"
              required
            />
          </label>
          <label class="field">
            <span>密码</span>
            <gk-input
              v-model="password"
              class="input"
              type="password"
              :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
              :placeholder="mode === 'setup' ? '设置管理员密码，至少 6 个字符' : '至少 6 个字符'"
              required
            />
          </label>
          <label v-if="mode === 'setup'" class="field">
            <span>确认密码</span>
            <gk-input
              v-model="confirmPassword"
              class="input"
              type="password"
              autocomplete="new-password"
              placeholder="再次输入密码"
              required
            />
          </label>

          <p v-if="error" class="dialog-note error">{{ error }}</p>

          <gk-button class="replica-btn primary submit" type="submit" :disabled="busy">
            {{ busy ? '请稍候…' : submitLabel }}
          </gk-button>
        </form>

        <gk-button v-if="mode !== 'setup'" class="switch-mode" type="button" @click="toggleMode">
          {{ mode === 'login' ? '没有账号？注册新用户' : '已有账号？返回登录' }}
        </gk-button>
      </template>
    </div>
    <p class="foot">Atana · Go + Hertz + MySQL + Redis + MQ · Vue3 + TypeScript + Pinia</p>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { authApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'

type Mode = 'login' | 'register' | 'setup'

const auth = useAuthStore()
const ui = useUiStore()
const route = useRoute()
const router = useRouter()

const mode = ref<Mode>('login')
const username = ref('')
const password = ref('')
const confirmPassword = ref('')
const displayName = ref('')
const error = ref('')
const busy = ref(false)
const checking = ref(true)

const heading = computed(() => {
  if (mode.value === 'setup') return '初始化管理员账号'
  return mode.value === 'login' ? '欢迎回来' : '创建账号'
})

const lead = computed(() => {
  if (mode.value === 'setup') return '首次使用 Atana，请先创建管理员账号。'
  return mode.value === 'login'
    ? '登录后管理媒体库、影片元数据、字幕与翻译。'
    : '注册普通用户，媒体库权限由管理员分配。'
})

const submitLabel = computed(() => {
  if (mode.value === 'setup') return '创建管理员并登录'
  return mode.value === 'login' ? '登录' : '注册并登录'
})

function toggleMode() {
  mode.value = mode.value === 'login' ? 'register' : 'login'
  error.value = ''
  password.value = ''
  confirmPassword.value = ''
  if (mode.value === 'register') {
    username.value = ''
    displayName.value = ''
  }
}

onMounted(async () => {
  try {
    const status = await authApi.setupStatus()
    if (!status.initialized) {
      mode.value = 'setup'
      username.value = ''
      password.value = ''
    }
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    checking.value = false
  }
})

async function submit() {
  if (busy.value) return
  error.value = ''
  if (mode.value === 'setup' && password.value !== confirmPassword.value) {
    error.value = '两次输入的密码不一致'
    return
  }
  busy.value = true
  try {
    if (mode.value === 'setup') {
      const result = await authApi.setup({
        username: username.value.trim(),
        password: password.value,
        display_name: displayName.value.trim(),
      })
      auth.setSession(result.token, result.user)
      ui.pushToast('管理员账号已初始化')
    } else if (mode.value === 'login') {
      await auth.login(username.value.trim(), password.value)
      ui.pushToast('登录成功')
    } else {
      const result = await authApi.register({
        username: username.value.trim(),
        password: password.value,
        display_name: displayName.value.trim(),
      })
      auth.setSession(result.token, result.user)
      ui.pushToast('注册成功')
    }
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/dashboard'
    await router.push(redirect)
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    busy.value = false
  }
}
</script>

<style scoped lang="scss">
.login-page {
  position: relative;
  display: flex;
  min-height: 100vh;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 18px;
  padding: 32px 16px;
  overflow: hidden;
}

.login-bg {
  position: fixed;
  inset: 0;
  z-index: -1;
  background:
    radial-gradient(640px 380px at 18% 12%, rgba(255, 92, 122, 0.16), transparent 70%),
    radial-gradient(720px 420px at 82% 88%, rgba(122, 167, 255, 0.12), transparent 70%), var(--bg);
}

.login-card {
  display: flex;
  width: min(420px, 100%);
  flex-direction: column;
  gap: 12px;
  padding: 30px 28px 24px;
  border: 1px solid var(--line-strong);
  border-radius: 20px;
  background: var(--panel);
  box-shadow: 0 28px 90px rgba(0, 0, 0, 0.55);

  h1 {
    margin: 6px 0 0;
    font-size: 1.375rem;
    letter-spacing: 0.02em;
  }

  .lead {
    margin: 0 0 6px;
    color: var(--muted);
    font-size: var(--text-sm);
    line-height: 1.6;
  }
}

.checking {
  display: grid;
  min-height: 180px;
  place-items: center;
  align-content: center;
  gap: 12px;
  color: var(--muted);
  font-size: var(--text-sm);

  p {
    margin: 0;
  }
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 8px;

  .mark {
    padding: 3px 8px 2px;
    border-radius: 7px;
    background: linear-gradient(135deg, rgb(255, 92, 122), rgb(255, 143, 107));
    color: #fff;
    font-size: var(--text-xs);
    font-weight: 800;
    letter-spacing: 0.1em;
  }

  .name {
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--muted);
    letter-spacing: 0.04em;
  }
}

.form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.submit {
  width: 100%;
  height: 40px;
  margin-top: 4px;
}

.switch-mode {
  margin-top: 2px;
  border: 0;
  background: transparent;
  color: var(--muted);
  font-size: var(--text-xs);
  cursor: pointer;
  text-align: center;

  &:hover {
    color: var(--accent);
  }
}

.foot {
  margin: 0;
  color: rgb(90, 93, 104);
  font-size: var(--text-2xs);
  text-align: center;
}
</style>

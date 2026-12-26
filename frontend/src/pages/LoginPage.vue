<template>
  <div class="login-page">
    <div class="login-bg" aria-hidden="true" />
    <div class="login-card">
      <div class="brand">
        <span class="mark">ATANA</span>
        <span class="name">影片管理系统</span>
      </div>
      <h1>{{ mode === 'login' ? '欢迎回来' : '创建账号' }}</h1>
      <p class="lead">
        {{ mode === 'login' ? '登录后管理媒体库、影片元数据、字幕与翻译。' : '注册普通用户，媒体库权限由管理员分配。' }}
      </p>

      <form class="form" @submit.prevent="submit">
        <label v-if="mode === 'register'" class="field">
          <span>显示名称</span>
          <input v-model="displayName" class="input" placeholder="展示给其他用户的名称" />
        </label>
        <label class="field">
          <span>用户名</span>
          <input
            v-model="username"
            class="input"
            autocomplete="username"
            placeholder="至少 3 个字符"
            required
          />
        </label>
        <label class="field">
          <span>密码</span>
          <input
            v-model="password"
            class="input"
            type="password"
            :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
            placeholder="至少 6 个字符"
            required
          />
        </label>

        <p v-if="error" class="dialog-note error">{{ error }}</p>

        <button class="replica-btn primary submit" type="submit" :disabled="busy">
          {{ busy ? '请稍候…' : mode === 'login' ? '登录' : '注册并登录' }}
        </button>
      </form>

      <div v-if="mode === 'login'" class="demo">
        <div class="demo-title">演示账号（点击快速填入）</div>
        <div class="demo-list">
          <button type="button" class="demo-item" @click="fill('admin', 'admin123')">
            <b>管理员</b>
            <small>admin / admin123</small>
          </button>
          <button type="button" class="demo-item" @click="fill('demo', 'demo123')">
            <b>普通用户</b>
            <small>demo / demo123</small>
          </button>
        </div>
      </div>

      <button class="switch-mode" type="button" @click="toggleMode">
        {{ mode === 'login' ? '没有账号？注册新用户' : '已有账号？返回登录' }}
      </button>
    </div>
    <p class="foot">Atana · Go + Hertz + MySQL + Redis + MQ · Vue3 + TypeScript + Pinia</p>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { authApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { useUiStore } from '../stores/ui'

const auth = useAuthStore()
const ui = useUiStore()
const route = useRoute()
const router = useRouter()

const mode = ref<'login' | 'register'>('login')
const username = ref('admin')
const password = ref('admin123')
const displayName = ref('')
const error = ref('')
const busy = ref(false)

function fill(name: string, pass: string) {
  mode.value = 'login'
  username.value = name
  password.value = pass
  error.value = ''
}

function toggleMode() {
  mode.value = mode.value === 'login' ? 'register' : 'login'
  error.value = ''
  if (mode.value === 'register') {
    username.value = ''
    password.value = ''
    displayName.value = ''
  }
}

async function submit() {
  if (busy.value) return
  error.value = ''
  busy.value = true
  try {
    if (mode.value === 'login') {
      await auth.login(username.value.trim(), password.value)
    } else {
      const result = await authApi.register({
        username: username.value.trim(),
        password: password.value,
        display_name: displayName.value.trim(),
      })
      auth.setSession(result.token, result.user)
    }
    ui.pushToast('登录成功')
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
    radial-gradient(720px 420px at 82% 88%, rgba(122, 167, 255, 0.12), transparent 70%),
    var(--bg);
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

.demo {
  display: grid;
  gap: 8px;
  margin-top: 4px;
  padding-top: 14px;
  border-top: 1px solid var(--line);
}

.demo-title {
  color: var(--muted);
  font-size: var(--text-2xs);
  font-weight: 600;
  letter-spacing: 0.05em;
}

.demo-list {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.demo-item {
  display: grid;
  gap: 2px;
  padding: 8px 10px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.02);
  text-align: left;
  cursor: pointer;
  transition:
    border-color 0.15s,
    background 0.15s;

  &:hover {
    border-color: var(--accent);
    background: var(--accent-soft);
  }

  b {
    font-size: var(--text-xs);
    font-weight: 600;
  }

  small {
    color: var(--muted);
    font-size: var(--text-2xs);
    font-family: var(--font-mono);
  }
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

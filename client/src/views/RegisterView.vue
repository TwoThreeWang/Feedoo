<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const authStore = useAuthStore()

const username = ref('')
const password = ref('')
const confirmPassword = ref('')
const error = ref('')
const loading = ref(false)

const handleRegister = async () => {
  if (!username.value || !password.value) {
    error.value = '请输入用户名和密码'
    return
  }

  if (password.value !== confirmPassword.value) {
    error.value = '两次密码输入不一致'
    return
  }

  loading.value = true
  error.value = ''

  try {
    await authStore.register(username.value, password.value)
    router.push('/')
  } catch (e: any) {
    error.value = e.response?.data?.error || '注册失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-page">
    <div class="auth-card">
      <div class="logo">🐼 Feedoo</div>
      <h2>注册</h2>

      <form @submit.prevent="handleRegister">
        <div class="form-group">
          <input v-model="username" type="text" placeholder="用户名" />
        </div>
        <div class="form-group">
          <input v-model="password" type="password" placeholder="密码" />
        </div>
        <div class="form-group">
          <input v-model="confirmPassword" type="password" placeholder="确认密码" />
        </div>

        <div v-if="error" class="error">{{ error }}</div>

        <button type="submit" :disabled="loading">
          {{ loading ? '注册中...' : '注册' }}
        </button>
      </form>

      <div class="switch">
        已有账号？<router-link to="/login">登录</router-link>
      </div>
    </div>
  </div>
</template>

<style scoped>
.auth-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-bg-body);
}

.auth-card {
  width: 100%;
  max-width: 360px;
  padding: var(--space-lg);
  background: var(--color-bg-card);
  border-radius: var(--radius-md);
  box-shadow: 0 4px 20px rgba(0,0,0,0.1);
}

.logo {
  text-align: center;
  font-size: 2rem;
  margin-bottom: var(--space-md);
}

h2 {
  text-align: center;
  margin-bottom: var(--space-lg);
}

.form-group {
  margin-bottom: var(--space-md);
}

input {
  width: 100%;
  padding: var(--space-sm) var(--space-md);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  font-size: 1rem;
}

button {
  width: 100%;
  padding: var(--space-sm) var(--space-md);
  background: var(--color-accent);
  color: white;
  border: none;
  border-radius: var(--radius-sm);
  font-size: 1rem;
  cursor: pointer;
}

button:hover {
  background: var(--color-accent-hover);
}

button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.error {
  color: #ef4444;
  margin-bottom: var(--space-md);
  text-align: center;
}

.switch {
  text-align: center;
  margin-top: var(--space-md);
  color: var(--color-text-secondary);
}

.switch a {
  color: var(--color-accent);
}
</style>

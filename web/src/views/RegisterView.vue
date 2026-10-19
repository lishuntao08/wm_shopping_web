<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const auth = useAuthStore()
const email = ref('')
const password = ref('')
const name = ref('')
const error = ref('')
const loading = ref(false)

async function onSubmit() {
  error.value = ''
  loading.value = true
  try {
    await auth.register({ email: email.value, password: password.value, name: name.value })
    router.push({ name: 'login' })
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-wrap">
    <form class="card" @submit.prevent="onSubmit">
      <h2>注册</h2>
      <input v-model="name" placeholder="昵称" required />
      <input v-model="email" type="email" placeholder="邮箱" required />
      <input v-model="password" type="password" placeholder="密码（至少 6 位）" required />
      <p v-if="error" class="error">{{ error }}</p>
      <button type="submit" :disabled="loading">{{ loading ? '提交中…' : '注册' }}</button>
      <p class="link"><RouterLink to="/login">已有账号？去登录</RouterLink></p>
    </form>
  </div>
</template>

<style scoped>
.auth-wrap {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100vh;
}
.card {
  background: #fff;
  padding: 32px;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  width: 320px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.card h2 {
  margin: 0 0 8px;
  text-align: center;
}
input {
  padding: 10px 12px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  font-size: 14px;
}
button {
  padding: 10px;
  border: none;
  border-radius: 8px;
  background: #3b82f6;
  color: #fff;
  font-size:15px;
  cursor: pointer;
}
button:disabled {
  opacity: 0.6;
}
.error {
  color: #ef4444;
  font-size: 13px;
  margin: 0;
}
.link {
  text-align: center;
  font-size: 13px;
}
</style>

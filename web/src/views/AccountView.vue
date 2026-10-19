<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const { t } = useI18n()
const auth = useAuthStore()
const router = useRouter()
</script>

<template>
  <div class="container account">
    <h1>{{ t('account.title') }}</h1>
    <div class="card">
      <p><b>{{ t('account.welcome') }}</b>, {{ auth.username }}</p>
      <p>{{ t('account.email') }}: {{ auth.email }}</p>
      <p v-if="auth.isAdmin()" class="admin-hint">{{ t('account.adminHint') }}</p>
      <button v-if="auth.isAdmin()" class="primary" @click="router.push('/admin')">
        {{ t('account.goAdmin') }}
      </button>
      <button class="primary" @click="router.push('/orders')">
        {{ t('nav.orders') }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.account {
  padding-top: 32px;
  max-width: 640px;
}
.account h1 {
  font-size: 24px;
  color: #111827;
  margin-bottom: 16px;
}
.card {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.06);
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.admin-hint {
  color: #16a34a;
  font-size: 14px;
}
.primary {
  align-self: flex-start;
  border: none;
  background: #111827;
  color: #fff;
  padding: 10px 18px;
  border-radius: 8px;
  cursor: pointer;
}
</style>

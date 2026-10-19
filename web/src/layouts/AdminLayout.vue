<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'

const { t } = useI18n()
const auth = useAuthStore()
const router = useRouter()

function logout() {
  auth.logout()
}
</script>

<template>
  <div class="admin">
    <aside class="side">
      <div class="logo">{{ t('brand') }}</div>
      <RouterLink to="/admin/categories" active-class="on">{{ t('admin.categories') }}</RouterLink>
      <RouterLink to="/admin/products" active-class="on">{{ t('admin.products') }}</RouterLink>
      <div class="spacer"></div>
      <button class="side-link" @click="router.push('/')">{{ t('admin.backStore') }}</button>
      <button class="side-link" @click="logout">{{ t('admin.logout') }}</button>
    </aside>
    <main class="content">
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
.admin {
  display: flex;
  min-height: 100vh;
}
.side {
  width: 220px;
  background: #0f172a;
  color: #cbd5e1;
  display: flex;
  flex-direction: column;
  padding: 20px 14px;
  gap: 6px;
}
.logo {
  font-weight: 800;
  font-size: 20px;
  color: #fff;
  margin-bottom: 18px;
  letter-spacing: 1px;
}
.side a,
.side-link {
  display: block;
  text-align: left;
  padding: 10px 12px;
  border-radius: 8px;
  color: #cbd5e1;
  text-decoration: none;
  background: transparent;
  border: none;
  cursor: pointer;
  font-size: 14px;
}
.side a:hover,
.side-link:hover {
  background: #1e293b;
}
.side a.on {
  background: #2563eb;
  color: #fff;
}
.spacer {
  flex: 1;
}
.content {
  flex: 1;
  background: #f5f7fa;
  padding: 24px;
  overflow-y: auto;
}
</style>

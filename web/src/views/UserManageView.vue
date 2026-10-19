<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { listUsers, createUser, updateUser, deleteUser } from '../api/user'
import type { UserResponse } from '../types/user'

const auth = useAuthStore()
const router = useRouter()

const users = ref<UserResponse[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const error = ref('')

const showForm = ref(false)
const form = ref({ id: 0, email: '', name: '', password: '' })
const formError = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const resp = await listUsers(page.value)
    users.value = resp.users
    total.value = resp.total
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}

function openCreate() {
  form.value = { id: 0, email: '', name: '', password: '' }
  formError.value = ''
  showForm.value = true
}

function openEdit(u: UserResponse) {
  form.value = { id: u.id, email: u.email, name: u.name }
  formError.value = ''
  showForm.value = true
}

async function submitForm() {
  formError.value = ''
  try {
    if (form.value.id) {
      await updateUser({ id: form.value.id, name: form.value.name })
    } else {
      await createUser({
        email: form.value.email,
        name: form.value.name,
        password: form.value.password,
      })
    }
    showForm.value = false
    await load()
  } catch (e) {
    formError.value = (e as Error).message
  }
}

async function remove(u: UserResponse) {
  if (!confirm(`确定删除用户 ${u.name}（${u.email}）？`)) return
  try {
    await deleteUser(u.id)
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}

function logout() {
  auth.logout()
}

onMounted(load)
</script>

<template>
  <div class="page">
    <header>
      <div>
        <h2>用户管理</h2>
        <span class="user">你好，{{ auth.username }}（{{ auth.email }}）</span>
      </div>
      <div>
        <button class="ghost" @click="openCreate">新建用户</button>
        <button class="ghost danger" @click="logout">退出登录</button>
      </div>
    </header>

    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="loading">加载中…</p>

    <table v-if="users.length">
      <thead>
        <tr>
          <th>ID</th>
          <th>邮箱</th>
          <th>昵称</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="u in users" :key="u.id">
          <td>{{ u.id }}</td>
          <td>{{ u.email }}</td>
          <td>{{ u.name }}</td>
          <td>
            <button class="link" @click="openEdit(u)">编辑</button>
            <button class="link danger" @click="remove(u)">删除</button>
          </td>
        </tr>
      </tbody>
    </table>
    <p v-else-if="!loading">暂无用户</p>

    <p class="total" v-if="total">共 {{ total }} 条</p>

    <div v-if="showForm" class="modal">
      <div class="modal-card">
        <h3>{{ form.id ? '编辑用户' : '新建用户' }}</h3>
        <input v-model="form.email" :disabled="!!form.id" placeholder="邮箱" />
        <input v-model="form.name" placeholder="昵称" />
        <input
          v-if="!form.id"
          v-model="form.password"
          type="password"
          placeholder="密码（至少 6 位）"
          required
          minlength="6"
        />
        <p v-if="formError" class="error">{{ formError }}</p>
        <div class="actions">
          <button @click="submitForm">保存</button>
          <button class="ghost" @click="showForm = false">取消</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.page {
  max-width: 860px;
  margin: 0 auto;
  padding: 24px;
}
header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}
header .user {
  color: #6b7280;
  font-size: 13px;
  margin-left: 8px;
}
button {
  padding: 8px 14px;
  border: none;
  border-radius: 8px;
  background: #3b82f6;
  color: #fff;
  cursor: pointer;
}
button.ghost {
  background: #e5e7eb;
  color: #1f2937;
}
button.danger {
  background: #ef4444;
}
button.link {
  background: transparent;
  color: #3b82f6;
  padding: 4px 8px;
}
button.link.danger {
  color: #ef4444;
}
table {
  width: 100%;
  border-collapse: collapse;
  background: #fff;
  border-radius: 10px;
  overflow: hidden;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
}
th,
td {
  padding: 12px 14px;
  text-align: left;
  border-bottom: 1px solid #f0f0f0;
  font-size: 14px;
}
th {
  background: #f9fafb;
  color: #374151;
}
.error {
  color: #ef4444;
  font-size: 13px;
}
.total {
  color: #6b7280;
  font-size: 13px;
}
.modal {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.4);
  display: flex;
  justify-content: center;
  align-items: center;
}
.modal-card {
  background: #fff;
  padding: 24px;
  border-radius: 12px;
  width: 340px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.modal-card input {
  padding: 10px 12px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
}
.modal-card .actions {
  display: flex;
  gap: 8px;
}
</style>

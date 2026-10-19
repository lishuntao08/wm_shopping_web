<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { listCategories } from '../../api/catalog'
import {
  adminCreateCategory,
  adminUpdateCategory,
  adminDeleteCategory,
} from '../../api/admin'
import type { Category, CreateCategoryRequest, UpdateCategoryRequest } from '../../types/catalog'

const { t } = useI18n()
const categories = ref<Category[]>([])
const loading = ref(false)
const error = ref('')
const showForm = ref(false)
const editing = ref<Category | null>(null)
const form = ref<{ id?: number; name: string; slug: string; image: string; sort: number }>({
  name: '',
  slug: '',
  image: '',
  sort: 0,
})
const formError = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    categories.value = (await listCategories()).categories
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  form.value = { name: '', slug: '', image: '', sort: 0 }
  formError.value = ''
  showForm.value = true
}
function openEdit(c: Category) {
  editing.value = c
  form.value = { id: c.id, name: c.name, slug: c.slug, image: c.image, sort: c.sort }
  formError.value = ''
  showForm.value = true
}
async function submit() {
  formError.value = ''
  try {
    if (editing.value) {
      const u: UpdateCategoryRequest = {
        name: form.value.name,
        slug: form.value.slug,
        image: form.value.image,
        sort: Number(form.value.sort),
      }
      await adminUpdateCategory(editing.value.id, u)
    } else {
      const c: CreateCategoryRequest = {
        name: form.value.name,
        slug: form.value.slug,
        image: form.value.image,
        sort: Number(form.value.sort),
      }
      await adminCreateCategory(c)
    }
    showForm.value = false
    await load()
  } catch (e) {
    formError.value = (e as Error).message
  }
}
async function remove(c: Category) {
  if (!confirm(t('admin.confirmDelete'))) return
  try {
    await adminDeleteCategory(c.id)
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}

onMounted(load)
</script>

<template>
  <div class="panel">
    <div class="head">
      <h2>{{ t('admin.categories') }}</h2>
      <button class="primary" @click="openCreate">+ {{ t('admin.create') }}</button>
    </div>

    <p v-if="loading">{{ t('common.loading') }}</p>
    <p v-else-if="error" class="err">{{ error }}</p>

    <table v-else>
      <thead>
        <tr>
          <th>ID</th>
          <th>{{ t('admin.image') }}</th>
          <th>{{ t('admin.name') }}</th>
          <th>Slug</th>
          <th>{{ t('admin.sort') }}</th>
          <th>{{ t('admin.edit') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="c in categories" :key="c.id">
          <td>{{ c.id }}</td>
          <td><img v-if="c.image" :src="c.image" class="thumb" /></td>
          <td>{{ c.name }}</td>
          <td>{{ c.slug }}</td>
          <td>{{ c.sort }}</td>
          <td>
            <button class="link" @click="openEdit(c)">{{ t('admin.edit') }}</button>
            <button class="link danger" @click="remove(c)">{{ t('admin.delete') }}</button>
          </td>
        </tr>
      </tbody>
    </table>

    <div v-if="showForm" class="modal">
      <div class="modal-card">
        <h3>{{ editing ? t('admin.edit') : t('admin.create') }}</h3>
        <label>{{ t('admin.name') }}<input v-model="form.name" /></label>
        <label>Slug<input v-model="form.slug" /></label>
        <label>{{ t('admin.image') }}<input v-model="form.image" placeholder="/uploads/products/..." /></label>
        <label>{{ t('admin.sort') }}<input v-model.number="form.sort" type="number" /></label>
        <p v-if="formError" class="err">{{ formError }}</p>
        <div class="actions">
          <button class="primary" @click="submit">{{ t('admin.save') }}</button>
          <button class="ghost" @click="showForm = false">{{ t('admin.cancel') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.panel {
  background: #fff;
  border-radius: 12px;
  padding: 20px;
}
.head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}
.head h2 {
  margin: 0;
  font-size: 20px;
}
.primary {
  border: none;
  background: #2563eb;
  color: #fff;
  padding: 9px 16px;
  border-radius: 8px;
  cursor: pointer;
}
table {
  width: 100%;
  border-collapse: collapse;
}
th,
td {
  padding: 10px 12px;
  text-align: left;
  border-bottom: 1px solid #f0f0f0;
  font-size: 14px;
}
th {
  background: #f9fafb;
  color: #374151;
}
.thumb {
  width: 40px;
  height: 40px;
  object-fit: cover;
  border-radius: 6px;
  background: #f3f4f6;
}
.link {
  border: none;
  background: transparent;
  color: #2563eb;
  cursor: pointer;
  padding: 4px 8px;
}
.link.danger {
  color: #ef4444;
}
.err {
  color: #ef4444;
  font-size: 13px;
}
.modal {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.4);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 100;
}
.modal-card {
  background: #fff;
  padding: 24px;
  border-radius: 12px;
  width: 360px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.modal-card label {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 13px;
  color: #374151;
}
.modal-card input {
  padding: 9px 12px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
}
.actions {
  display: flex;
  gap: 8px;
}
.ghost {
  border: 1px solid #d1d5db;
  background: #fff;
  padding: 9px 16px;
  border-radius: 8px;
  cursor: pointer;
}
</style>

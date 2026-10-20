<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { listCategories, listProducts } from '../../api/catalog'
import {
  adminCreateProduct,
  adminUpdateProduct,
  adminDeleteProduct,
  adminUpload,
} from '../../api/admin'
import { formatPrice } from '../../utils/currency'
import type {
  Category,
  Product,
  CreateProductRequest,
  UpdateProductRequest,
  ParamItem,
  SpecGroup,
} from '../../types/catalog'

const { t } = useI18n()
const categories = ref<Category[]>([])
const products = ref<Product[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const error = ref('')

const showForm = ref(false)
const editing = ref<Product | null>(null)
const form = ref<{
  categoryId: number
  name: string
  slug: string
  price: number
  currency: string
  stock: number
  featured: boolean
  image: string
  description: string
  gallery: string[]
  video: string
  params: ParamItem[]
  specs: SpecGroup[]
  detailImages: string[]
  detailText: string
}>({
  categoryId: 0,
  name: '',
  slug: '',
  price: 0,
  currency: 'USD',
  stock: 0,
  featured: false,
  image: '',
  description: '',
  gallery: [],
  video: '',
  params: [],
  specs: [],
  detailImages: [],
  detailText: '',
})
const formError = ref('')
const uploading = ref(false)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [catResp, prodResp] = await Promise.all([
      listCategories(),
      listProducts({ page: page.value }),
    ])
    categories.value = catResp.categories
    products.value = prodResp.products
    total.value = prodResp.total
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}

function catName(id: number) {
  return categories.value.find((c) => c.id === id)?.name || '-'
}

function openCreate() {
  editing.value = null
  form.value = {
    categoryId: categories.value[0]?.id || 0,
    name: '',
    slug: '',
    price: 0,
    currency: 'USD',
    stock: 0,
    featured: false,
    image: '',
    description: '',
    gallery: [],
    video: '',
    params: [],
    specs: [],
    detailImages: [],
    detailText: '',
  }
  formError.value = ''
  showForm.value = true
}
function openEdit(p: Product) {
  editing.value = p
  form.value = {
    categoryId: p.categoryId,
    name: p.name,
    slug: p.slug,
    price: p.price,
    currency: p.currency,
    stock: p.stock,
    featured: p.featured,
    image: p.image,
    description: p.description,
    gallery: (p.gallery || []).filter((x) => x !== p.image),
    video: p.video || '',
    params: (p.params || []).map((x) => ({ ...x })),
    specs: (p.specs || []).map((s) => ({
      name: s.name,
      options: (s.options || []).map((o) => ({ ...o })),
    })),
    detailImages: (p.detailImages || []).filter((x) => x !== p.image),
    detailText: p.detailText || '',
  }
  formError.value = ''
  showForm.value = true
}

// 主图上传
async function onMainImage(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  await uploadTo('image', file)
  input.value = ''
}
// 图集多图上传
async function onGallery(e: Event) {
  const input = e.target as HTMLInputElement
  const files = Array.from(input.files || [])
  if (!files.length) return
  uploading.value = true
  try {
    for (const f of files) {
      const { url } = await adminUpload(f)
      form.value.gallery.push(url)
    }
  } catch (err) {
    formError.value = (err as Error).message
  } finally {
    uploading.value = false
    input.value = ''
  }
}
// 详情图集多图上传
async function onDetailImages(e: Event) {
  const input = e.target as HTMLInputElement
  const files = Array.from(input.files || [])
  if (!files.length) return
  uploading.value = true
  try {
    for (const f of files) {
      const { url } = await adminUpload(f)
      form.value.detailImages.push(url)
    }
  } catch (err) {
    formError.value = (err as Error).message
  } finally {
    uploading.value = false
    input.value = ''
  }
}
async function uploadTo(field: 'image', file: File) {
  uploading.value = true
  try {
    const { url } = await adminUpload(file)
    form.value[field] = url
  } catch (err) {
    formError.value = (err as Error).message
  } finally {
    uploading.value = false
  }
}
function removeGallery(idx: number) {
  form.value.gallery.splice(idx, 1)
}
function removeDetailImage(idx: number) {
  form.value.detailImages.splice(idx, 1)
}

// 参数：动态键值行
function addParam() {
  form.value.params.push({ key: '', value: '' })
}
function removeParam(idx: number) {
  form.value.params.splice(idx, 1)
}
// 规格：动态规格组 + 选项
function addSpec() {
  form.value.specs.push({ name: '', options: [{ label: '', price: 0 }] })
}
function removeSpec(idx: number) {
  form.value.specs.splice(idx, 1)
}
function addOption(specIdx: number) {
  form.value.specs[specIdx].options.push({ label: '', price: 0 })
}
function removeOption(specIdx: number, optIdx: number) {
  form.value.specs[specIdx].options.splice(optIdx, 1)
}

async function submit() {
  formError.value = ''
  const payload = {
    categoryId: Number(form.value.categoryId),
    name: form.value.name,
    slug: form.value.slug,
    price: Number(form.value.price),
    currency: form.value.currency,
    stock: Number(form.value.stock),
    featured: !!form.value.featured,
    image: form.value.image,
    description: form.value.description,
    gallery: form.value.gallery,
    video: form.value.video,
    params: form.value.params.filter((p) => p.key && p.value),
    specs: form.value.specs
      .filter((s) => s.name)
      .map((s) => ({ name: s.name, options: s.options.filter((o) => o.label) })),
    detailImages: form.value.detailImages,
    detailText: form.value.detailText,
  }
  try {
    if (editing.value) {
      const u: UpdateProductRequest = payload
      await adminUpdateProduct(editing.value.id, u)
    } else {
      const c: CreateProductRequest = payload
      await adminCreateProduct(c)
    }
    showForm.value = false
    await load()
  } catch (e) {
    formError.value = (e as Error).message
  }
}
async function remove(p: Product) {
  if (!confirm(t('admin.confirmDelete'))) return
  try {
    await adminDeleteProduct(p.id)
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}
function onPage(p: number) {
  page.value = p
  load()
}

onMounted(load)
</script>

<template>
  <div class="panel">
    <div class="head">
      <h2>{{ t('admin.products') }}</h2>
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
          <th>{{ t('admin.category') }}</th>
          <th>{{ t('admin.price') }}</th>
          <th>{{ t('admin.stock') }}</th>
          <th>{{ t('admin.featured') }}</th>
          <th>{{ t('admin.edit') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="p in products" :key="p.id">
          <td>{{ p.id }}</td>
          <td><img v-if="p.image" :src="p.image" class="thumb" /></td>
          <td>{{ p.name }}</td>
          <td>{{ catName(p.categoryId) }}</td>
          <td>{{ formatPrice(p.price, p.currency) }}</td>
          <td>{{ p.stock }}</td>
          <td>{{ p.featured ? '★' : '' }}</td>
          <td>
            <button class="link" @click="openEdit(p)">{{ t('admin.edit') }}</button>
            <button class="link danger" @click="remove(p)">{{ t('admin.delete') }}</button>
          </td>
        </tr>
      </tbody>
    </table>

    <div class="pager" v-if="total > 12">
      <button :disabled="page <= 1" @click="onPage(page - 1)">‹</button>
      <span class="info">{{ t('common.page') }} {{ page }}</span>
      <button :disabled="total <= page * 12" @click="onPage(page + 1)">›</button>
    </div>

    <div v-if="showForm" class="modal">
      <div class="modal-card">
        <h3>{{ editing ? t('admin.edit') : t('admin.create') }}</h3>
        <div class="grid2">
          <label>{{ t('admin.category') }}
            <select v-model.number="form.categoryId">
              <option v-for="c in categories" :key="c.id" :value="c.id">{{ c.name }}</option>
            </select>
          </label>
          <label>{{ t('admin.name') }}<input v-model="form.name" /></label>
          <label>Slug<input v-model="form.slug" /></label>
          <label>{{ t('admin.price') }}<input v-model.number="form.price" type="number" step="0.01" /></label>
          <label>{{ t('admin.currency') }}<input v-model="form.currency" placeholder="USD" /></label>
          <label>{{ t('admin.stock') }}<input v-model.number="form.stock" type="number" /></label>
        </div>

        <!-- 主图：文件上传 + 预览 + 可手填 URL -->
        <label class="block">{{ t('admin.image') }}
          <div class="upload-row">
            <input v-model="form.image" placeholder="/uploads/products/..." />
            <label class="upload-btn">
              {{ uploading ? '…' : '⬆ ' + t('admin.upload') }}
              <input type="file" accept="image/*" hidden @change="onMainImage" />
            </label>
          </div>
          <img v-if="form.image" :src="form.image" class="preview" />
        </label>

        <label class="check">
          <input type="checkbox" v-model="form.featured" /> {{ t('admin.featured') }}
        </label>

        <label class="block">{{ t('admin.description') }}
          <textarea v-model="form.description" rows="3"></textarea>
        </label>

        <label class="block">{{ t('admin.video') }}
          <input v-model="form.video" placeholder="/uploads/products/demo.mp4" />
        </label>

        <!-- 参数：动态键值行 -->
        <div class="block">
          <div class="block-head">
            <span>{{ t('admin.params') }}</span>
            <button type="button" class="mini" @click="addParam">+ {{ t('admin.addParam') }}</button>
          </div>
          <div v-for="(p, i) in form.params" :key="i" class="kv-row">
            <input v-model="p.key" :placeholder="t('admin.paramKey')" />
            <input v-model="p.value" :placeholder="t('admin.paramValue')" />
            <button type="button" class="rm-txt" @click="removeParam(i)">×</button>
          </div>
        </div>

        <!-- 规格：动态规格组 + 选项 -->
        <div class="block">
          <div class="block-head">
            <span>{{ t('admin.specs') }}</span>
            <button type="button" class="mini" @click="addSpec">+ {{ t('admin.addSpec') }}</button>
          </div>
          <div v-for="(s, si) in form.specs" :key="si" class="spec-card">
            <div class="spec-head">
              <input v-model="s.name" :placeholder="t('admin.specName')" />
              <button type="button" class="rm-txt" @click="removeSpec(si)">×</button>
            </div>
            <div v-for="(o, oi) in s.options" :key="oi" class="kv-row">
              <input v-model="o.label" :placeholder="t('admin.optionLabel')" />
              <input v-model.number="o.price" type="number" step="0.01" :placeholder="t('admin.optionPrice')" />
              <button type="button" class="rm-txt" @click="removeOption(si, oi)">×</button>
            </div>
            <button type="button" class="mini" @click="addOption(si)">+ {{ t('admin.addOption') }}</button>
          </div>
        </div>

        <!-- 图集：多图上传 + 预览网格 + 删除 -->
        <label class="block">{{ t('admin.gallery') }}
          <label class="upload-btn wide">
            {{ uploading ? t('common.loading') : '⬆ ' + t('admin.uploadImages') }}
            <input type="file" accept="image/*" multiple hidden @change="onGallery" />
          </label>
          <div class="gallery-grid" v-if="form.gallery.length">
            <div v-for="(g, i) in form.gallery" :key="i" class="g-item">
              <img :src="g" />
              <button type="button" class="rm" @click="removeGallery(i)">×</button>
            </div>
          </div>
        </label>

        <!-- 详情图集：多图上传 -->
        <label class="block">{{ t('admin.detailImages') }}
          <label class="upload-btn wide">
            {{ uploading ? t('common.loading') : '⬆ ' + t('admin.uploadImages') }}
            <input type="file" accept="image/*" multiple hidden @change="onDetailImages" />
          </label>
          <div class="gallery-grid" v-if="form.detailImages.length">
            <div v-for="(g, i) in form.detailImages" :key="i" class="g-item">
              <img :src="g" />
              <button type="button" class="rm" @click="removeDetailImage(i)">×</button>
            </div>
          </div>
        </label>

        <label class="block">{{ t('admin.detailText') }}
          <textarea v-model="form.detailText" rows="6"></textarea>
        </label>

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
.pager {
  display: flex;
  gap: 12px;
  align-items: center;
  justify-content: center;
  margin-top: 16px;
}
.pager button {
  width: 36px;
  height: 36px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  cursor: pointer;
}
.pager button:disabled {
  opacity: 0.4;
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
  width: 520px;
  max-height: 90vh;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.grid2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}
.block {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
  color: #374151;
}
.modal-card input,
.modal-card select,
.modal-card textarea {
  padding: 9px 12px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  font-family: inherit;
}
.upload-row {
  display: flex;
  gap: 8px;
}
.upload-row input {
  flex: 1;
}
.upload-btn {
  border: 1px solid #d1d5db;
  background: #f9fafb;
  color: #374151;
  padding: 9px 14px;
  border-radius: 8px;
  cursor: pointer;
  font-size: 13px;
  white-space: nowrap;
}
.upload-btn.wide {
  align-self: flex-start;
}
.preview {
  width: 96px;
  height: 96px;
  object-fit: cover;
  border-radius: 8px;
  border: 1px solid #e5e7eb;
  background: #f3f4f6;
}
.check {
  flex-direction: row;
  align-items: center;
  gap: 8px;
  display: flex;
  font-size: 13px;
  color: #374151;
}
.gallery-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, 72px);
  gap: 8px;
  margin-top: 4px;
}
.g-item {
  position: relative;
  width: 72px;
  height: 72px;
}
.g-item img {
  width: 72px;
  height: 72px;
  object-fit: cover;
  border-radius: 8px;
  border: 1px solid #e5e7eb;
  background: #f3f4f6;
}
.g-item .rm {
  position: absolute;
  top: -6px;
  right: -6px;
  width: 20px;
  height: 20px;
  border-radius: 999px;
  border: none;
  background: #ef4444;
  color: #fff;
  cursor: pointer;
  font-size: 13px;
  line-height: 1;
}
.block-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-weight: 600;
  color: #111827;
}
.mini {
  border: 1px dashed #2563eb;
  background: #eff6ff;
  color: #2563eb;
  padding: 4px 10px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 12px;
}
.kv-row {
  display: flex;
  gap: 8px;
}
.kv-row input {
  flex: 1;
}
.rm-txt {
  border: none;
  background: transparent;
  color: #ef4444;
  cursor: pointer;
  font-size: 18px;
  line-height: 1;
  padding: 0 6px;
}
.spec-card {
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  padding: 10px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  background: #fafafa;
}
.spec-head {
  display: flex;
  gap: 8px;
}
.spec-head input {
  flex: 1;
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

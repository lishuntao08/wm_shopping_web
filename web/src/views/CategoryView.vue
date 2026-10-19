<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import { listCategories, listProducts } from '../api/catalog'
import type { Category, ListProductsResponse } from '../types/catalog'
import { useSeo } from '../composables/useSeo'
import ProductCard from '../components/ProductCard.vue'
import Pagination from '../components/Pagination.vue'

const { t } = useI18n()
const { setSeo } = useSeo()
const route = useRoute()

const categories = ref<Category[]>([])
const catName = ref('')
const data = ref<ListProductsResponse>({ total: 0, page: 1, products: [] })
const loading = ref(false)
const error = ref('')
const sort = ref('new')
const page = ref(1)

async function loadCategories() {
  try {
    const resp = await listCategories()
    categories.value = resp.categories
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function loadProducts() {
  loading.value = true
  error.value = ''
  try {
    const slug = route.params.slug as string
    let categoryId: number | undefined
    if (slug && slug !== 'all') {
      const c = categories.value.find((x) => x.slug === slug)
      categoryId = c?.id
      catName.value = c?.name || ''
    } else {
      catName.value = t('category.all')
    }
    setSeo({ title: catName.value, description: t('home.heroSub') })
    const resp = await listProducts({ categoryId, sort: sort.value, page: page.value })
    data.value = resp
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}

function onSortChange() {
  page.value = 1
  loadProducts()
}
function onPage(p: number) {
  page.value = p
  loadProducts()
  window.scrollTo({ top: 0 })
}

onMounted(async () => {
  await loadCategories()
  await loadProducts()
})
watch(
  () => route.params.slug,
  async () => {
    page.value = 1
    await loadProducts()
  },
)
</script>

<template>
  <div class="container cat-page">
    <h1 class="title">{{ catName }}</h1>

    <div class="toolbar">
      <div class="cats">
        <RouterLink
          to="/category/all"
          class="chip"
          :class="{ on: route.params.slug === 'all' || !route.params.slug }"
          >{{ t('category.all') }}</RouterLink
        >
        <RouterLink
          v-for="c in categories"
          :key="c.id"
          :to="`/category/${c.slug}`"
          class="chip"
          :class="{ on: route.params.slug === c.slug }"
          >{{ c.name }}</RouterLink
        >
      </div>
      <select v-model="sort" @change="onSortChange" class="sort">
        <option value="new">{{ t('category.sortNew') }}</option>
        <option value="price_asc">{{ t('category.sortPriceAsc') }}</option>
        <option value="price_desc">{{ t('category.sortPriceDesc') }}</option>
      </select>
    </div>

    <p v-if="loading">{{ t('common.loading') }}</p>
    <p v-else-if="error" class="err">{{ error }}</p>
    <p v-else-if="!data.products.length" class="empty">{{ t('category.empty') }}</p>

    <div v-else class="prod-grid">
      <ProductCard v-for="p in data.products" :key="p.id" :product="p" />
    </div>

    <Pagination
      v-if="data.products.length"
      :page="data.page"
      :total="data.total"
      @change="onPage"
    />
  </div>
</template>

<style scoped>
.cat-page {
  padding-top: 24px;
}
.title {
  font-size: 26px;
  margin: 0 0 16px;
  color: #111827;
}
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
  flex-wrap: wrap;
  margin-bottom: 20px;
}
.cats {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.chip {
  text-decoration: none;
  padding: 7px 14px;
  border: 1px solid #d1d5db;
  border-radius: 999px;
  font-size: 13px;
  color: #374151;
  background: #fff;
}
.chip.on {
  background: #111827;
  color: #fff;
  border-color: #111827;
}
.sort {
  padding: 8px 12px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  font-size: 14px;
  background: #fff;
}
.prod-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}
.err,
.empty {
  color: #6b7280;
}
@media (max-width: 900px) {
  .prod-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>

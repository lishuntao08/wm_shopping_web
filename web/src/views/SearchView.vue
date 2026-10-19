<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { searchProducts } from '../api/catalog'
import type { ListProductsResponse } from '../types/catalog'
import ProductCard from '../components/ProductCard.vue'
import Pagination from '../components/Pagination.vue'

const { t } = useI18n()
const route = useRoute()
const data = ref<ListProductsResponse>({ total: 0, page: 1, products: [] })
const loading = ref(false)
const error = ref('')
const q = ref('')
const page = ref(1)

async function load() {
  q.value = (route.query.q as string) || ''
  if (!q.value) {
    data.value = { total: 0, page: 1, products: [] }
    return
  }
  loading.value = true
  error.value = ''
  try {
    const resp = await searchProducts(q.value, page.value)
    data.value = resp
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}
function onPage(p: number) {
  page.value = p
  load()
}
onMounted(load)
watch(
  () => route.query.q,
  () => {
    page.value = 1
    load()
  },
)
</script>

<template>
  <div class="container search">
    <h1 class="title">“{{ q }}”</h1>
    <p v-if="loading">{{ t('common.loading') }}</p>
    <p v-else-if="error" class="err">{{ error }}</p>
    <p v-else-if="!data.products.length" class="empty">{{ t('search.empty') }}</p>
    <template v-else>
      <p class="count">{{ data.total }} {{ t('category.results') }}</p>
      <div class="prod-grid">
        <ProductCard v-for="p in data.products" :key="p.id" :product="p" />
      </div>
      <Pagination :page="data.page" :total="data.total" @change="onPage" />
    </template>
  </div>
</template>

<style scoped>
.search {
  padding-top: 24px;
}
.title {
  font-size: 24px;
  margin: 0 0 16px;
  color: #111827;
}
.count {
  color: #6b7280;
  font-size: 14px;
  margin-bottom: 16px;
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

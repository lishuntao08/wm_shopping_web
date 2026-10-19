<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { getProduct, listCategories } from '../api/catalog'
import type { Product, Category } from '../types/catalog'
import { useCartStore } from '../stores/cart'
import { useInquiryStore } from '../stores/inquiry'
import { useToastStore } from '../stores/toast'
import { useAuthGate } from '../composables/useAuthGate'
import { useSeo } from '../composables/useSeo'
import { formatPrice } from '../utils/currency'

const { t } = useI18n()
const route = useRoute()
const { setSeo } = useSeo()
const cart = useCartStore()
const inquiry = useInquiryStore()
const toast = useToastStore()
const { requireLogin } = useAuthGate()
const product = ref<Product | null>(null)
const categories = ref<Category[]>([])
const loading = ref(true)
const error = ref('')
const activeImg = ref('')

const categoryName = computed(() => {
  if (!product.value) return ''
  return categories.value.find((c) => c.id === product.value!.categoryId)?.name || ''
})

function galleryImages(): string[] {
  if (!product.value) return []
  const extra = (product.value.gallery || []).filter((x) => x !== product.value!.image)
  return [product.value.image, ...extra]
}

// 加入购物车：未登录不能加购（用户相关操作需先登录）
async function addToCart() {
  if (!product.value) return
  if (!requireLogin(t('auth.loginToAdd'), route.fullPath)) return
  try {
    await cart.add(product.value)
    toast.show(t('product.addedToCart'))
  } catch {
    toast.show(t('common.error'))
  }
}

// 加入询盘：本地草稿，无需登录（留资类操作）
function addToQuote() {
  if (!product.value) return
  if (inquiry.has(product.value.id)) {
    toast.show(t('product.addedToQuote'))
    return
  }
  inquiry.add(product.value)
  toast.show(t('product.addedToQuote'))
}

onMounted(async () => {
  try {
    categories.value = (await listCategories()).categories
  } catch {
    /* ignore */
  }
  loading.value = true
  error.value = ''
  try {
    product.value = await getProduct(Number(route.params.id))
    activeImg.value = product.value.image
    setSeo({
      title: product.value.name,
      description: product.value.description,
      ogImage: product.value.image,
    })
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="container detail" v-if="product">
    <RouterLink to="/category/all" class="back">← {{ t('product.back') }}</RouterLink>
    <div class="grid">
      <div class="media">
        <div class="main-img">
          <img :src="activeImg" :alt="product.name" />
        </div>
        <div class="thumbs">
          <img
            v-for="img in galleryImages()"
            :key="img"
            :src="img"
            :class="{ on: img === activeImg }"
            @click="activeImg = img"
          />
        </div>
      </div>
      <div class="info">
        <span class="cat">{{ categoryName }}</span>
        <h1>{{ product.name }}</h1>
        <div class="price">{{ formatPrice(product.price, product.currency) }}</div>
        <p class="stock" :class="{ out: product.stock <= 0 }">
          {{
            product.stock > 0
              ? t('product.inStock') + ` (${product.stock})`
              : t('product.outOfStock')
          }}
        </p>
        <p class="desc">{{ product.description }}</p>
        <div class="actions">
          <button class="inq" @click="addToCart">{{ t('product.addCart') }}</button>
          <button class="quote" @click="addToQuote">{{ t('product.requestQuote') }}</button>
        </div>
        <p class="note">{{ t('product.relatedInfo') }}</p>
      </div>
    </div>
  </div>
  <div class="container" v-else>
    <p v-if="loading">{{ t('common.loading') }}</p>
    <p v-else-if="error" class="err">{{ error }}</p>
  </div>
</template>

<style scoped>
.detail {
  padding-top: 24px;
  padding-bottom: 40px;
}
.back {
  display: inline-block;
  margin-bottom: 16px;
  color: #6b7280;
  text-decoration: none;
  font-size: 14px;
}
.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 32px;
}
.main-img {
  background: #f3f4f6;
  border-radius: 14px;
  overflow: hidden;
  aspect-ratio: 1 / 1;
}
.main-img img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.thumbs {
  display: flex;
  gap: 10px;
  margin-top: 12px;
  flex-wrap: wrap;
}
.thumbs img {
  width: 68px;
  height: 68px;
  object-fit: cover;
  border-radius: 10px;
  border: 2px solid transparent;
  cursor: pointer;
  background: #f3f4f6;
}
.thumbs img.on {
  border-color: #111827;
}
.cat {
  color: #6b7280;
  font-size: 13px;
}
.info h1 {
  font-size: 26px;
  margin: 6px 0 12px;
  color: #111827;
}
.price {
  color: #e11d48;
  font-weight: 800;
  font-size: 26px;
  margin-bottom: 10px;
}
.stock {
  color: #16a34a;
  font-size: 14px;
  margin-bottom: 16px;
}
.stock.out {
  color: #ef4444;
}
.desc {
  color: #374151;
  line-height: 1.7;
  font-size: 14px;
  margin-bottom: 20px;
}
.actions {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}
.inq {
  border: 1px solid #111827;
  background: #111827;
  color: #fff;
  border-radius: 10px;
  padding: 12px 22px;
  font-size: 15px;
  cursor: pointer;
}
.quote {
  border: 1px solid #3b82f6;
  background: #fff;
  color: #3b82f6;
  border-radius: 10px;
  padding: 12px 22px;
  font-size: 15px;
  cursor: pointer;
}
.note {
  margin-top: 16px;
  font-size: 13px;
  color: #6b7280;
  background: #f9fafb;
  border: 1px solid #eef0f3;
  padding: 10px 12px;
  border-radius: 8px;
}
.err {
  color: #ef4444;
}
@media (max-width: 800px) {
  .grid {
    grid-template-columns: 1fr;
  }
}
</style>

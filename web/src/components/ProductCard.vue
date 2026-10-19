<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { RouterLink, useRoute } from 'vue-router'
import type { Product } from '../types/catalog'
import { useCartStore } from '../stores/cart'
import { useToastStore } from '../stores/toast'
import { useAuthGate } from '../composables/useAuthGate'
import { formatPrice } from '../utils/currency'

const props = defineProps<{ product: Product }>()
const { t } = useI18n()
const route = useRoute()
const cart = useCartStore()
const toast = useToastStore()
const { requireLogin } = useAuthGate()

function priceLabel(p: Product) {
  return formatPrice(p.price, p.currency)
}
// 加入购物车：未登录不能加购（用户相关操作需先登录）
async function addToCart() {
  if (!requireLogin(t('auth.loginToAdd'), route.fullPath)) return
  try {
    await cart.add(props.product)
    toast.show(t('product.addedToCart'))
  } catch {
    toast.show(t('common.error'))
  }
}
</script>

<template>
  <div class="card">
    <RouterLink :to="`/product/${product.id}`" class="thumb">
      <img :src="product.image" :alt="product.name" loading="lazy" />
    </RouterLink>
    <div class="body">
      <RouterLink :to="`/product/${product.id}`" class="name">{{ product.name }}</RouterLink>
      <div class="row">
        <span class="price">{{ priceLabel(product) }}</span>
        <button class="inq" @click="addToCart">{{ t('product.addCart') }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.card {
  background: #fff;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.06);
  transition: transform 0.15s, box-shadow 0.15s;
  display: flex;
  flex-direction: column;
}
.card:hover {
  transform: translateY(-4px);
  box-shadow: 0 10px 24px rgba(0, 0, 0, 0.12);
}
.thumb {
  display: block;
  aspect-ratio: 1 / 1;
  background: #f3f4f6;
  overflow: hidden;
}
.thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
.body {
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.name {
  color: #1f2937;
  text-decoration: none;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.3;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  min-height: 36px;
}
.row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.price {
  color: #e11d48;
  font-weight: 700;
  font-size: 15px;
}
.inq {
  border: 1px solid #3b82f6;
  background: #fff;
  color: #3b82f6;
  border-radius: 8px;
  padding: 6px 10px;
  font-size: 12px;
  cursor: pointer;
  white-space: nowrap;
}
.inq.active {
  background: #3b82f6;
  color: #fff;
}
</style>

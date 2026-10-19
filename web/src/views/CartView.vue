<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useCartStore } from '../stores/cart'
import { formatPrice } from '../utils/currency'

const { t } = useI18n()
const router = useRouter()
const cart = useCartStore()

onMounted(() => cart.fetch())

function priceLabel(p: { currency: string; price: number }) {
  return formatPrice(p.price, p.currency)
}
async function setQty(id: number, qty: number) {
  if (qty < 1) return
  try {
    await cart.setQty(id, qty)
  } catch {
    /* ignore */
  }
}
async function remove(id: number) {
  await cart.remove(id)
}
</script>

<template>
  <div class="container cart">
    <h1>{{ t('cart.title') }}</h1>

    <div v-if="cart.loading" class="muted">{{ t('common.loading') }}</div>

    <div v-else-if="!cart.items.length" class="empty">
      <p>{{ t('cart.empty') }}</p>
      <RouterLink class="btn" to="/category/all">{{ t('cart.emptyCta') }}</RouterLink>
    </div>

    <div v-else class="layout">
      <ul class="list">
        <li v-for="it in cart.items" :key="it.id">
          <RouterLink :to="`/product/${it.productId}`" class="thumb">
            <img :src="it.product?.image" :alt="it.product?.name" />
          </RouterLink>
          <div class="meta">
            <RouterLink :to="`/product/${it.productId}`" class="nm">
              {{ it.product?.name }}
            </RouterLink>
            <span class="pr">{{ priceLabel(it.product!) }}</span>
          </div>
          <div class="qty">
            <button @click="setQty(it.id, it.quantity - 1)">−</button>
            <span>{{ it.quantity }}</span>
            <button @click="setQty(it.id, it.quantity + 1)">+</button>
          </div>
          <span class="line">
            {{ formatPrice(it.product!.price * it.quantity, it.product?.currency) }}
          </span>
          <button class="rm" @click="remove(it.id)">{{ t('cart.remove') }}</button>
        </li>
      </ul>

      <aside class="summary">
        <div class="row">
          <span>{{ t('cart.subtotal') }}</span>
          <b>{{ formatPrice(cart.totalAmount, cart.items[0]?.product?.currency) }}</b>
        </div>
        <div class="row muted">
          <span>{{ t('cart.title') }} ({{ cart.totalCount }})</span>
        </div>
        <RouterLink class="btn block" to="/checkout">{{ t('cart.checkout') }}</RouterLink>
        <RouterLink class="link" to="/category/all">{{ t('cart.continueShopping') }}</RouterLink>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.cart {
  padding-top: 32px;
  max-width: 960px;
}
.cart h1 {
  font-size: 24px;
  color: #111827;
  margin-bottom: 20px;
}
.empty {
  text-align: center;
  padding: 60px 0;
  color: #6b7280;
}
.btn {
  display: inline-block;
  background: #111827;
  color: #fff;
  padding: 10px 18px;
  border-radius: 8px;
  text-decoration: none;
  font-size: 14px;
}
.layout {
  display: grid;
  grid-template-columns: 1fr 280px;
  gap: 24px;
  align-items: start;
}
.list {
  list-style: none;
  margin: 0;
  padding: 0;
  background: #fff;
  border-radius: 12px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.06);
  overflow: hidden;
}
.list li {
  display: grid;
  grid-template-columns: 72px 1fr auto auto auto;
  gap: 14px;
  align-items: center;
  padding: 14px 16px;
  border-bottom: 1px solid #f0f0f0;
}
.thumb img {
  width: 72px;
  height: 72px;
  object-fit: cover;
  border-radius: 8px;
  background: #f3f4f6;
}
.meta {
  display: flex;
  flex-direction: column;
}
.nm {
  color: #1f2937;
  text-decoration: none;
  font-weight: 600;
  font-size: 14px;
}
.pr {
  color: #e11d48;
  font-size: 13px;
}
.qty {
  display: flex;
  align-items: center;
  gap: 8px;
}
.qty button {
  width: 28px;
  height: 28px;
  border: 1px solid #d1d5db;
  background: #fff;
  border-radius: 6px;
  cursor: pointer;
  font-size: 16px;
}
.line {
  font-weight: 700;
  color: #111827;
  min-width: 80px;
  text-align: right;
}
.rm {
  border: none;
  background: transparent;
  color: #ef4444;
  cursor: pointer;
  font-size: 13px;
}
.summary {
  background: #fff;
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.06);
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.summary .row {
  display: flex;
  justify-content: space-between;
  font-size: 15px;
}
.summary .btn.block {
  text-align: center;
}
.summary .link {
  text-align: center;
  color: #6b7280;
  font-size: 13px;
  text-decoration: none;
}
.muted {
  color: #6b7280;
}
@media (max-width: 760px) {
  .layout {
    grid-template-columns: 1fr;
  }
  .list li {
    grid-template-columns: 56px 1fr auto;
    grid-template-areas: 't m m' 't q l' 't r r';
    row-gap: 8px;
  }
}
</style>

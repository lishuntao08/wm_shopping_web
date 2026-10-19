<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { listOrders } from '../api/store'
import type { Order } from '../types/store'
import { formatPrice } from '../utils/currency'

const { t } = useI18n()
const orders = ref<Order[]>([])
const loading = ref(true)
const err = ref('')

const statusMap: Record<string, string> = {
  pending: t('orders.pending'),
  paid: t('orders.paid'),
  shipped: t('orders.shipped'),
  cancelled: t('orders.cancelled'),
}

onMounted(async () => {
  try {
    orders.value = (await listOrders()).orders || []
  } catch {
    err.value = t('common.error')
  } finally {
    loading.value = false
  }
})

function fmt(date?: string) {
  if (!date) return ''
  return new Date(date).toLocaleString()
}
function totalLabel(o: Order) {
  return formatPrice(o.totalAmount, o.currency)
}
</script>

<template>
  <div class="container orders">
    <h1>{{ t('orders.title') }}</h1>

    <div v-if="loading" class="muted">{{ t('common.loading') }}</div>
    <div v-else-if="err" class="err">{{ err }}</div>
    <div v-else-if="!orders.length" class="empty">
      <p>{{ t('orders.empty') }}</p>
      <RouterLink class="btn" to="/category/all">{{ t('cart.emptyCta') }}</RouterLink>
    </div>

    <ul v-else class="list">
      <li v-for="o in orders" :key="o.id" class="card">
        <div class="top">
          <span class="no">{{ t('orders.orderNo') }} <b>{{ o.orderNo }}</b></span>
          <span class="status" :class="o.status">{{ statusMap[o.status] || o.status }}</span>
        </div>
        <div class="mid">
          <span>{{ t('orders.date') }}: {{ fmt(o.createTime) }}</span>
          <span>{{ t('orders.total') }}: <b>{{ totalLabel(o) }}</b></span>
          <span>{{ (o.items?.length || 0) }} {{ t('orders.items') }}</span>
        </div>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.orders {
  padding-top: 32px;
  max-width: 760px;
}
.orders h1 {
  font-size: 24px;
  color: #111827;
  margin-bottom: 20px;
}
.list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.card {
  background: #fff;
  border-radius: 12px;
  padding: 18px 20px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.06);
}
.top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}
.no b {
  color: #111827;
}
.status {
  font-size: 12px;
  padding: 3px 10px;
  border-radius: 999px;
  background: #f3f4f6;
  color: #374151;
}
.status.paid {
  background: #dcfce7;
  color: #16a34a;
}
.status.shipped {
  background: #dbeafe;
  color: #2563eb;
}
.status.cancelled {
  background: #fee2e2;
  color: #ef4444;
}
.mid {
  display: flex;
  gap: 18px;
  flex-wrap: wrap;
  color: #6b7280;
  font-size: 13px;
}
.mid b {
  color: #111827;
}
.empty,
.muted,
.err {
  text-align: center;
  padding: 50px 0;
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
  margin-top: 14px;
}
</style>

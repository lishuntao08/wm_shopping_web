<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { getOrderByNo } from '../api/store'
import type { Order } from '../types/store'

const { t } = useI18n()
const route = useRoute()

const order = ref<Order | null>(null)
const loading = ref(false)
let timer: ReturnType<typeof setInterval> | null = null

async function loadStatus() {
  const no = route.query.orderNo
  if (!no || typeof no !== 'string') return
  loading.value = true
  try {
    order.value = await getOrderByNo(no)
    // 真实支付（Stripe/PayPal）由 Webhook 异步落库，稍后轮询以反映已支付状态
    if (order.value.status !== 'paid' && !timer) {
      timer = setInterval(loadStatus, 2000)
    } else if (order.value.status === 'paid' && timer) {
      clearInterval(timer)
      timer = null
    }
  } catch {
    /* ignore */
  } finally {
    loading.value = false
  }
}

onMounted(loadStatus)
onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>

<template>
  <div class="container success">
    <div class="card">
      <div class="check">✓</div>
      <h1>{{ t('checkoutSuccess.title') }}</h1>
      <p>{{ t('checkoutSuccess.message') }}</p>
      <p v-if="route.query.orderNo" class="order">
        {{ t('checkoutSuccess.orderNo') }} <b>{{ route.query.orderNo }}</b>
      </p>
      <p v-if="order && order.status === 'paid'" class="paid">{{ t('checkoutSuccess.paid') }}</p>
      <p v-else-if="order && order.status !== 'paid'" class="processing">
        {{ t('checkoutSuccess.processing') }}
      </p>
      <div class="actions">
        <RouterLink class="btn" to="/orders">{{ t('checkoutSuccess.viewOrders') }}</RouterLink>
        <RouterLink class="btn ghost" to="/">{{ t('checkoutSuccess.home') }}</RouterLink>
      </div>
    </div>
  </div>
</template>

<style scoped>
.success {
  padding-top: 48px;
  display: flex;
  justify-content: center;
}
.card {
  background: #fff;
  border-radius: 16px;
  padding: 40px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  text-align: center;
  max-width: 460px;
  width: 100%;
}
.check {
  width: 64px;
  height: 64px;
  margin: 0 auto 16px;
  border-radius: 50%;
  background: #16a34a;
  color: #fff;
  font-size: 34px;
  line-height: 64px;
}
.card h1 {
  font-size: 22px;
  color: #111827;
  margin: 0 0 10px;
}
.card p {
  color: #6b7280;
  font-size: 14px;
  margin: 6px 0;
}
.order b {
  color: #111827;
}
.paid {
  color: #16a34a;
  font-weight: 600;
}
.actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  margin-top: 22px;
}
.btn {
  background: #111827;
  color: #fff;
  padding: 11px 20px;
  border-radius: 8px;
  text-decoration: none;
  font-size: 14px;
}
.btn.ghost {
  background: #fff;
  color: #374151;
  border: 1px solid #d1d5db;
}
</style>

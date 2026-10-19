<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useCartStore } from '../stores/cart'
import { createOrder, mockPay } from '../api/store'
import { formatPrice } from '../utils/currency'

const { t } = useI18n()
const router = useRouter()
const cart = useCartStore()

const contactName = ref('')
const contactEmail = ref('')
const shippingAddress = ref('')
const submitting = ref(false)
const err = ref('')

onMounted(() => cart.fetch())

function priceLabel(p: { currency: string; price: number }) {
  return formatPrice(p.price, p.currency)
}

async function placeOrder() {
  err.value = ''
  if (!contactName.value.trim() || !contactEmail.value.trim()) {
    err.value = t('checkout.error')
    return
  }
  submitting.value = true
  try {
    const order = await createOrder({
      contactName: contactName.value.trim(),
      contactEmail: contactEmail.value.trim(),
      shippingAddress: shippingAddress.value.trim() || undefined,
    })
    // 本地演示用 mock 支付：直接标记已支付并跳转成功页
    if (order.paymentProvider === 'mock') {
      try {
        await mockPay(order.id)
      } catch {
        /* ignore */
      }
      router.push({ name: 'checkout-success', query: { orderNo: order.orderNo, mock: '1' } })
    } else if (order.paymentUrl) {
      // 真实支付（Stripe 等）：跳转到支付网关
      window.location.href = order.paymentUrl
    } else {
      router.push({ name: 'checkout-success', query: { orderNo: order.orderNo } })
    }
  } catch {
    err.value = t('checkout.error')
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="container checkout">
    <h1>{{ t('checkout.title') }}</h1>

    <div v-if="!cart.items.length && !cart.loading" class="empty">
      <p>{{ t('cart.empty') }}</p>
      <RouterLink class="btn" to="/category/all">{{ t('cart.emptyCta') }}</RouterLink>
    </div>

    <div v-else class="layout">
      <form class="form" @submit.prevent="placeOrder">
        <label>
          {{ t('checkout.contactName') }}
          <input v-model="contactName" required />
        </label>
        <label>
          {{ t('checkout.email') }}
          <input v-model="contactEmail" type="email" required />
        </label>
        <label>
          {{ t('checkout.address') }}
          <textarea v-model="shippingAddress" :placeholder="t('checkout.addressPlaceholder')" rows="3"></textarea>
        </label>
        <p v-if="err" class="err">{{ err }}</p>
        <button class="btn" type="submit" :disabled="submitting">
          {{ submitting ? t('checkout.processing') : t('checkout.placeOrder') }}
        </button>
        <RouterLink class="link" to="/cart">{{ t('checkout.back') }}</RouterLink>
      </form>

      <aside class="summary">
        <h3>{{ t('checkout.summary') }}</h3>
        <ul>
          <li v-for="it in cart.items" :key="it.id">
            <span>{{ it.product?.name }} × {{ it.quantity }}</span>
            <span>{{ formatPrice(it.product!.price * it.quantity, it.product?.currency) }}</span>
          </li>
        </ul>
        <div class="row">
          <span>{{ t('cart.subtotal') }}</span>
          <b>{{ formatPrice(cart.totalAmount, cart.items[0]?.product?.currency) }}</b>
        </div>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.checkout {
  padding-top: 32px;
  max-width: 900px;
}
.checkout h1 {
  font-size: 24px;
  color: #111827;
  margin-bottom: 20px;
}
.layout {
  display: grid;
  grid-template-columns: 1fr 300px;
  gap: 24px;
  align-items: start;
}
.form {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.06);
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.form label {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 14px;
  color: #374151;
}
.form input,
.form textarea {
  padding: 10px 12px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  font-size: 14px;
  font-family: inherit;
  outline: none;
}
.form input:focus,
.form textarea:focus {
  border-color: #111827;
}
.btn {
  background: #111827;
  color: #fff;
  border: none;
  padding: 12px 18px;
  border-radius: 8px;
  cursor: pointer;
  font-size: 15px;
}
.btn:disabled {
  opacity: 0.6;
  cursor: default;
}
.link {
  text-align: center;
  color: #6b7280;
  font-size: 13px;
  text-decoration: none;
}
.err {
  color: #ef4444;
  font-size: 13px;
}
.summary {
  background: #fff;
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.06);
}
.summary h3 {
  margin: 0 0 12px;
  font-size: 16px;
}
.summary ul {
  list-style: none;
  margin: 0 0 12px;
  padding: 0;
}
.summary li {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  padding: 6px 0;
  font-size: 13px;
  color: #374151;
  border-bottom: 1px solid #f0f0f0;
}
.summary .row {
  display: flex;
  justify-content: space-between;
  font-size: 15px;
}
.empty {
  text-align: center;
  padding: 60px 0;
  color: #6b7280;
}
@media (max-width: 760px) {
  .layout {
    grid-template-columns: 1fr;
  }
}
</style>

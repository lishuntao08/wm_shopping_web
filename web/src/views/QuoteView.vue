<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useInquiryStore } from '../stores/inquiry'
import { formatPrice } from '../utils/currency'

const { t } = useI18n()
const inquiry = useInquiryStore()
const email = ref('')
const note = ref('')
const submitting = ref(false)
const sent = ref(false)
const err = ref('')

function priceLabel(p: { currency: string; price: number }) {
  return formatPrice(p.price, p.currency)
}

async function submit() {
  err.value = ''
  if (!email.value.trim() || !inquiry.items.length) {
    err.value = t('quote.error')
    return
  }
  submitting.value = true
  try {
    await inquiry.submit(email.value.trim(), note.value.trim())
    sent.value = true
  } catch {
    err.value = t('quote.error')
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="container quote">
    <h1>{{ t('quote.title') }}</h1>
    <p class="intro">{{ t('quote.intro') }}</p>

    <div v-if="sent" class="ok">
      <div class="check">✓</div>
      <p>{{ t('quote.success') }}</p>
      <RouterLink class="btn" to="/">{{ t('checkoutSuccess.home') }}</RouterLink>
    </div>

    <div v-else-if="!inquiry.items.length" class="empty">
      <p>{{ t('quote.empty') }}</p>
      <RouterLink class="btn" to="/category/all">{{ t('cart.emptyCta') }}</RouterLink>
    </div>

    <div v-else class="layout">
      <ul class="list">
        <li v-for="p in inquiry.items" :key="p.id">
          <img :src="p.image" :alt="p.name" />
          <div class="meta">
            <span class="nm">{{ p.name }}</span>
            <span class="pr">{{ priceLabel(p) }}</span>
          </div>
          <button class="rm" @click="inquiry.remove(p.id)">{{ t('cart.remove') }}</button>
        </li>
      </ul>

      <form class="form" @submit.prevent="submit">
        <label>{{ t('quote.email') }}<input v-model="email" type="email" required /></label>
        <label>
          {{ t('quote.note') }}
          <textarea v-model="note" :placeholder="t('quote.notePlaceholder')" rows="3"></textarea>
        </label>
        <p v-if="err" class="err">{{ err }}</p>
        <button class="btn" type="submit" :disabled="submitting">
          {{ submitting ? t('quote.submitting') : t('quote.submit') }}
        </button>
      </form>
    </div>
  </div>
</template>

<style scoped>
.quote {
  padding-top: 32px;
  max-width: 760px;
}
.quote h1 {
  font-size: 24px;
  color: #111827;
  margin-bottom: 8px;
}
.intro {
  color: #6b7280;
  font-size: 14px;
  margin-bottom: 20px;
}
.layout {
  display: grid;
  grid-template-columns: 1fr 300px;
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
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  border-bottom: 1px solid #f0f0f0;
}
.list img {
  width: 56px;
  height: 56px;
  object-fit: cover;
  border-radius: 8px;
  background: #f3f4f6;
}
.meta {
  flex: 1;
  display: flex;
  flex-direction: column;
}
.nm {
  font-weight: 600;
  font-size: 14px;
}
.pr {
  color: #e11d48;
  font-size: 13px;
}
.rm {
  border: none;
  background: transparent;
  color: #ef4444;
  cursor: pointer;
  font-size: 13px;
}
.form {
  background: #fff;
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.06);
  display: flex;
  flex-direction: column;
  gap: 14px;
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
  font-size:14px;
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
  text-align: center;
  text-decoration: none;
}
.btn:disabled {
  opacity: 0.6;
}
.err {
  color: #ef4444;
  font-size: 13px;
}
.empty,
.ok {
  text-align: center;
  background: #fff;
  border-radius: 12px;
  padding: 40px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.06);
}
.ok .check,
.empty .check {
  width: 56px;
  height: 56px;
  margin: 0 auto 14px;
  border-radius: 50%;
  background: #16a34a;
  color: #fff;
  font-size: 30px;
  line-height: 56px;
}
.ok p {
  color: #16a34a;
  font-weight: 600;
  margin-bottom: 16px;
}
@media (max-width: 760px) {
  .layout {
    grid-template-columns: 1fr;
  }
}
</style>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { submitContact } from '../api/store'

const { t } = useI18n()
const name = ref('')
const email = ref('')
const subject = ref('')
const message = ref('')
const sending = ref(false)
const sent = ref(false)
const err = ref('')

async function send() {
  err.value = ''
  if (!name.value.trim() || !email.value.trim() || !message.value.trim()) {
    err.value = t('contact.error')
    return
  }
  sending.value = true
  try {
    await submitContact({
      name: name.value.trim(),
      email: email.value.trim(),
      subject: subject.value.trim() || undefined,
      message: message.value.trim(),
    })
    sent.value = true
  } catch {
    err.value = t('contact.error')
  } finally {
    sending.value = false
  }
}
</script>

<template>
  <div class="container contact">
    <h1>{{ t('contact.title') }}</h1>
    <p class="intro">{{ t('contact.intro') }}</p>

    <div v-if="sent" class="ok">
      <div class="check">✓</div>
      <p>{{ t('contact.success') }}</p>
    </div>

    <form v-else class="form" @submit.prevent="send">
      <label>{{ t('contact.name') }}<input v-model="name" required /></label>
      <label>{{ t('contact.email') }}<input v-model="email" type="email" required /></label>
      <label>{{ t('contact.subject') }}<input v-model="subject" /></label>
      <label>{{ t('contact.message') }}<textarea v-model="message" rows="5" required></textarea></label>
      <p v-if="err" class="err">{{ err }}</p>
      <button class="btn" type="submit" :disabled="sending">
        {{ sending ? t('contact.sending') : t('contact.send') }}
      </button>
    </form>
  </div>
</template>

<style scoped>
.contact {
  padding-top: 32px;
  max-width: 600px;
}
.contact h1 {
  font-size: 24px;
  color: #111827;
  margin-bottom: 8px;
}
.intro {
  color: #6b7280;
  font-size: 14px;
  margin-bottom: 20px;
}
.form {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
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
}
.err {
  color: #ef4444;
  font-size: 13px;
}
.ok {
  text-align: center;
  background: #fff;
  border-radius: 12px;
  padding: 40px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.06);
}
.ok .check {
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
}
</style>

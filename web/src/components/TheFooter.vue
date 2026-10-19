<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
const { t } = useI18n()
</script>

<template>
  <footer class="ftr">
    <div class="container inner">
      <div class="col brand-col">
        <div class="brand">{{ t('brand') }}</div>
        <p class="note">{{ t('footer.note') }}</p>
      </div>
      <div class="col">
        <h4>{{ t('footer.about') }}</h4>
        <h4>{{ t('footer.shipping') }}</h4>
        <RouterLink class="lk" to="/shipping">{{ t('footer.shipping') }}</RouterLink>
        <RouterLink class="lk" to="/contact">{{ t('footer.contact') }}</RouterLink>
        <RouterLink class="lk" to="/privacy">{{ t('legal.privacy') }}</RouterLink>
        <RouterLink class="lk" to="/terms">{{ t('legal.terms') }}</RouterLink>
      </div>
    </div>
    <div class="container rights">{{ t('footer.rights') }}</div>
  </footer>
</template>

<style scoped>
.ftr {
  background: #111827;
  color: #cbd5e1;
  margin-top: 40px;
}
.inner {
  display: flex;
  justify-content: space-between;
  gap: 24px;
  padding-top: 32px;
  padding-bottom: 24px;
  flex-wrap: wrap;
}
.brand {
  font-weight: 800;
  font-size: 20px;
  color: #fff;
  margin-bottom: 8px;
}
.note {
  font-size: 13px;
  max-width: 360px;
  line-height: 1.6;
}
.col h4 {
  margin: 0 0 12px;
  color: #fff;
  font-size: 14px;
  font-weight: 600;
}
.col .lk {
  color: #cbd5e1;
  font-size: 14px;
  text-decoration: none;
  cursor: pointer;
}
.col .lk:hover {
  color: #fff;
}
.rights {
  border-top: 1px solid #1f2937;
  padding-top: 16px;
  padding-bottom: 24px;
  font-size: 13px;
  color: #94a3b8;
}
</style>

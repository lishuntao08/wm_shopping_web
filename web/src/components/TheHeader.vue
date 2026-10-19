<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import { useLocaleStore } from '../stores/locale'
import { useCartStore } from '../stores/cart'
import { useInquiryStore } from '../stores/inquiry'

const router = useRouter()
const { t } = useI18n()
const auth = useAuthStore()
const locale = useLocaleStore()
const cart = useCartStore()
const inquiry = useInquiryStore()

const keyword = ref('')

function onSearch() {
  const q = keyword.value.trim()
  if (q) router.push({ name: 'search', query: { q } })
}
// 语言切换：折叠下拉菜单（默认只显示当前语言，点击展开 EN/中文/DE/ES）
const langOpen = ref(false)
const langBtn = ref<HTMLElement | null>(null)
const langs = [
  { code: 'en', label: 'English' },
  { code: 'zh', label: '中文' },
  { code: 'de', label: 'Deutsch' },
  { code: 'es', label: 'Español' },
]
const currentLangLabel = computed(
  () => langs.find((l) => l.code === locale.current)?.label || 'English',
)
function toggleLang() {
  langOpen.value = !langOpen.value
}
function pickLang(code: string) {
  locale.setLocale(code)
  langOpen.value = false
}
function onClickOutside(e: MouseEvent) {
  if (langBtn.value && !langBtn.value.contains(e.target as Node)) {
    langOpen.value = false
  }
}
onMounted(() => document.addEventListener('click', onClickOutside))
onUnmounted(() => document.removeEventListener('click', onClickOutside))
function logout() {
  auth.logout()
}

// 购物车与登录态同步：登录后拉取、退出后清空
onMounted(() => cart.fetch())
watch(
  () => auth.token,
  () => cart.fetch(),
)
</script>

<template>
  <header class="hdr">
    <div class="inner container">
      <RouterLink to="/" class="brand">{{ t('brand') }}</RouterLink>

      <form class="search" @submit.prevent="onSearch">
        <input v-model="keyword" :placeholder="t('search.placeholder')" />
        <button type="submit">{{ t('search.button') }}</button>
      </form>

      <nav class="actions">
        <div class="lang" ref="langBtn">
          <button class="lang-toggle" @click="toggleLang">
            <span>{{ currentLangLabel }}</span>
            <span class="caret" :class="{ open: langOpen }">▾</span>
          </button>
          <div class="lang-menu" v-show="langOpen">
            <button
              v-for="l in langs"
              :key="l.code"
              :class="{ on: locale.current === l.code }"
              @click="pickLang(l.code)"
            >
              {{ l.label }}
            </button>
          </div>
        </div>

        <RouterLink class="icon" to="/quote">
          {{ t('nav.quote') }}
          <span v-if="inquiry.items.length" class="badge">{{ inquiry.items.length }}</span>
        </RouterLink>

        <RouterLink class="icon" to="/cart">
          {{ t('nav.cart') }}
          <span v-if="cart.totalCount" class="badge">{{ cart.totalCount }}</span>
        </RouterLink>

        <template v-if="auth.token">
          <RouterLink class="link" to="/account">{{ t('nav.account') }}</RouterLink>
          <RouterLink class="link" to="/orders">{{ t('nav.orders') }}</RouterLink>
          <button v-if="auth.isAdmin()" class="link" @click="router.push('/admin')">
            {{ t('nav.admin') }}
          </button>
          <button class="link" @click="logout">{{ t('nav.logout') }}</button>
        </template>
        <template v-else>
          <RouterLink class="link" to="/login">{{ t('nav.login') }}</RouterLink>
          <RouterLink class="link primary" to="/register">{{ t('nav.register') }}</RouterLink>
        </template>
      </nav>
    </div>
  </header>
</template>

<style scoped>
.hdr {
  position: sticky;
  top: 0;
  z-index: 50;
  background: #fff;
  border-bottom: 1px solid #eef0f3;
  box-shadow: 0 1px 6px rgba(0, 0, 0, 0.04);
}
.inner {
  display: flex;
  align-items: center;
  gap: 20px;
  height: 64px;
}
.brand {
  font-weight: 800;
  font-size: 22px;
  letter-spacing: 1px;
  color: #111827;
  text-decoration: none;
  white-space: nowrap;
}
.search {
  flex: 1;
  display: flex;
  max-width: 560px;
}
.search input {
  flex: 1;
  padding: 9px 14px;
  border: 1px solid #d1d5db;
  border-right: none;
  border-radius: 8px 0 0 8px;
  font-size: 14px;
  outline: none;
}
.search button {
  padding: 0 18px;
  border: none;
  background: #111827;
  color: #fff;
  border-radius: 0 8px 8px 0;
  cursor: pointer;
  font-size: 14px;
}
.actions {
  display: flex;
  align-items: center;
  gap: 10px;
  white-space: nowrap;
}
.lang {
  position: relative;
}
.lang-toggle {
  display: flex;
  align-items: center;
  gap: 6px;
  border: 1px solid #d1d5db;
  background: #fff;
  padding: 6px 10px;
  border-radius: 8px;
  cursor: pointer;
  font-size: 13px;
  color: #374151;
}
.caret {
  font-size: 10px;
  transition: transform 0.2s ease;
}
.caret.open {
  transform: rotate(180deg);
}
.lang-menu {
  position: absolute;
  top: calc(100% + 6px);
  right: 0;
  min-width: 124px;
  background: #fff;
  border: 1px solid #e5e7eb;
  border-radius: 10px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.1);
  padding: 6px;
  display: flex;
  flex-direction: column;
  gap: 2px;
  z-index: 60;
}
.lang-menu button {
  border: none;
  background: #fff;
  text-align: left;
  padding: 8px 10px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 13px;
  color: #374151;
}
.lang-menu button:hover {
  background: #f3f4f6;
}
.lang-menu button.on {
  background: #111827;
  color: #fff;
}
.icon {
  position: relative;
  border: 1px solid #d1d5db;
  background: #fff;
  padding: 6px 12px;
  border-radius: 8px;
  cursor: pointer;
  font-size: 13px;
  text-decoration: none;
  color: #374151;
}
.badge {
  position: absolute;
  top: -8px;
  right: -8px;
  background: #e11d48;
  color: #fff;
  border-radius: 999px;
  font-size: 11px;
  padding: 1px 6px;
}
.link {
  border: none;
  background: transparent;
  color: #374151;
  cursor: pointer;
  font-size: 14px;
  text-decoration: none;
}
.link.primary {
  background: #111827;
  color: #fff;
  padding: 7px 14px;
  border-radius: 8px;
}
</style>

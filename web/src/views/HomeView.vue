<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import { getHome } from '../api/catalog'
import type { HomeResponse } from '../types/catalog'
import { useSeo } from '../composables/useSeo'
import ProductCard from '../components/ProductCard.vue'
import CategoryCard from '../components/CategoryCard.vue'

const { t } = useI18n()
const { setSeo } = useSeo()
const home = ref<HomeResponse | null>(null)
const loading = ref(true)
const error = ref('')

onMounted(async () => {
  setSeo({ title: t('tagline'), description: t('home.heroSub'), ogImage: '/uploads/products/hero.png' })
  try {
    home.value = await getHome()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="container home">
    <section v-if="home" class="hero" :style="{ backgroundImage: `url(${home.banner})` }">
      <div class="hero-text">
        <h1>{{ t('home.heroTitle') }}</h1>
        <p>{{ t('home.heroSub') }}</p>
        <RouterLink to="/category/all" class="cta">{{ t('home.shopNow') }}</RouterLink>
      </div>
    </section>

    <p v-if="loading">{{ t('common.loading') }}</p>
    <p v-else-if="error" class="err">{{ error }}</p>

    <template v-if="home">
      <h2 class="sec-title">{{ t('home.categoriesTitle') }}</h2>
      <div class="cat-grid">
        <CategoryCard v-for="c in home.categories" :key="c.id" :category="c" />
      </div>

      <h2 class="sec-title">{{ t('home.featuredTitle') }}</h2>
      <div class="prod-grid">
        <ProductCard v-for="p in home.featured" :key="p.id" :product="p" />
      </div>

      <h2 class="sec-title">{{ t('home.newTitle') }}</h2>
      <div class="prod-grid">
        <ProductCard v-for="p in home.newArrivals" :key="p.id" :product="p" />
      </div>
    </template>
  </div>
</template>

<style scoped>
.home {
  padding-top: 16px;
}
.hero {
  border-radius: 16px;
  background-size: cover;
  background-position: center;
  min-height: 320px;
  display: flex;
  align-items: center;
  color: #fff;
  position: relative;
  overflow: hidden;
}
.hero::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(90deg, rgba(0, 0, 0, 0.55), rgba(0, 0, 0, 0.1));
}
.hero-text {
  position: relative;
  z-index: 1;
  padding: 32px 40px;
  max-width: 560px;
}
.hero-text h1 {
  font-size: 32px;
  margin: 0 0 12px;
  line-height: 1.2;
}
.hero-text p {
  font-size: 15px;
  margin: 0 0 20px;
  opacity: 0.92;
}
.cta {
  display: inline-block;
  background: #fff;
  color: #111827;
  font-weight: 700;
  padding: 12px 24px;
  border-radius: 10px;
  text-decoration: none;
}
.sec-title {
  font-size: 20px;
  margin: 36px 0 16px;
  color: #111827;
}
.cat-grid {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 14px;
}
.prod-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}
.err {
  color: #ef4444;
}
@media (max-width: 900px) {
  .cat-grid {
    grid-template-columns: repeat(3, 1fr);
  }
  .prod-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>

<script setup lang="ts">
import { RouterLink } from 'vue-router'
import type { Category } from '../types/catalog'

defineProps<{ category: Category }>()
</script>

<template>
  <RouterLink :to="`/category/${category.slug}`" class="cat">
    <img :src="category.image" :alt="category.name" loading="lazy" />
    <span>{{ category.name }}</span>
  </RouterLink>
</template>

<style scoped>
.cat {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  background: #fff;
  border-radius: 14px;
  padding: 16px;
  text-decoration: none;
  color: #1f2937;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.06);
  transition: transform 0.15s, box-shadow 0.15s;
}
.cat:hover {
  transform: translateY(-4px);
  box-shadow: 0 10px 24px rgba(0, 0, 0, 0.12);
}
.cat img {
  width: 100%;
  aspect-ratio: 1 / 1;
  object-fit: cover;
  border-radius: 10px;
  background: #f3f4f6;
}
.cat span {
  font-weight: 600;
  font-size: 14px;
}
</style>

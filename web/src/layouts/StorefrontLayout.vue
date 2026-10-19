<script setup lang="ts">
import TheHeader from '../components/TheHeader.vue'
import TheFooter from '../components/TheFooter.vue'
import ToastHost from '../components/ToastHost.vue'
</script>

<template>
  <TheHeader />
  <main class="main"><RouterView /></main>
  <TheFooter />
  <ToastHost />
</template>

<style scoped>
.main {
  min-height: calc(100vh - 200px);
  padding-top: 8px;
}
</style>

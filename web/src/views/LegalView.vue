<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSeo } from '../composables/useSeo'

const props = defineProps<{ type: 'privacy' | 'terms' }>()
const { t, locale } = useI18n()
const { setSeo } = useSeo()

const title = computed(() => t(props.type === 'privacy' ? 'legal.privacy' : 'legal.terms'))
const body = computed(() =>
  props.type === 'privacy' ? t('legal.privacyBody') : t('legal.termsBody'),
)

setSeo({ title: title.value })
</script>

<template>
  <div class="container legal">
    <h1>{{ title }}</h1>
    <article>
      <p v-for="(p, i) in body" :key="i">{{ p }}</p>
    </article>
    <p class="updated">{{ t('legal.updated') }}</p>
  </div>
</template>

<style scoped>
.legal {
  padding-top: 32px;
  max-width: 720px;
}
.legal h1 {
  font-size: 26px;
  color: #111827;
  margin-bottom: 18px;
}
.legal article p {
  color: #374151;
  line-height: 1.8;
  font-size: 15px;
  margin-bottom: 14px;
}
.updated {
  color: #9ca3af;
  font-size: 13px;
  margin-top: 18px;
}
</style>

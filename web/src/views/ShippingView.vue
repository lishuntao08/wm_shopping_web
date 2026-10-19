<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useSeo } from '../composables/useSeo'

const { t } = useI18n()
const { setSeo } = useSeo()

setSeo({
  title: t('shipping.title'),
  description: t('shipping.intro'),
})
</script>

<template>
  <div class="container legal">
    <h1>{{ t('shipping.title') }}</h1>
    <p class="intro">{{ t('shipping.intro') }}</p>

    <section>
      <h2>{{ t('shipping.deliveryTitle') }}</h2>
      <p>{{ t('shipping.deliveryBody') }}</p>
    </section>

    <section>
      <h2>{{ t('shipping.ratesTitle') }}</h2>
      <p>{{ t('shipping.ratesBody') }}</p>
      <ul>
        <li>{{ t('shipping.rateStandard') }}</li>
        <li>{{ t('shipping.rateExpress') }}</li>
        <li>{{ t('shipping.rateFree') }}</li>
      </ul>
    </section>

    <section>
      <h2>{{ t('shipping.trackingTitle') }}</h2>
      <p>{{ t('shipping.trackingBody') }}</p>
    </section>

    <section>
      <h2>{{ t('shipping.returnsTitle') }}</h2>
      <p>{{ t('shipping.returnsBody') }}</p>
    </section>

    <section>
      <h2>{{ t('shipping.countriesTitle') }}</h2>
      <p>{{ t('shipping.countriesBody') }}</p>
    </section>
  </div>
</template>

<style scoped>
.legal {
  max-width: 760px;
  padding-top: 32px;
  padding-bottom: 48px;
}
h1 {
  font-size: 28px;
  color: #111827;
  margin-bottom: 12px;
}
.intro {
  color: #4b5563;
  line-height: 1.7;
  margin-bottom: 24px;
}
section {
  margin-bottom: 24px;
}
h2 {
  font-size: 18px;
  color: #1f2937;
  margin-bottom: 8px;
}
p {
  color: #374151;
  line-height: 1.75;
  font-size: 14px;
}
ul {
  margin: 8px 0 0;
  padding-left: 20px;
  color: #374151;
  font-size: 14px;
  line-height: 1.8;
}
</style>

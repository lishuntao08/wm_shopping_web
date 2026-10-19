import { defineStore } from 'pinia'
import { ref } from 'vue'
import { i18n } from '../i18n'

const KEY = 'locale'

export const useLocaleStore = defineStore('locale', () => {
  const current = ref<string>(
    (typeof localStorage !== 'undefined' && localStorage.getItem(KEY)) ||
      i18n.global.locale.value ||
      'en',
  )

  function setLocale(l: string) {
    current.value = l
    i18n.global.locale.value = l as 'en' | 'zh' | 'de' | 'es'
    localStorage.setItem(KEY, l)
    if (typeof document !== 'undefined') {
      const map: Record<string, string> = { en: 'en', zh: 'zh-CN', de: 'de', es: 'es' }
      document.documentElement.lang = map[l] || 'en'
    }
  }

  return { current, setLocale }
})

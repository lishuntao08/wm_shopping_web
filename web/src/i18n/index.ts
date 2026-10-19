import { createI18n } from 'vue-i18n'
import en from './en'
import zh from './zh'
import de from './de'
import es from './es'

const saved =
  (typeof localStorage !== 'undefined' && localStorage.getItem('locale')) || 'en'

if (typeof document !== 'undefined') {
  const map: Record<string, string> = { en: 'en', zh: 'zh-CN', de: 'de', es: 'es' }
  document.documentElement.lang = map[saved] || 'en'
}

export const i18n = createI18n({
  legacy: false,
  locale: saved,
  fallbackLocale: 'en',
  messages: { en, zh, de, es },
})

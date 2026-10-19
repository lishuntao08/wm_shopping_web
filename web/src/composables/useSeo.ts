import { useI18n } from 'vue-i18n'

const SITE = 'LUMORA'
const DEFAULT_DESC = 'Global Goods, Delivered — curated home, electronics, fashion & lifestyle products.'

// 动态设置页面 <title>、description 与 Open Graph / Twitter 卡片，利于 SEO 与社交分享。
export function useSeo() {
  const { t, locale } = useI18n()

  function setSeo(opts: { title?: string; description?: string; ogImage?: string; url?: string } = {}) {
    const title = opts.title ? `${opts.title} · ${SITE}` : `${SITE} — ${t('tagline')}`
    const desc = opts.description || DEFAULT_DESC
    const ogImage = opts.ogImage || '/uploads/products/hero.png'
    const url = opts.url || window.location.href

    document.title = title

    const set = (selector: string, attr: 'content', value: string) => {
      let el = document.head.querySelector(selector) as HTMLElement | null
      if (!el) {
        el = document.createElement('meta')
        const m = selector.match(/name="([^"]+)"|property="([^"]+)"/)
        if (m) el.setAttribute(m[1] ? 'name' : 'property', m[1] || m[2]!)
        document.head.appendChild(el)
      }
      el.setAttribute(attr, value)
    }

    set('meta[name="description"]', 'content', desc)
    set('meta[property="og:title"]', 'content', title)
    set('meta[property="og:description"]', 'content', desc)
    set('meta[property="og:image"]', 'content', ogImage)
    set('meta[property="og:url"]', 'content', url)
    set('meta[property="og:type"]', 'content', 'website')
    set('meta[name="twitter:card"]', 'content', 'summary_large_image')
    set('meta[name="twitter:title"]', 'content', title)
    set('meta[name="twitter:description"]', 'content', desc)
    set('meta[name="twitter:image"]', 'content', ogImage)

    // 多语言 hreflang（简单版：声明 en/zh）
    const links = document.head.querySelectorAll('link[rel="alternate"]')
    links.forEach((l) => l.remove())
    ;['en', 'zh'].forEach((lng) => {
      const link = document.createElement('link')
      link.setAttribute('rel', 'alternate')
      link.setAttribute('hreflang', lng)
      link.setAttribute('href', `${window.location.origin}/?lang=${lng}`)
      document.head.appendChild(link)
    })
  }

  return { setSeo }
}

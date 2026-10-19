// 货币符号与格式化工具：商品支持多币种（USD/EUR/GBP/JPY/CNY 等），
// 前端统一用 formatPrice 显示「符号 + 千分位 + 小数位」，避免直接拼 currency 码。

const SYMBOLS: Record<string, string> = {
  USD: '$',
  EUR: '€',
  GBP: '£',
  JPY: '¥',
  CNY: '¥',
  CAD: 'C$',
  AUD: 'A$',
  CHF: 'Fr',
  KRW: '₩',
  INR: '₹',
  BRL: 'R$',
}

// 这些货币通常无小数位
const NO_DECIMALS = new Set(['JPY', 'KRW'])

export function currencySymbol(code?: string): string {
  const c = (code || 'USD').toUpperCase()
  return SYMBOLS[c] || `${c} `
}

export function formatPrice(price: number, currency?: string): string {
  const c = (currency || 'USD').toUpperCase()
  const decimals = NO_DECIMALS.has(c) ? 0 : 2
  const num = price.toLocaleString(undefined, {
    minimumFractionDigits: decimals,
    maximumFractionDigits: decimals,
  })
  return `${currencySymbol(c)}${num}`
}

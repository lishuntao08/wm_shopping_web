import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { Product } from '../types/catalog'
import { createInquiry } from '../api/store'
import type { InquiryItem } from '../types/store'

// 询盘/报价单：本地草稿（用户挑选的商品），提交时落库到后端 inquiries 表。
// 不强制登录——属于留资/lead 类操作，按邮箱联系销售。
export const useInquiryStore = defineStore('inquiry', () => {
  const items = ref<Product[]>([])

  function has(id: number) {
    return items.value.some((p) => p.id === id)
  }

  function add(p: Product) {
    if (!has(p.id)) items.value.push(p)
  }

  function remove(id: number) {
    items.value = items.value.filter((p) => p.id !== id)
  }

  function clear() {
    items.value = []
  }

  async function submit(contactEmail: string, note = '') {
    if (!items.value.length) throw new Error('empty')
    const payload: InquiryItem[] = items.value.map((p) => ({
      productId: p.id,
      name: p.name,
      price: p.price,
      currency: p.currency,
      quantity: 1,
    }))
    await createInquiry({ contactEmail, note, items: payload })
    clear()
  }

  return { items, has, add, remove, clear, submit }
})

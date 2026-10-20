import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { Product } from '../types/catalog'
import {
  getCart,
  addToCart,
  updateCart,
  removeCartItem,
  clearCart,
} from '../api/store'

// 购物车：与后端账户绑定，需要登录态（组件内用 useAuthGate 拦截未登录加购）
export const useCartStore = defineStore('cart', () => {
  const items = ref<{ id: number; productId: number; quantity: number; product?: Product }[]>([])
  const totalCount = ref(0)
  const totalAmount = ref(0)
  const loading = ref(false)

  async function fetch() {
    const token = localStorage.getItem('user_token')
    if (!token) {
      items.value = []
      totalCount.value = 0
      totalAmount.value = 0
      return
    }
    loading.value = true
    try {
      const d = await getCart()
      items.value = d.items || []
      totalCount.value = d.totalCount || items.value.length
      totalAmount.value = d.totalAmount || 0
    } catch {
      // 401 等：保持空购物车
    } finally {
      loading.value = false
    }
  }

  async function add(product: Product, qty = 1, spec?: string) {
    await addToCart(product.id, qty, spec)
    await fetch()
  }

  async function setQty(id: number, qty: number) {
    await updateCart(id, qty)
    await fetch()
  }

  async function remove(id: number) {
    await removeCartItem(id)
    await fetch()
  }

  async function clear() {
    await clearCart()
    await fetch()
  }

  return { items, totalCount, totalAmount, loading, fetch, add, setQty, remove, clear }
})

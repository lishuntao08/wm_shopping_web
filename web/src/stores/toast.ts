import { defineStore } from 'pinia'
import { ref } from 'vue'

// 轻量全局 Toast：用于「请先登录」等即时提示
export const useToastStore = defineStore('toast', () => {
  const message = ref('')
  const visible = ref(false)
  let timer: ReturnType<typeof setTimeout> | null = null

  function show(msg: string, duration = 2200) {
    message.value = msg
    visible.value = true
    if (timer) clearTimeout(timer)
    timer = setTimeout(() => {
      visible.value = false
    }, duration)
  }

  return { message, visible, show }
})

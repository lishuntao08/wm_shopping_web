import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// 开发时把 /api 代理到 go-zero 后端，按路径前缀分流：
// 商品目录相关 → product-api(8889)，用户相关(/api/users) → user-api(8888)。
// 注意：具体前缀要写在兜底 '/api' 之前，Vite 按对象顺序取第一个匹配。
const product = {
  target: 'http://127.0.0.1:8889',
  changeOrigin: true,
}

export default defineConfig({
  plugins: [vue()],
  server: {
    host: true,
    port: 5173,
    proxy: {
      // 商品/交易/询盘/联系 等目录相关接口 → product-api(8889)
      '/api/admin': product,
      '/api/categories': product,
      '/api/home': product,
      '/api/products': product,
      '/api/cart': product,
      '/api/orders': product,
      '/api/inquiries': product,
      '/api/contact': product,
      // 用户相关(/api/users, /api/auth...) → user-api(8888)
      '/api': {
        target: 'http://127.0.0.1:8888',
        changeOrigin: true,
      },
    },
  },
})

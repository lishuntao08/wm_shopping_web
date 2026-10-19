import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  // 任何路由切换都滚动回顶部（二级页面打开时不再停留在上一页位置）
  scrollBehavior() {
    return { top: 0 }
  },
  routes: [
    { path: '/login', name: 'login', component: () => import('../views/LoginView.vue') },
    { path: '/register', name: 'register', component: () => import('../views/RegisterView.vue') },
    {
      path: '/',
      component: () => import('../layouts/StorefrontLayout.vue'),
      children: [
        { path: '', name: 'home', component: () => import('../views/HomeView.vue') },
        { path: 'category/:slug', name: 'category', component: () => import('../views/CategoryView.vue') },
        { path: 'product/:id', name: 'product', component: () => import('../views/ProductDetailView.vue') },
        { path: 'search', name: 'search', component: () => import('../views/SearchView.vue') },
        {
          path: 'cart',
          name: 'cart',
          component: () => import('../views/CartView.vue'),
          meta: { requiresAuth: true },
        },
        {
          path: 'checkout',
          name: 'checkout',
          component: () => import('../views/CheckoutView.vue'),
          meta: { requiresAuth: true },
        },
        {
          path: 'checkout/success',
          name: 'checkout-success',
          component: () => import('../views/CheckoutSuccessView.vue'),
        },
        { path: 'contact', name: 'contact', component: () => import('../views/ContactView.vue') },
        { path: 'shipping', name: 'shipping', component: () => import('../views/ShippingView.vue') },
        { path: 'quote', name: 'quote', component: () => import('../views/QuoteView.vue') },
        { path: 'privacy', name: 'privacy', component: () => import('../views/LegalView.vue'), props: { type: 'privacy' } },
        { path: 'terms', name: 'terms', component: () => import('../views/LegalView.vue'), props: { type: 'terms' } },
        {
          path: 'orders',
          name: 'orders',
          component: () => import('../views/OrdersView.vue'),
          meta: { requiresAuth: true },
        },
        {
          path: 'account',
          name: 'account',
          component: () => import('../views/AccountView.vue'),
          meta: { requiresAuth: true },
        },
        {
          path: 'users',
          name: 'users',
          component: () => import('../views/UserManageView.vue'),
          meta: { requiresAuth: true, requiresAdmin: true },
        },
      ],
    },
    {
      path: '/admin',
      component: () => import('../layouts/AdminLayout.vue'),
      meta: { requiresAuth: true, requiresAdmin: true },
      children: [
        { path: '', redirect: { name: 'admin-categories' } },
        {
          path: 'categories',
          name: 'admin-categories',
          component: () => import('../views/admin/AdminCategories.vue'),
        },
        {
          path: 'products',
          name: 'admin-products',
          component: () => import('../views/admin/AdminProducts.vue'),
        },
      ],
    },
  ],
})

router.beforeEach((to) => {
  const token = localStorage.getItem('user_token')
  const role = localStorage.getItem('user_role') || ''

  if (to.meta.requiresAuth && !token) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (to.meta.requiresAdmin && role !== 'admin') {
    return token ? { name: 'home' } : { name: 'login' }
  }
  if ((to.name === 'login' || to.name === 'register') && token) {
    return { name: 'home' }
  }
})

export default router

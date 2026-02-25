import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    name: 'home',
    component: () => import('@/pages/HomePage.vue'),
    meta: {
      title: 'ХозТовары — главная',
      description: 'Интернет-магазин хозяйственных товаров. Доставка по всему городу.'
    }
  },
  {
    path: '/catalog',
    name: 'catalog',
    component: () => import('@/pages/CatalogPage.vue'),
    meta: {
      title: 'Каталог товаров — ХозТовары',
      description: 'Полный каталог хозяйственных товаров с фильтрами и поиском.'
    }
  },
  {
    path: '/catalog/:id',
    name: 'product',
    component: () => import('@/pages/ProductPage.vue'),
    meta: {
      title: 'Товар — ХозТовары'
    }
  },
  {
    path: '/cart',
    name: 'cart',
    component: () => import('@/pages/CartPage.vue'),
    meta: {
      title: 'Корзина — ХозТовары'
    }
  },
  {
    path: '/order-success',
    name: 'order-success',
    component: () => import('@/pages/OrderSuccessPage.vue'),
    meta: {
      title: 'Заказ оформлен — ХозТовары'
    }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior() {
    return { top: 0 }
  }
})

// Update document title and meta description on each navigation
router.afterEach((to) => {
  document.title = to.meta.title || 'ХозТовары'
  const metaDesc = document.querySelector('meta[name="description"]')
  if (metaDesc && to.meta.description) {
    metaDesc.setAttribute('content', to.meta.description)
  }
})

export default router

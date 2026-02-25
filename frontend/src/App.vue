<template>
  <div id="app-root">
    <Header @open-cart="cartOpen = true" />

    <!-- Stale data warning banner -->
    <Transition name="fade">
      <div v-if="productStore.staleData" class="stale-banner">
        ⚠️ Данные могут быть устаревшими — сервис поставщика временно недоступен
      </div>
    </Transition>

    <main class="app-main">
      <RouterView />
    </main>

    <CartDrawer :is-open="cartOpen" @close="cartOpen = false" />

    <ProductModal
      :product="productStore.selectedProduct"
      @close="productStore.selectedProduct = null"
      @add-to-cart="onAddToCart"
    />

    <ToastNotification ref="toast" />
  </div>
</template>

<script setup>
import { ref, provide, onMounted } from 'vue'
import { RouterView } from 'vue-router'
import Header from '@/components/Header.vue'
import CartDrawer from '@/components/CartDrawer.vue'
import ProductModal from '@/components/ProductModal.vue'
import ToastNotification from '@/components/ToastNotification.vue'
import { useProductStore } from '@/stores/useProductStore.js'

const productStore = useProductStore()
const cartOpen = ref(false)
const toast = ref(null)

// Provide toast globally so child components can inject it
provide('toast', {
  success: (msg) => toast.value?.addToast(msg, 'success'),
  error:   (msg) => toast.value?.addToast(msg, 'error'),
  warning: (msg) => toast.value?.addToast(msg, 'warning')
})

// Expose selectedProduct on the store so ProductCard/etc can open the modal
productStore.selectedProduct = null

function onAddToCart(product) {
  toast.value?.addToast(`«${product.name}» добавлен в корзину`, 'success')
}

onMounted(() => {
  // Load categories on app start so sidebar is populated
  productStore.loadCategories()
})
</script>

<style>
.app-main {
  min-height: calc(100vh - 64px);
}

.stale-banner {
  background: #fff8e1;
  color: #b45309;
  text-align: center;
  padding: 8px 20px;
  font-size: 0.88rem;
  font-weight: 500;
  border-bottom: 1px solid #f6d860;
}

.fade-enter-active,
.fade-leave-active { transition: opacity 0.3s ease; }
.fade-enter-from,
.fade-leave-to { opacity: 0; }
</style>

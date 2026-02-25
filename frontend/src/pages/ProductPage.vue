<template>
  <div class="container product-page">
    <!-- Breadcrumb -->
    <nav class="product-page__breadcrumb">
      <RouterLink to="/">Главная</RouterLink>
      <span>›</span>
      <RouterLink to="/catalog">Каталог</RouterLink>
      <span>›</span>
      <span>{{ product?.name || 'Загрузка...' }}</span>
    </nav>

    <!-- Loading state -->
    <div v-if="loading" class="product-page__layout">
      <div class="skeleton product-page__image-skeleton" />
      <div class="product-page__details">
        <div class="skeleton" style="height:28px; width:70%; margin-bottom:16px" />
        <div class="skeleton" style="height:20px; width:40%; margin-bottom:12px" />
        <div class="skeleton" style="height:36px; width:50%; margin-bottom:20px" />
        <div class="skeleton" style="height:80px; margin-bottom:20px" />
        <div class="skeleton" style="height:48px" />
      </div>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="product-page__error">
      {{ error }}
      <RouterLink to="/catalog" class="product-page__back-link">← В каталог</RouterLink>
    </div>

    <!-- Product -->
    <div v-else-if="product" class="product-page__layout">
      <div class="product-page__image-wrap">
        <img
          v-if="product.image_url"
          :src="product.image_url"
          :alt="product.name"
          class="product-page__image"
        />
        <div v-else class="product-page__image product-page__image--placeholder">📦</div>
      </div>

      <div class="product-page__details">
        <h1 class="product-page__title">{{ product.name }}</h1>
        <StockBadge :stock="product.stock" :unit="product.unit" />
        <p class="product-page__price">{{ formatPrice(product.price) }} ₽</p>

        <p v-if="product.description" class="product-page__desc">{{ product.description }}</p>

        <div v-if="product.unit" class="product-page__meta">
          <span class="product-page__meta-key">Единица измерения:</span>
          <span>{{ product.unit }}</span>
        </div>

        <!-- Cart control -->
        <div v-if="inCartQty > 0" class="product-page__qty">
          <button class="product-page__qty-btn" @click="decrement">−</button>
          <span class="product-page__qty-val">{{ inCartQty }}</span>
          <button class="product-page__qty-btn" @click="increment" :disabled="inCartQty >= product.stock">+</button>
        </div>

        <button
          v-else
          class="product-page__add-btn"
          :disabled="!product.in_stock"
          @click="addToCart"
        >
          {{ product.in_stock ? '🛒 В корзину' : 'Нет в наличии' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, inject, onMounted } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import StockBadge from '@/components/StockBadge.vue'
import { fetchProduct } from '@/api/products.js'
import { useCartStore } from '@/stores/useCartStore.js'

const route = useRoute()
const cartStore = useCartStore()
const toast = inject('toast')

const product = ref(null)
const loading = ref(true)
const error = ref(null)

const inCartQty = computed(() =>
  product.value ? cartStore.quantityOf(product.value.id) : 0
)

function addToCart() {
  if (!product.value) return
  cartStore.addItem(product.value)
  toast?.success(`«${product.value.name}» добавлен в корзину`)
}

function increment() {
  cartStore.setQuantity(product.value.id, inCartQty.value + 1)
}

function decrement() {
  cartStore.setQuantity(product.value.id, inCartQty.value - 1)
}

function formatPrice(price) {
  return new Intl.NumberFormat('ru-RU').format(price)
}

onMounted(async () => {
  try {
    product.value = await fetchProduct(route.params.id)
    document.title = `${product.value.name} — ХозТовары`
  } catch {
    error.value = 'Товар не найден'
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.product-page {
  padding-top: 28px;
  padding-bottom: 48px;
}

.product-page__breadcrumb {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 0.85rem;
  color: var(--color-text-muted);
  margin-bottom: 24px;
  flex-wrap: wrap;
}

.product-page__breadcrumb a { color: var(--color-text-muted); }
.product-page__breadcrumb a:hover { color: var(--color-accent); }

.product-page__layout {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 40px;
  align-items: start;
}

.product-page__image-skeleton {
  aspect-ratio: 1;
  border-radius: 12px;
}

.product-page__image-wrap {
  border-radius: 12px;
  overflow: hidden;
  aspect-ratio: 1;
  background: var(--color-bg-light);
}

.product-page__image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.product-page__image--placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 6rem;
}

.product-page__details {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.product-page__title {
  font-size: 1.6rem;
  font-weight: 700;
  margin: 0;
  line-height: 1.3;
}

.product-page__price {
  font-size: 2rem;
  font-weight: 700;
  color: var(--color-accent);
  margin: 0;
}

.product-page__desc {
  font-size: 0.95rem;
  color: var(--color-text-muted);
  line-height: 1.6;
  margin: 0;
}

.product-page__meta {
  font-size: 0.9rem;
  color: var(--color-text-muted);
  display: flex;
  gap: 8px;
}

.product-page__meta-key { font-weight: 600; }

.product-page__add-btn {
  padding: 14px 24px;
  background: var(--color-accent);
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 1.05rem;
  font-weight: 700;
  cursor: pointer;
  transition: background 0.2s;
  align-self: flex-start;
}

.product-page__add-btn:hover:not(:disabled) { background: var(--color-accent-dark); }
.product-page__add-btn:disabled {
  background: var(--color-border);
  color: var(--color-text-muted);
  cursor: not-allowed;
}

.product-page__qty {
  display: flex;
  align-items: center;
  width: fit-content;
  border: 2px solid var(--color-accent);
  border-radius: 8px;
  overflow: hidden;
}

.product-page__qty-btn {
  width: 48px;
  height: 48px;
  background: none;
  border: none;
  font-size: 1.3rem;
  font-weight: 700;
  color: var(--color-accent);
  cursor: pointer;
  transition: background 0.15s;
}

.product-page__qty-btn:hover:not(:disabled) { background: var(--color-accent-light); }
.product-page__qty-btn:disabled { opacity: 0.4; cursor: not-allowed; }

.product-page__qty-val {
  padding: 0 20px;
  font-weight: 700;
  font-size: 1.1rem;
}

.product-page__error {
  padding: 60px;
  text-align: center;
  color: #c0392b;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
}

.product-page__back-link {
  color: var(--color-accent);
  font-weight: 600;
}

@media (max-width: 768px) {
  .product-page__layout { grid-template-columns: 1fr; }
  .product-page__title { font-size: 1.3rem; }
}
</style>

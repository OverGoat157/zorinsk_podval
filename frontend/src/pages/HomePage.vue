<template>
  <div class="home">
    <!-- Hero section -->
    <section class="hero">
      <div class="hero__inner container">
        <h1 class="hero__title">Хозяйственные товары<br>с доставкой</h1>
        <p class="hero__subtitle">
          Широкий ассортимент товаров для дома, дачи и офиса.
          Всегда свежие остатки на складе.
        </p>
        <RouterLink to="/catalog" class="hero__btn">Перейти в каталог</RouterLink>
      </div>
    </section>

    <!-- Featured categories -->
    <section class="home__categories container">
      <h2 class="home__section-title">Категории</h2>
      <div class="home__cat-grid">
        <RouterLink
          v-for="cat in featuredCats"
          :key="cat.id"
          :to="`/catalog?category=${cat.id}`"
          class="home__cat-card"
        >
          <span class="home__cat-icon">{{ cat.icon }}</span>
          <span class="home__cat-name">{{ cat.name }}</span>
        </RouterLink>
      </div>
    </section>

    <!-- Latest / featured products -->
    <section class="home__products container">
      <h2 class="home__section-title">Товары</h2>

      <div v-if="productStore.loading" class="product-grid">
        <div v-for="i in 8" :key="i" class="skeleton-card">
          <div class="skeleton skeleton-card__image" />
          <div class="skeleton-card__body">
            <div class="skeleton skeleton-card__title" />
            <div class="skeleton skeleton-card__badge" />
            <div class="skeleton skeleton-card__price" />
            <div class="skeleton skeleton-card__btn" />
          </div>
        </div>
      </div>

      <div v-else-if="productStore.error" class="home__error">
        {{ productStore.error }}
      </div>

      <div v-else class="product-grid">
        <ProductCard
          v-for="product in productStore.products.slice(0, 8)"
          :key="product.id"
          :product="product"
          @open="openModal"
          @add-to-cart="onAddToCart"
        />
      </div>

      <div class="home__view-all">
        <RouterLink to="/catalog" class="home__view-all-btn">Смотреть все товары →</RouterLink>
      </div>
    </section>
  </div>
</template>

<script setup>
import { inject, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import ProductCard from '@/components/ProductCard.vue'
import { useProductStore } from '@/stores/useProductStore.js'

const productStore = useProductStore()
const toast = inject('toast')

const featuredCats = [
  { id: 'cleaning', name: 'Уборка', icon: '🧹' },
  { id: 'tools',    name: 'Инструменты', icon: '🔧' },
  { id: 'garden',   name: 'Сад и огород', icon: '🌱' },
  { id: 'hardware', name: 'Скобяные изделия', icon: '🔩' },
  { id: 'kitchen',  name: 'Кухня', icon: '🍳' },
  { id: 'safety',   name: 'Безопасность', icon: '🔒' }
]

function openModal(product) {
  productStore.selectedProduct = product
}

function onAddToCart(product) {
  toast?.success(`«${product.name}» добавлен в корзину`)
}

onMounted(() => {
  if (!productStore.products.length) {
    productStore.loadProducts()
  }
})
</script>

<style scoped>
/* Hero */
.hero {
  background: linear-gradient(135deg, #3d2b1f 0%, #7a4a28 60%, var(--color-accent) 100%);
  color: #fff;
  padding: 72px 20px;
}

.hero__inner { max-width: 600px; }

.hero__title {
  font-size: 2.4rem;
  font-weight: 800;
  line-height: 1.2;
  margin: 0 0 16px;
}

.hero__subtitle {
  font-size: 1.05rem;
  opacity: 0.88;
  margin: 0 0 28px;
  line-height: 1.6;
}

.hero__btn {
  display: inline-block;
  padding: 14px 28px;
  background: #fff;
  color: var(--color-accent);
  border-radius: 8px;
  font-size: 1rem;
  font-weight: 700;
  transition: transform 0.2s, box-shadow 0.2s;
}

.hero__btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 20px rgba(0,0,0,0.15);
}

/* Sections */
.home__categories,
.home__products {
  padding-top: 48px;
  padding-bottom: 48px;
}

.home__section-title {
  font-size: 1.4rem;
  font-weight: 700;
  margin: 0 0 24px;
}

/* Categories grid */
.home__cat-grid {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 12px;
}

.home__cat-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 18px 12px;
  background: #fff;
  border-radius: 12px;
  box-shadow: var(--shadow-card);
  transition: transform 0.2s, box-shadow 0.2s;
  cursor: pointer;
}

.home__cat-card:hover {
  transform: translateY(-3px);
  box-shadow: var(--shadow-card-hover);
}

.home__cat-icon { font-size: 2rem; }

.home__cat-name {
  font-size: 0.8rem;
  font-weight: 600;
  text-align: center;
  color: var(--color-text-muted);
}

/* View all */
.home__view-all {
  text-align: center;
  margin-top: 32px;
}

.home__view-all-btn {
  display: inline-block;
  padding: 12px 32px;
  border: 2px solid var(--color-accent);
  border-radius: 8px;
  color: var(--color-accent);
  font-weight: 700;
  transition: background 0.2s, color 0.2s;
}

.home__view-all-btn:hover {
  background: var(--color-accent);
  color: #fff;
}

.home__error {
  color: #c0392b;
  padding: 20px;
  text-align: center;
}

@media (max-width: 900px) {
  .home__cat-grid { grid-template-columns: repeat(3, 1fr); }
  .hero__title { font-size: 1.8rem; }
}

@media (max-width: 480px) {
  .home__cat-grid { grid-template-columns: repeat(2, 1fr); }
}
</style>

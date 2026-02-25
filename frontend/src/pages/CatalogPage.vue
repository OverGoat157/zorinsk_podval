<template>
  <div>
    <div class="catalog-layout">
      <CategorySidebar />

      <div class="catalog__main">
        <!-- Toolbar row: results count + sort -->
        <div class="catalog__toolbar">
          <p class="catalog__count">
            <template v-if="!productStore.loading">
              {{ productStore.total }} товаров
            </template>
          </p>
        </div>

        <!-- Skeleton while loading -->
        <div v-if="productStore.loading" class="product-grid">
          <div v-for="i in 12" :key="i" class="skeleton-card">
            <div class="skeleton skeleton-card__image" />
            <div class="skeleton-card__body">
              <div class="skeleton skeleton-card__title" />
              <div class="skeleton skeleton-card__badge" />
              <div class="skeleton skeleton-card__price" />
              <div class="skeleton skeleton-card__btn" />
            </div>
          </div>
        </div>

        <!-- Error state -->
        <div v-else-if="productStore.error" class="catalog__error">
          {{ productStore.error }}
          <button class="catalog__retry-btn" @click="productStore.loadProducts()">Повторить</button>
        </div>

        <!-- Empty state -->
        <div v-else-if="!productStore.products.length" class="catalog__empty">
          <span class="catalog__empty-icon">🔍</span>
          <p>По вашему запросу ничего не найдено</p>
          <button class="catalog__reset-btn" @click="productStore.resetFilters()">Сбросить фильтры</button>
        </div>

        <!-- Products grid -->
        <div v-else class="product-grid">
          <ProductCard
            v-for="product in productStore.products"
            :key="product.id"
            :product="product"
            @open="openModal"
            @add-to-cart="onAddToCart"
          />
        </div>

        <!-- Pagination -->
        <nav v-if="productStore.totalPages > 1" class="pagination" aria-label="Страницы">
          <button
            class="pagination__btn"
            :disabled="productStore.page === 1"
            @click="productStore.setPage(productStore.page - 1)"
          >← Назад</button>

          <button
            v-for="p in visiblePages"
            :key="p"
            class="pagination__btn"
            :class="{ 'pagination__btn--active': p === productStore.page }"
            @click="productStore.setPage(p)"
          >{{ p }}</button>

          <button
            class="pagination__btn"
            :disabled="productStore.page === productStore.totalPages"
            @click="productStore.setPage(productStore.page + 1)"
          >Вперёд →</button>
        </nav>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, inject, onMounted } from 'vue'
import CategorySidebar from '@/components/CategorySidebar.vue'
import ProductCard from '@/components/ProductCard.vue'
import { useProductStore } from '@/stores/useProductStore.js'

const productStore = useProductStore()
const toast = inject('toast')

// Show at most 7 page buttons around the current page
const visiblePages = computed(() => {
  const total = productStore.totalPages
  const cur = productStore.page
  const delta = 3
  const pages = []
  for (let i = Math.max(1, cur - delta); i <= Math.min(total, cur + delta); i++) {
    pages.push(i)
  }
  return pages
})

function openModal(product) {
  productStore.selectedProduct = product
}

function onAddToCart(product) {
  toast?.success(`«${product.name}» добавлен в корзину`)
}

onMounted(() => {
  productStore.loadProducts()
})
</script>

<style scoped>
.catalog__main { flex: 1; min-width: 0; }

.catalog__toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.catalog__count {
  font-size: 0.9rem;
  color: var(--color-text-muted);
  margin: 0;
  min-height: 1.2em;
}

.catalog__error {
  padding: 40px;
  text-align: center;
  color: #c0392b;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
}

.catalog__retry-btn,
.catalog__reset-btn {
  padding: 10px 24px;
  background: var(--color-accent);
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 0.9rem;
  font-weight: 600;
  cursor: pointer;
}

.catalog__empty {
  padding: 60px 20px;
  text-align: center;
  color: var(--color-text-muted);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}

.catalog__empty-icon { font-size: 3rem; }
</style>

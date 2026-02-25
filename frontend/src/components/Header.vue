<template>
  <header class="header">
    <div class="header__inner container">
      <!-- Logo -->
      <RouterLink to="/" class="header__logo">
        <span class="header__logo-icon">🏪</span>
        <span class="header__logo-text">ХозТовары</span>
      </RouterLink>

      <!-- Search + Cart (right-aligned) -->
      <div class="header__right">
        <div class="header__search">
          <input
            v-model="searchInput"
            type="search"
            class="header__search-input"
            placeholder="Поиск товаров..."
            @input="onSearchInput"
          />
          <span class="header__search-icon">🔍</span>
        </div>

        <button class="header__cart-btn" @click="emit('open-cart')" aria-label="Открыть корзину">
          <span class="header__cart-icon">🛒</span>
          <span v-if="cartStore.itemCount > 0" class="header__cart-badge">
            {{ cartStore.itemCount }}
          </span>
          <span class="header__cart-label">Корзина</span>
        </button>
      </div>
    </div>
  </header>
</template>

<script setup>
import { ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useCartStore } from '@/stores/useCartStore.js'
import { useProductStore } from '@/stores/useProductStore.js'

const emit = defineEmits(['open-cart'])

const cartStore = useCartStore()
const productStore = useProductStore()

const searchInput = ref(productStore.filters.search)

// Debounced search — wait 300ms after the last keystroke before fetching
let debounceTimer = null
function onSearchInput() {
  clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    productStore.setFilter('search', searchInput.value)
  }, 300)
}

// Keep search input in sync when filters are reset externally
watch(() => productStore.filters.search, (val) => {
  if (val !== searchInput.value) searchInput.value = val
})
</script>

<style scoped>
.header {
  position: sticky;
  top: 0;
  z-index: 100;
  background: #fff;
  box-shadow: 0 2px 8px rgba(0,0,0,0.08);
}

.header__inner {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 14px 20px;
  max-width: 1280px;
  margin: 0 auto;
}

.header__logo {
  display: flex;
  align-items: center;
  gap: 8px;
  text-decoration: none;
  flex-shrink: 0;
}

.header__logo-icon { font-size: 1.5rem; }

.header__logo-text {
  font-size: 1.3rem;
  font-weight: 700;
  color: var(--color-accent);
  letter-spacing: -0.02em;
}

.header__right {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-left: auto;
}

.header__search {
  position: relative;
  width: 320px;
}

.header__search-input {
  width: 100%;
  padding: 10px 40px 10px 14px;
  border: 1.5px solid var(--color-border);
  border-radius: 8px;
  font-size: 0.95rem;
  background: var(--color-bg-light);
  transition: border-color 0.2s;
  box-sizing: border-box;
}

.header__search-input:focus {
  outline: none;
  border-color: var(--color-accent);
  background: #fff;
}

.header__search-icon {
  position: absolute;
  right: 12px;
  top: 50%;
  transform: translateY(-50%);
  pointer-events: none;
  font-size: 1rem;
}

.header__cart-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  position: relative;
  background: var(--color-accent);
  color: #fff;
  border: none;
  border-radius: 8px;
  padding: 10px 16px;
  font-size: 0.9rem;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.2s, transform 0.1s;
  flex-shrink: 0;
}

.header__cart-btn:hover { background: var(--color-accent-dark); }
.header__cart-btn:active { transform: scale(0.97); }

.header__cart-icon { font-size: 1.1rem; }

.header__cart-badge {
  position: absolute;
  top: -6px;
  right: -6px;
  background: #c0392b;
  color: #fff;
  font-size: 0.72rem;
  font-weight: 700;
  min-width: 18px;
  height: 18px;
  border-radius: 9px;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 4px;
}

@media (max-width: 600px) {
  .header__logo-text { display: none; }
  .header__cart-label { display: none; }
  .header__inner { gap: 10px; }
}
</style>

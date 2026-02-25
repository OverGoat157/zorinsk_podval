<template>
  <article class="product-card" @click="emit('open', product)">
    <!-- Product image -->
    <div class="product-card__image-wrap">
      <img
        v-if="product.image_url"
        :src="product.image_url"
        :alt="product.name"
        class="product-card__image"
        loading="lazy"
      />
      <div v-else class="product-card__image product-card__image--placeholder">
        <span>📦</span>
      </div>
    </div>

    <!-- Info -->
    <div class="product-card__body">
      <h3 class="product-card__name">{{ product.name }}</h3>

      <StockBadge :stock="product.stock" :unit="product.unit" />

      <p class="product-card__price">{{ formatPrice(product.price) }} ₽</p>

      <!-- Quantity counter if already in cart, otherwise "Add to cart" button -->
      <div v-if="inCartQty > 0" class="product-card__qty" @click.stop>
        <button class="product-card__qty-btn" @click="decrement" aria-label="Уменьшить">−</button>
        <span class="product-card__qty-value">{{ inCartQty }}</span>
        <button class="product-card__qty-btn" @click="increment" :disabled="inCartQty >= product.stock" aria-label="Увеличить">+</button>
      </div>

      <button
        v-else
        class="product-card__add-btn"
        :disabled="!product.in_stock"
        @click.stop="addToCart"
      >
        {{ product.in_stock ? 'В корзину' : 'Нет в наличии' }}
      </button>
    </div>
  </article>
</template>

<script setup>
import { computed } from 'vue'
import StockBadge from './StockBadge.vue'
import { useCartStore } from '@/stores/useCartStore.js'

const props = defineProps({
  product: { type: Object, required: true }
})

const emit = defineEmits(['open', 'add-to-cart'])

const cartStore = useCartStore()

const inCartQty = computed(() => cartStore.quantityOf(props.product.id))

function addToCart() {
  cartStore.addItem(props.product)
  emit('add-to-cart', props.product)
}

function increment() {
  cartStore.setQuantity(props.product.id, inCartQty.value + 1)
}

function decrement() {
  cartStore.setQuantity(props.product.id, inCartQty.value - 1)
}

function formatPrice(price) {
  return new Intl.NumberFormat('ru-RU').format(price)
}
</script>

<style scoped>
.product-card {
  background: #fff;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: var(--shadow-card);
  cursor: pointer;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  display: flex;
  flex-direction: column;
}

.product-card:hover {
  transform: translateY(-4px);
  box-shadow: var(--shadow-card-hover);
}

.product-card__image-wrap {
  aspect-ratio: 1;
  overflow: hidden;
  background: var(--color-bg-light);
}

.product-card__image {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.product-card:hover .product-card__image {
  transform: scale(1.04);
}

.product-card__image--placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 3rem;
}

.product-card__body {
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  flex: 1;
}

.product-card__name {
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--color-text);
  line-height: 1.35;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  margin: 0;
}

.product-card__price {
  font-size: 1.1rem;
  font-weight: 700;
  color: var(--color-accent);
  margin: 0;
}

.product-card__add-btn {
  margin-top: auto;
  width: 100%;
  padding: 9px 12px;
  background: var(--color-accent);
  color: #fff;
  border: none;
  border-radius: 7px;
  font-size: 0.9rem;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.2s;
}

.product-card__add-btn:hover:not(:disabled) { background: var(--color-accent-dark); }

.product-card__add-btn:disabled {
  background: var(--color-border);
  color: var(--color-text-muted);
  cursor: not-allowed;
}

/* In-cart quantity stepper */
.product-card__qty {
  margin-top: auto;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0;
  border: 1.5px solid var(--color-accent);
  border-radius: 7px;
  overflow: hidden;
}

.product-card__qty-btn {
  width: 36px;
  height: 36px;
  background: none;
  border: none;
  font-size: 1.1rem;
  font-weight: 700;
  color: var(--color-accent);
  cursor: pointer;
  transition: background 0.15s;
}

.product-card__qty-btn:hover:not(:disabled) { background: var(--color-accent-light); }
.product-card__qty-btn:disabled { opacity: 0.4; cursor: not-allowed; }

.product-card__qty-value {
  flex: 1;
  text-align: center;
  font-weight: 700;
  font-size: 0.95rem;
  color: var(--color-text);
}
</style>

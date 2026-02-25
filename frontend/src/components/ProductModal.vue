<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="product" class="modal-overlay" @click.self="emit('close')">
        <div class="modal" role="dialog" :aria-label="product.name">
          <button class="modal__close" @click="emit('close')" aria-label="Закрыть">✕</button>

          <div class="modal__content">
            <!-- Image -->
            <div class="modal__image-wrap">
              <img
                v-if="product.image_url"
                :src="product.image_url"
                :alt="product.name"
                class="modal__image"
              />
              <div v-else class="modal__image modal__image--placeholder">📦</div>
            </div>

            <!-- Details -->
            <div class="modal__details">
              <h2 class="modal__title">{{ product.name }}</h2>
              <StockBadge :stock="product.stock" :unit="product.unit" />

              <p class="modal__price">{{ formatPrice(product.price) }} ₽</p>

              <p v-if="product.description" class="modal__description">
                {{ product.description }}
              </p>

              <div class="modal__meta" v-if="product.unit">
                <span class="modal__meta-label">Единица:</span>
                <span>{{ product.unit }}</span>
              </div>

              <!-- Cart control -->
              <div v-if="inCartQty > 0" class="modal__qty">
                <button class="modal__qty-btn" @click="decrement">−</button>
                <span class="modal__qty-value">{{ inCartQty }}</span>
                <button class="modal__qty-btn" @click="increment" :disabled="inCartQty >= product.stock">+</button>
              </div>

              <button
                v-else
                class="modal__add-btn"
                :disabled="!product.in_stock"
                @click="addToCart"
              >
                {{ product.in_stock ? '🛒 В корзину' : 'Нет в наличии' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { computed } from 'vue'
import StockBadge from './StockBadge.vue'
import { useCartStore } from '@/stores/useCartStore.js'

const props = defineProps({
  product: { type: Object, default: null }
})
const emit = defineEmits(['close', 'add-to-cart'])

const cartStore = useCartStore()

const inCartQty = computed(() =>
  props.product ? cartStore.quantityOf(props.product.id) : 0
)

function addToCart() {
  if (!props.product) return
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
.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,0.45);
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}

.modal {
  background: #fff;
  border-radius: 14px;
  max-width: 780px;
  width: 100%;
  max-height: 90vh;
  overflow-y: auto;
  position: relative;
  box-shadow: 0 20px 60px rgba(0,0,0,0.2);
}

.modal__close {
  position: absolute;
  top: 14px;
  right: 14px;
  background: var(--color-bg-light);
  border: none;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  cursor: pointer;
  font-size: 0.85rem;
  z-index: 2;
  transition: background 0.2s;
  display: flex;
  align-items: center;
  justify-content: center;
}

.modal__close:hover { background: #e0e0e0; }

.modal__content {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0;
}

.modal__image-wrap {
  aspect-ratio: 1;
  overflow: hidden;
  border-radius: 14px 0 0 14px;
  background: var(--color-bg-light);
}

.modal__image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.modal__image--placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 5rem;
}

.modal__details {
  padding: 28px 24px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.modal__title {
  font-size: 1.2rem;
  font-weight: 700;
  color: var(--color-text);
  margin: 0;
  line-height: 1.3;
}

.modal__price {
  font-size: 1.5rem;
  font-weight: 700;
  color: var(--color-accent);
  margin: 0;
}

.modal__description {
  font-size: 0.9rem;
  color: var(--color-text-muted);
  line-height: 1.5;
  margin: 0;
}

.modal__meta {
  font-size: 0.85rem;
  color: var(--color-text-muted);
  display: flex;
  gap: 6px;
}

.modal__meta-label { font-weight: 600; }

.modal__add-btn {
  margin-top: auto;
  padding: 12px 20px;
  background: var(--color-accent);
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 1rem;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.2s;
}

.modal__add-btn:hover:not(:disabled) { background: var(--color-accent-dark); }
.modal__add-btn:disabled {
  background: var(--color-border);
  color: var(--color-text-muted);
  cursor: not-allowed;
}

.modal__qty {
  margin-top: auto;
  display: flex;
  align-items: center;
  gap: 0;
  border: 2px solid var(--color-accent);
  border-radius: 8px;
  overflow: hidden;
  width: fit-content;
}

.modal__qty-btn {
  width: 44px;
  height: 44px;
  background: none;
  border: none;
  font-size: 1.2rem;
  font-weight: 700;
  color: var(--color-accent);
  cursor: pointer;
  transition: background 0.15s;
}

.modal__qty-btn:hover:not(:disabled) { background: var(--color-accent-light); }
.modal__qty-btn:disabled { opacity: 0.4; cursor: not-allowed; }

.modal__qty-value {
  padding: 0 16px;
  font-weight: 700;
  font-size: 1.1rem;
}

/* Modal transitions */
.modal-enter-active,
.modal-leave-active { transition: opacity 0.25s ease; }
.modal-enter-active .modal,
.modal-leave-active .modal { transition: transform 0.25s ease; }
.modal-enter-from { opacity: 0; }
.modal-enter-from .modal { transform: scale(0.92); }
.modal-leave-to { opacity: 0; }
.modal-leave-to .modal { transform: scale(0.92); }

@media (max-width: 600px) {
  .modal__content { grid-template-columns: 1fr; }
  .modal__image-wrap { border-radius: 14px 14px 0 0; aspect-ratio: 16/9; }
}
</style>

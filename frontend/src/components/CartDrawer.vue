<template>
  <Teleport to="body">
    <Transition name="drawer-overlay">
      <div v-if="isOpen" class="drawer-overlay" @click.self="emit('close')" />
    </Transition>

    <Transition name="drawer">
      <aside v-if="isOpen" class="drawer" role="dialog" aria-label="Корзина">
        <div class="drawer__header">
          <h2 class="drawer__title">Корзина</h2>
          <button class="drawer__close" @click="emit('close')" aria-label="Закрыть">✕</button>
        </div>

        <!-- Empty state -->
        <div v-if="cartStore.isEmpty" class="drawer__empty">
          <span class="drawer__empty-icon">🛒</span>
          <p>Корзина пуста</p>
          <button class="drawer__catalog-btn" @click="goToCatalog">В каталог</button>
        </div>

        <!-- Items list -->
        <div v-else class="drawer__items">
          <div
            v-for="item in cartStore.items"
            :key="item.id"
            class="drawer__item"
          >
            <div class="drawer__item-image">
              <img v-if="item.imageURL" :src="item.imageURL" :alt="item.name" />
              <span v-else>📦</span>
            </div>

            <div class="drawer__item-info">
              <p class="drawer__item-name">{{ item.name }}</p>
              <p class="drawer__item-price">{{ formatPrice(item.price) }} ₽ / {{ item.unit }}</p>
            </div>

            <div class="drawer__item-controls">
              <div class="drawer__qty">
                <button class="drawer__qty-btn" @click="cartStore.setQuantity(item.id, item.quantity - 1)">−</button>
                <span class="drawer__qty-val">{{ item.quantity }}</span>
                <button class="drawer__qty-btn" @click="cartStore.setQuantity(item.id, item.quantity + 1)" :disabled="item.quantity >= item.stock">+</button>
              </div>
              <button class="drawer__remove-btn" @click="cartStore.removeItem(item.id)" aria-label="Удалить">✕</button>
            </div>
          </div>
        </div>

        <!-- Footer with total and checkout -->
        <div v-if="!cartStore.isEmpty" class="drawer__footer">
          <div class="drawer__total">
            <span>Итого:</span>
            <strong>{{ formatPrice(cartStore.total) }} ₽</strong>
          </div>
          <button class="drawer__checkout-btn" @click="checkout">Оформить заказ</button>
        </div>
      </aside>
    </Transition>
  </Teleport>
</template>

<script setup>
import { useCartStore } from '@/stores/useCartStore.js'
import { useRouter } from 'vue-router'

defineProps({ isOpen: Boolean })
const emit = defineEmits(['close'])

const cartStore = useCartStore()
const router = useRouter()

function formatPrice(price) {
  return new Intl.NumberFormat('ru-RU').format(price)
}

function goToCatalog() {
  emit('close')
  router.push('/catalog')
}

function checkout() {
  emit('close')
  router.push('/cart')
}
</script>

<style scoped>
.drawer-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,0.4);
  z-index: 200;
}

.drawer {
  position: fixed;
  top: 0;
  right: 0;
  width: 380px;
  max-width: 100vw;
  height: 100vh;
  background: #fff;
  z-index: 201;
  display: flex;
  flex-direction: column;
  box-shadow: -4px 0 24px rgba(0,0,0,0.12);
}

.drawer__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 18px 20px;
  border-bottom: 1px solid var(--color-border);
  flex-shrink: 0;
}

.drawer__title {
  font-size: 1.1rem;
  font-weight: 700;
  margin: 0;
}

.drawer__close {
  width: 32px;
  height: 32px;
  border: none;
  background: var(--color-bg-light);
  border-radius: 50%;
  cursor: pointer;
  font-size: 0.85rem;
  transition: background 0.2s;
  display: flex;
  align-items: center;
  justify-content: center;
}

.drawer__close:hover { background: #e0e0e0; }

.drawer__empty {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  color: var(--color-text-muted);
}

.drawer__empty-icon { font-size: 3.5rem; }

.drawer__catalog-btn {
  padding: 10px 24px;
  background: var(--color-accent);
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 0.9rem;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.2s;
}

.drawer__catalog-btn:hover { background: var(--color-accent-dark); }

.drawer__items {
  flex: 1;
  overflow-y: auto;
  padding: 12px 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.drawer__item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  background: var(--color-bg-light);
  border-radius: 8px;
}

.drawer__item-image {
  width: 52px;
  height: 52px;
  border-radius: 6px;
  overflow: hidden;
  flex-shrink: 0;
  background: #e8e8e8;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.5rem;
}

.drawer__item-image img { width: 100%; height: 100%; object-fit: cover; }

.drawer__item-info { flex: 1; min-width: 0; }

.drawer__item-name {
  font-size: 0.85rem;
  font-weight: 600;
  margin: 0 0 2px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.drawer__item-price {
  font-size: 0.8rem;
  color: var(--color-text-muted);
  margin: 0;
}

.drawer__item-controls {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.drawer__qty {
  display: flex;
  align-items: center;
  border: 1.5px solid var(--color-border);
  border-radius: 6px;
  overflow: hidden;
}

.drawer__qty-btn {
  width: 28px;
  height: 28px;
  background: none;
  border: none;
  font-size: 1rem;
  font-weight: 700;
  cursor: pointer;
  color: var(--color-text-muted);
  transition: background 0.15s;
}

.drawer__qty-btn:hover:not(:disabled) { background: var(--color-bg-light); color: var(--color-text); }
.drawer__qty-btn:disabled { opacity: 0.3; cursor: not-allowed; }

.drawer__qty-val {
  padding: 0 8px;
  font-size: 0.85rem;
  font-weight: 600;
}

.drawer__remove-btn {
  background: none;
  border: none;
  color: #ccc;
  font-size: 0.75rem;
  cursor: pointer;
  padding: 2px 4px;
  transition: color 0.2s;
  line-height: 1;
}

.drawer__remove-btn:hover { color: #c0392b; }

.drawer__footer {
  border-top: 1px solid var(--color-border);
  padding: 16px 20px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
  background: #fff;
}

.drawer__total {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 1rem;
}

.drawer__total strong {
  font-size: 1.2rem;
  color: var(--color-accent);
}

.drawer__checkout-btn {
  width: 100%;
  padding: 13px;
  background: var(--color-accent);
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 1rem;
  font-weight: 700;
  cursor: pointer;
  transition: background 0.2s;
}

.drawer__checkout-btn:hover { background: var(--color-accent-dark); }

/* Transitions */
.drawer-overlay-enter-active,
.drawer-overlay-leave-active { transition: opacity 0.25s ease; }
.drawer-overlay-enter-from,
.drawer-overlay-leave-to { opacity: 0; }

.drawer-enter-active,
.drawer-leave-active { transition: transform 0.3s ease; }
.drawer-enter-from,
.drawer-leave-to { transform: translateX(100%); }
</style>

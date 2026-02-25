<template>
  <div class="container cart-page">
    <h1 class="cart-page__title">Корзина</h1>

    <!-- Empty -->
    <div v-if="cartStore.isEmpty" class="cart-page__empty">
      <span class="cart-page__empty-icon">🛒</span>
      <p>В корзине пусто</p>
      <RouterLink to="/catalog" class="cart-page__catalog-btn">В каталог</RouterLink>
    </div>

    <div v-else class="cart-page__layout">
      <!-- Items -->
      <div class="cart-page__items">
        <div v-for="item in cartStore.items" :key="item.id" class="cart-item">
          <div class="cart-item__image">
            <img v-if="item.imageURL" :src="item.imageURL" :alt="item.name" />
            <span v-else>📦</span>
          </div>

          <div class="cart-item__info">
            <p class="cart-item__name">{{ item.name }}</p>
            <p class="cart-item__unit">{{ formatPrice(item.price) }} ₽ / {{ item.unit }}</p>
          </div>

          <div class="cart-item__qty">
            <button class="cart-item__qty-btn" @click="cartStore.setQuantity(item.id, item.quantity - 1)">−</button>
            <span class="cart-item__qty-val">{{ item.quantity }}</span>
            <button class="cart-item__qty-btn" @click="cartStore.setQuantity(item.id, item.quantity + 1)" :disabled="item.quantity >= item.stock">+</button>
          </div>

          <p class="cart-item__subtotal">{{ formatPrice(item.price * item.quantity) }} ₽</p>

          <button class="cart-item__remove" @click="cartStore.removeItem(item.id)" aria-label="Удалить">🗑</button>
        </div>
      </div>

      <!-- Order sidebar -->
      <aside class="cart-page__sidebar">
        <div class="cart-page__summary">
          <h2 class="cart-page__summary-title">Итог</h2>

          <div class="cart-page__summary-row">
            <span>Товаров:</span>
            <span>{{ cartStore.itemCount }} шт.</span>
          </div>
          <div class="cart-page__summary-row cart-page__summary-row--total">
            <span>Итого:</span>
            <strong>{{ formatPrice(cartStore.total) }} ₽</strong>
          </div>

          <OrderForm :submitting="submitting" @submit="handleOrder" />
        </div>
      </aside>
    </div>
  </div>
</template>

<script setup>
import { ref, inject } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import OrderForm from '@/components/OrderForm.vue'
import { useCartStore } from '@/stores/useCartStore.js'
import { createOrder } from '@/api/products.js'

const cartStore = useCartStore()
const router = useRouter()
const toast = inject('toast')

const submitting = ref(false)

function formatPrice(price) {
  return new Intl.NumberFormat('ru-RU').format(price)
}

async function handleOrder(formData) {
  submitting.value = true
  try {
    const orderPayload = {
      ...formData,
      items: cartStore.items.map(item => ({
        product_id:   item.id,
        product_name: item.name,
        price:        item.price,
        quantity:     item.quantity
      }))
    }

    const order = await createOrder(orderPayload)
    cartStore.clear()
    router.push({ name: 'order-success', query: { id: order.id } })
  } catch (e) {
    toast?.error('Не удалось оформить заказ. Попробуйте ещё раз.')
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.cart-page {
  padding-top: 32px;
  padding-bottom: 48px;
}

.cart-page__title {
  font-size: 1.6rem;
  font-weight: 700;
  margin: 0 0 24px;
}

.cart-page__empty {
  padding: 80px 20px;
  text-align: center;
  color: var(--color-text-muted);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
}

.cart-page__empty-icon { font-size: 4rem; }

.cart-page__catalog-btn {
  display: inline-block;
  padding: 12px 28px;
  background: var(--color-accent);
  color: #fff;
  border-radius: 8px;
  font-weight: 700;
  transition: background 0.2s;
}

.cart-page__catalog-btn:hover { background: var(--color-accent-dark); }

.cart-page__layout {
  display: grid;
  grid-template-columns: 1fr 380px;
  gap: 28px;
  align-items: start;
}

/* Cart items */
.cart-page__items {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.cart-item {
  display: grid;
  grid-template-columns: 64px 1fr auto auto auto;
  align-items: center;
  gap: 14px;
  background: #fff;
  border-radius: 10px;
  padding: 14px 16px;
  box-shadow: var(--shadow-card);
}

.cart-item__image {
  width: 64px;
  height: 64px;
  border-radius: 7px;
  overflow: hidden;
  background: var(--color-bg-light);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.8rem;
  flex-shrink: 0;
}

.cart-item__image img { width: 100%; height: 100%; object-fit: cover; }

.cart-item__name {
  font-size: 0.9rem;
  font-weight: 600;
  margin: 0 0 2px;
}

.cart-item__unit {
  font-size: 0.82rem;
  color: var(--color-text-muted);
  margin: 0;
}

.cart-item__qty {
  display: flex;
  align-items: center;
  border: 1.5px solid var(--color-border);
  border-radius: 7px;
  overflow: hidden;
}

.cart-item__qty-btn {
  width: 32px;
  height: 32px;
  background: none;
  border: none;
  font-size: 1rem;
  font-weight: 700;
  cursor: pointer;
  color: var(--color-text-muted);
  transition: background 0.15s;
}

.cart-item__qty-btn:hover:not(:disabled) { background: var(--color-bg-light); color: var(--color-text); }
.cart-item__qty-btn:disabled { opacity: 0.3; cursor: not-allowed; }

.cart-item__qty-val {
  padding: 0 10px;
  font-weight: 700;
  font-size: 0.9rem;
  min-width: 24px;
  text-align: center;
}

.cart-item__subtotal {
  font-size: 0.95rem;
  font-weight: 700;
  color: var(--color-accent);
  margin: 0;
  min-width: 80px;
  text-align: right;
}

.cart-item__remove {
  background: none;
  border: none;
  font-size: 1rem;
  cursor: pointer;
  opacity: 0.5;
  transition: opacity 0.2s;
  padding: 4px;
}

.cart-item__remove:hover { opacity: 1; }

/* Summary sidebar */
.cart-page__summary {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
  box-shadow: var(--shadow-card);
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.cart-page__summary-title {
  font-size: 1.1rem;
  font-weight: 700;
  margin: 0;
}

.cart-page__summary-row {
  display: flex;
  justify-content: space-between;
  font-size: 0.95rem;
  color: var(--color-text-muted);
  padding: 6px 0;
  border-bottom: 1px solid var(--color-bg-light);
}

.cart-page__summary-row--total {
  font-size: 1.05rem;
  font-weight: 700;
  color: var(--color-text);
  border-bottom: none;
}

.cart-page__summary-row--total strong {
  color: var(--color-accent);
  font-size: 1.2rem;
}

@media (max-width: 900px) {
  .cart-page__layout { grid-template-columns: 1fr; }
  .cart-item { grid-template-columns: 56px 1fr; grid-template-rows: auto auto; }
  .cart-item__qty { grid-column: 2; }
  .cart-item__subtotal { grid-column: 2; text-align: left; }
  .cart-item__remove { grid-column: 1 / -1; justify-self: end; }
}
</style>

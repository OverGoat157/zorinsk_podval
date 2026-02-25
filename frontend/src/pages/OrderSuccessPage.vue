<template>
  <div class="container success-page">
    <div class="success-card">
      <div class="success-card__icon">✅</div>
      <h1 class="success-card__title">Заказ оформлен!</h1>
      <p class="success-card__subtitle">
        Спасибо за покупку. Мы свяжемся с вами в ближайшее время для подтверждения.
      </p>

      <div v-if="orderId" class="success-card__order-id">
        <span class="success-card__order-label">Номер заказа</span>
        <strong class="success-card__order-number">{{ orderId }}</strong>
      </div>

      <div class="success-card__actions">
        <RouterLink to="/" class="success-card__btn success-card__btn--primary">
          На главную
        </RouterLink>
        <RouterLink to="/catalog" class="success-card__btn success-card__btn--outline">
          Продолжить покупки
        </RouterLink>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute, RouterLink } from 'vue-router'

const route = useRoute()
const orderId = computed(() => route.query.id)
</script>

<style scoped>
.success-page {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: calc(100vh - 64px);
  padding: 40px 20px;
}

.success-card {
  background: #fff;
  border-radius: 16px;
  padding: 48px 40px;
  max-width: 480px;
  width: 100%;
  text-align: center;
  box-shadow: var(--shadow-card-hover);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 20px;
}

.success-card__icon { font-size: 4rem; }

.success-card__title {
  font-size: 1.8rem;
  font-weight: 800;
  margin: 0;
  color: var(--color-text);
}

.success-card__subtitle {
  font-size: 1rem;
  color: var(--color-text-muted);
  margin: 0;
  line-height: 1.6;
}

.success-card__order-id {
  background: var(--color-bg-light);
  border-radius: 10px;
  padding: 14px 24px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  width: 100%;
}

.success-card__order-label {
  font-size: 0.78rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  font-weight: 600;
}

.success-card__order-number {
  font-size: 1.5rem;
  font-weight: 800;
  color: var(--color-accent);
  letter-spacing: 0.05em;
}

.success-card__actions {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  justify-content: center;
  width: 100%;
}

.success-card__btn {
  padding: 12px 24px;
  border-radius: 8px;
  font-size: 0.95rem;
  font-weight: 700;
  transition: background 0.2s, border-color 0.2s, transform 0.1s;
}

.success-card__btn:active { transform: scale(0.97); }

.success-card__btn--primary {
  background: var(--color-accent);
  color: #fff;
  border: 2px solid var(--color-accent);
}

.success-card__btn--primary:hover { background: var(--color-accent-dark); border-color: var(--color-accent-dark); }

.success-card__btn--outline {
  background: none;
  color: var(--color-accent);
  border: 2px solid var(--color-accent);
}

.success-card__btn--outline:hover {
  background: var(--color-accent-light);
}
</style>

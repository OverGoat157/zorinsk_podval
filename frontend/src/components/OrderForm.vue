<template>
  <form class="order-form" @submit.prevent="submitOrder" novalidate>
    <h2 class="order-form__title">Оформление заказа</h2>

    <div class="order-form__field">
      <label class="order-form__label" for="of-name">Имя *</label>
      <input
        id="of-name"
        v-model.trim="form.customer_name"
        type="text"
        class="order-form__input"
        :class="{ 'order-form__input--error': errors.customer_name }"
        placeholder="Введите ваше имя"
        required
        minlength="2"
      />
      <span v-if="errors.customer_name" class="order-form__error">{{ errors.customer_name }}</span>
    </div>

    <div class="order-form__field">
      <label class="order-form__label" for="of-phone">Телефон *</label>
      <input
        id="of-phone"
        v-model.trim="form.phone"
        type="tel"
        class="order-form__input"
        :class="{ 'order-form__input--error': errors.phone }"
        placeholder="+7 (999) 999-99-99"
        required
      />
      <span v-if="errors.phone" class="order-form__error">{{ errors.phone }}</span>
    </div>

    <!-- Delivery method -->
    <div class="order-form__field">
      <p class="order-form__label">Способ доставки *</p>
      <div class="order-form__radio-group">
        <label class="order-form__radio">
          <input v-model="form.delivery" type="radio" value="pickup" required />
          <span>Самовывоз</span>
        </label>
        <label class="order-form__radio">
          <input v-model="form.delivery" type="radio" value="courier" />
          <span>Курьер</span>
        </label>
      </div>
    </div>

    <!-- Address — shown only for courier -->
    <Transition name="fade">
      <div v-if="form.delivery === 'courier'" class="order-form__field">
        <label class="order-form__label" for="of-address">Адрес доставки *</label>
        <input
          id="of-address"
          v-model.trim="form.address"
          type="text"
          class="order-form__input"
          :class="{ 'order-form__input--error': errors.address }"
          placeholder="Город, улица, дом, квартира"
          :required="form.delivery === 'courier'"
        />
        <span v-if="errors.address" class="order-form__error">{{ errors.address }}</span>
      </div>
    </Transition>

    <div class="order-form__field">
      <label class="order-form__label" for="of-comment">Комментарий</label>
      <textarea
        id="of-comment"
        v-model.trim="form.comment"
        class="order-form__textarea"
        placeholder="Любые пожелания к заказу"
        rows="3"
      />
    </div>

    <button
      type="submit"
      class="order-form__submit-btn"
      :disabled="submitting"
    >
      <span v-if="submitting">Отправляем...</span>
      <span v-else>Оформить заказ</span>
    </button>
  </form>
</template>

<script setup>
import { reactive, ref } from 'vue'

const emit = defineEmits(['submit'])

const props = defineProps({
  submitting: { type: Boolean, default: false }
})

const form = reactive({
  customer_name: '',
  phone: '',
  delivery: 'pickup',
  address: '',
  comment: ''
})

const errors = reactive({})

function validate() {
  Object.keys(errors).forEach(k => delete errors[k])
  let valid = true

  if (!form.customer_name || form.customer_name.length < 2) {
    errors.customer_name = 'Введите имя (минимум 2 символа)'
    valid = false
  }

  const phoneClean = form.phone.replace(/\D/g, '')
  if (!phoneClean || phoneClean.length < 10) {
    errors.phone = 'Введите корректный номер телефона'
    valid = false
  }

  if (form.delivery === 'courier' && !form.address) {
    errors.address = 'Введите адрес доставки'
    valid = false
  }

  return valid
}

function submitOrder() {
  if (!validate()) return
  emit('submit', { ...form })
}
</script>

<style scoped>
.order-form {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.order-form__title {
  font-size: 1.2rem;
  font-weight: 700;
  margin: 0;
}

.order-form__field { display: flex; flex-direction: column; gap: 5px; }

.order-form__label {
  font-size: 0.88rem;
  font-weight: 600;
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.03em;
}

.order-form__input,
.order-form__textarea {
  padding: 11px 14px;
  border: 1.5px solid var(--color-border);
  border-radius: 8px;
  font-size: 0.95rem;
  background: #fff;
  transition: border-color 0.2s;
  font-family: inherit;
  width: 100%;
  box-sizing: border-box;
}

.order-form__input:focus,
.order-form__textarea:focus {
  outline: none;
  border-color: var(--color-accent);
}

.order-form__input--error { border-color: #c0392b; }

.order-form__error {
  font-size: 0.8rem;
  color: #c0392b;
}

.order-form__textarea { resize: vertical; }

.order-form__radio-group {
  display: flex;
  gap: 20px;
}

.order-form__radio {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 0.95rem;
  cursor: pointer;
}

.order-form__radio input { accent-color: var(--color-accent); width: 16px; height: 16px; }

.order-form__submit-btn {
  padding: 14px;
  background: var(--color-accent);
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 1rem;
  font-weight: 700;
  cursor: pointer;
  transition: background 0.2s;
}

.order-form__submit-btn:hover:not(:disabled) { background: var(--color-accent-dark); }

.order-form__submit-btn:disabled {
  background: var(--color-border);
  color: var(--color-text-muted);
  cursor: not-allowed;
}

.fade-enter-active,
.fade-leave-active { transition: opacity 0.2s, max-height 0.2s; max-height: 120px; overflow: hidden; }
.fade-enter-from,
.fade-leave-to { opacity: 0; max-height: 0; }
</style>

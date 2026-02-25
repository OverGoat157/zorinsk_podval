<template>
  <span class="stock-badge" :class="stock > 0 ? 'stock-badge--in' : 'stock-badge--out'">{{ label }}</span>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  stock: { type: Number, required: true },
  unit: { type: String, default: 'шт' }
})

const label = computed(() => {
  if (props.stock <= 0) return 'Нет в наличии'
  return `В наличии: ${props.stock} ${props.unit}.`
})
</script>

<style scoped>
.stock-badge {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 20px;
  font-size: 0.72rem;
  font-weight: 600;
  letter-spacing: 0.02em;
  white-space: nowrap;
}

.stock-badge--in {
  background: #e6f7ec;
  color: #1a7a3c;
}

.stock-badge--out {
  background: #fde8e8;
  color: #c0392b;
}
</style>

import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

const STORAGE_KEY = 'hozshop_cart'

/**
 * Cart store — persists to localStorage automatically.
 */
export const useCartStore = defineStore('cart', () => {
  // --- State ---
  const items = ref(loadFromStorage())

  // --- Getters ---
  const itemCount = computed(() =>
    items.value.reduce((sum, i) => sum + i.quantity, 0)
  )

  const total = computed(() =>
    items.value.reduce((sum, i) => sum + i.price * i.quantity, 0)
  )

  const isEmpty = computed(() => items.value.length === 0)

  // --- Actions ---

  /** Add a product to the cart or increment its quantity. */
  function addItem(product, qty = 1) {
    const existing = items.value.find(i => i.id === product.id)
    if (existing) {
      existing.quantity = Math.min(existing.quantity + qty, product.stock || 9999)
    } else {
      items.value.push({
        id: product.id,
        name: product.name,
        price: product.price,
        imageURL: product.image_url,
        unit: product.unit || 'шт',
        stock: product.stock,
        quantity: qty
      })
    }
    persist()
  }

  /** Set the quantity of a cart item. Removes it if qty ≤ 0. */
  function setQuantity(id, qty) {
    const idx = items.value.findIndex(i => i.id === id)
    if (idx === -1) return
    if (qty <= 0) {
      items.value.splice(idx, 1)
    } else {
      items.value[idx].quantity = qty
    }
    persist()
  }

  /** Remove an item from the cart. */
  function removeItem(id) {
    items.value = items.value.filter(i => i.id !== id)
    persist()
  }

  /** Empty the cart. */
  function clear() {
    items.value = []
    persist()
  }

  /** Return the quantity in cart for a given product ID (0 if not present). */
  function quantityOf(id) {
    return items.value.find(i => i.id === id)?.quantity ?? 0
  }

  // --- Persistence helpers ---
  function persist() {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(items.value))
  }

  return {
    items,
    itemCount,
    total,
    isEmpty,
    addItem,
    setQuantity,
    removeItem,
    clear,
    quantityOf
  }
})

function loadFromStorage() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? JSON.parse(raw) : []
  } catch {
    return []
  }
}

import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { fetchProducts, fetchCategories } from '@/api/products.js'

/**
 * Product store — manages catalog data, filters, and pagination.
 */
export const useProductStore = defineStore('products', () => {
  // --- State ---
  const products = ref([])
  const categories = ref([])
  const loading = ref(false)
  const loadingCategories = ref(false)
  const error = ref(null)
  const staleData = ref(false)

  // Pagination
  const page = ref(1)
  const perPage = ref(20)
  const total = ref(0)

  // Filters
  const filters = ref({
    search: '',
    category: '',
    inStock: false,
    minPrice: null,
    maxPrice: null
  })

  // --- Getters ---
  const totalPages = computed(() => Math.ceil(total.value / perPage.value))
  const hasMore = computed(() => page.value < totalPages.value)

  // --- Actions ---

  /** Load products from the backend applying current filters and page. */
  async function loadProducts(resetPage = false) {
    if (resetPage) page.value = 1
    loading.value = true
    error.value = null
    staleData.value = false
    try {
      const params = {
        page: page.value,
        per_page: perPage.value
      }
      if (filters.value.search) params.search = filters.value.search
      if (filters.value.category) params.category = filters.value.category
      if (filters.value.inStock) params.in_stock = true
      if (filters.value.minPrice) params.min_price = filters.value.minPrice
      if (filters.value.maxPrice) params.max_price = filters.value.maxPrice

      const data = await fetchProducts(params)
      products.value = data.items || []
      total.value = data.total || 0
      staleData.value = data.stale || false
    } catch (e) {
      error.value = e.response?.data?.error || 'Ошибка загрузки товаров'
    } finally {
      loading.value = false
    }
  }

  /** Load the category tree. */
  async function loadCategories() {
    loadingCategories.value = true
    try {
      categories.value = await fetchCategories()
    } catch {
      categories.value = []
    } finally {
      loadingCategories.value = false
    }
  }

  /** Update a filter value and reload products. */
  function setFilter(key, value) {
    filters.value[key] = value
    loadProducts(true)
  }

  /** Reset all filters and reload. */
  function resetFilters() {
    filters.value = { search: '', category: '', inStock: false, minPrice: null, maxPrice: null }
    loadProducts(true)
  }

  function setPage(p) {
    page.value = p
    loadProducts(false)
  }

  return {
    products,
    categories,
    loading,
    loadingCategories,
    error,
    staleData,
    page,
    perPage,
    total,
    totalPages,
    hasMore,
    filters,
    loadProducts,
    loadCategories,
    setFilter,
    resetFilters,
    setPage
  }
})

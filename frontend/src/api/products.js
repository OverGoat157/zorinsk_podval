import axios from 'axios'

// Base axios instance pointed at the Go backend.
// In development Vite proxies /api → localhost:8080.
// In production nginx proxies /api → backend container.
const api = axios.create({
  baseURL: '/api',
  timeout: 15000,
  headers: { 'Content-Type': 'application/json' }
})

/**
 * Fetch paginated + filtered products.
 * @param {Object} params - { page, per_page, category, search, in_stock, min_price, max_price }
 */
export const fetchProducts = (params = {}) =>
  api.get('/products', { params }).then(r => r.data)

/**
 * Fetch a single product by ID.
 */
export const fetchProduct = (id) =>
  api.get(`/products/${id}`).then(r => r.data)

/**
 * Fetch the category tree.
 */
export const fetchCategories = () =>
  api.get('/categories').then(r => r.data)

/**
 * Create an order.
 * @param {Object} order - { customer_name, phone, address, comment, delivery, items }
 */
export const createOrder = (order) =>
  api.post('/orders', order).then(r => r.data)

export default api
